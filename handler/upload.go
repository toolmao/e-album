package handler

import (
	"github.com/toolmao/e-album/middleware"
	"github.com/toolmao/e-album/model"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/disintegration/imaging"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	maxDimension    = 2560     // 最大边长（像素）
	jpegQuality     = 88       // JPEG 质量（1-100），88 为视觉无损级别
	maxUploadBytes  = 20 << 20  // 单张图片上传上限 20MB
	maxRequestBytes = 200 << 20 // 单次请求总上限 200MB
)

type UploadHandler struct {
	DB *gorm.DB
}

func NewUploadHandler(db *gorm.DB) *UploadHandler {
	return &UploadHandler{DB: db}
}

// AdminPage 后台管理页面
func (h *UploadHandler) AdminPage(c *gin.Context) {
	user := middleware.GetCurrentUser(c)

	var photos []model.Photo
	h.DB.Where("user_id = ?", user.ID).Order("created_at desc").Find(&photos)
	enabledLangs := model.GetEnabledLangs(user.Languages)

	// 按标题分组
	groupedPhotos := buildGroupedPhotos(photos)

	c.HTML(http.StatusOK, "upload.html", gin.H{
		"photos":        photos,
		"groupedPhotos": groupedPhotos,
		"current":       user,
		"enabledLangs":  enabledLangs,
	})
}

// Upload 上传图片（支持多文件，同一标题下多张图形成图集）
func (h *UploadHandler) Upload(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxRequestBytes)

	user := middleware.GetCurrentUser(c)
	title := c.PostForm("title")
	description := c.PostForm("description")
	category := c.PostForm("category")

	// 收集各语种翻译
	transMap := map[string]map[string]string{}
	enabledLangs := model.GetEnabledLangs(user.Languages)
	for _, lang := range enabledLangs {
		if lang.Code == "zh" {
			continue
		}
		langMap := map[string]string{}
		if v := c.PostForm("title_" + lang.Code); v != "" {
			langMap["title"] = v
		}
		if v := c.PostForm("category_" + lang.Code); v != "" {
			langMap["category"] = v
		}
		if v := c.PostForm("description_" + lang.Code); v != "" {
			langMap["description"] = v
		}
		if len(langMap) > 0 {
			transMap[lang.Code] = langMap
		}
	}
	transJSON := ""
	if len(transMap) > 0 {
		b, _ := json.Marshal(transMap)
		transJSON = string(b)
	}

	// 支持多文件（images）或单文件（image）
	form, err := c.MultipartForm()
	if err != nil {
		c.String(http.StatusRequestEntityTooLarge, "上传内容过大，单次请求不超过 200MB")
		return
	}
	files := form.File["images"]
	if len(files) == 0 {
		// 回退到单文件 image 字段
		if f, err := c.FormFile("image"); err == nil {
			files = append(files, f)
		}
	}
	if len(files) == 0 {
		c.String(http.StatusBadRequest, "请选择图片文件")
		return
	}

	uploadDir := filepath.Join("static", "uploads", fmt.Sprintf("%d", user.ID))
	os.MkdirAll(uploadDir, 0755)

	var successCount int
	for _, file := range files {
		ext := strings.ToLower(filepath.Ext(file.Filename))
		if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".gif" && ext != ".webp" {
			continue
		}
		if file.Size > maxUploadBytes {
			continue
		}

		src, err := file.Open()
		if err != nil {
			continue
		}

		img, _, err := image.Decode(src)
		src.Close()
		if err != nil {
			continue
		}

		bounds := img.Bounds()
		if bounds.Dx() > maxDimension || bounds.Dy() > maxDimension {
			img = imaging.Fit(img, maxDimension, maxDimension, imaging.Lanczos)
		}

		filename := fmt.Sprintf("%d.jpg", time.Now().UnixNano())
		savePath := filepath.Join(uploadDir, filename)
		outFile, err := os.Create(savePath)
		if err != nil {
			continue
		}
		err = jpeg.Encode(outFile, img, &jpeg.Options{Quality: jpegQuality})
		outFile.Close()
		if err != nil {
			os.Remove(savePath)
			continue
		}

		imageURL := fmt.Sprintf("/static/uploads/%d/%s", user.ID, filename)
		photo := model.Photo{
			UserID:       c.GetUint("user_id"),
			Title:        title,
			Description:  description,
			ImageURL:     imageURL,
			Category:     category,
			Translations: transJSON,
		}
		if result := h.DB.Create(&photo); result.Error != nil {
			os.Remove(savePath)
			continue
		}
		successCount++
	}

	if successCount == 0 {
		c.String(http.StatusInternalServerError, "上传失败")
		return
	}

	if c.GetHeader("HX-Request") == "true" {
		c.String(http.StatusOK, "成功上传 %d 张图片", successCount)
		return
	}

	c.Redirect(http.StatusFound, "/admin")
}

// UpdateGroup 更新图集元数据（标题/分类/描述）
func (h *UploadHandler) UpdateGroup(c *gin.Context) {
	user := middleware.GetCurrentUser(c)
	oldTitle := c.PostForm("old_title")
	newTitle := c.PostForm("title")
	category := c.PostForm("category")
	description := c.PostForm("description")

	if oldTitle == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少原标题"})
		return
	}

	// 查找该标题下的所有图片
	var photos []model.Photo
	h.DB.Where("user_id = ? AND title = ?", user.ID, oldTitle).Find(&photos)
	if len(photos) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "图集不存在"})
		return
	}

	// 收集翻译
	enabledLangs := model.GetEnabledLangs(user.Languages)
	transMap := map[string]map[string]string{}
	for _, lang := range enabledLangs {
		if lang.Code == "zh" {
			continue
		}
		langMap := map[string]string{}
		if v := c.PostForm("title_" + lang.Code); v != "" {
			langMap["title"] = v
		}
		if v := c.PostForm("category_" + lang.Code); v != "" {
			langMap["category"] = v
		}
		if v := c.PostForm("description_" + lang.Code); v != "" {
			langMap["description"] = v
		}
		if len(langMap) > 0 {
			transMap[lang.Code] = langMap
		}
	}
	transJSON := ""
	if len(transMap) > 0 {
		b, _ := json.Marshal(transMap)
		transJSON = string(b)
	}

	// 批量更新所有图片
	updates := map[string]interface{}{
		"title":       newTitle,
		"category":    category,
		"description": description,
	}
	if transJSON != "" {
		updates["translations"] = transJSON
	}
	h.DB.Model(&model.Photo{}).Where("user_id = ? AND title = ?", user.ID, oldTitle).Updates(updates)

	c.JSON(http.StatusOK, gin.H{"message": "保存成功"})
}

// AddToGroup 向已有图集追加图片
func (h *UploadHandler) AddToGroup(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxRequestBytes)

	user := middleware.GetCurrentUser(c)
	title := c.PostForm("title")
	if title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少标题"})
		return
	}

	// 查找图集中任意一张图片，获取分类/描述/翻译
	var ref model.Photo
	h.DB.Where("user_id = ? AND title = ?", user.ID, title).First(&ref)
	if ref.ID == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "图集不存在"})
		return
	}

	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "上传内容过大，单次请求不超过 200MB"})
		return
	}
	files := form.File["images"]
	if len(files) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择图片"})
		return
	}

	userDir := fmt.Sprintf("%d", user.ID)
	uploadDir := filepath.Join("static", "uploads", userDir)
	os.MkdirAll(uploadDir, 0755)

	var addedURLs []string
	for i, file := range files {
		ext := strings.ToLower(filepath.Ext(file.Filename))
		if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".gif" && ext != ".webp" {
			continue
		}
		if file.Size > maxUploadBytes {
			continue
		}
		src, err := file.Open()
		if err != nil {
			continue
		}
		img, _, err := image.Decode(src)
		src.Close()
		if err != nil {
			continue
		}
		if img.Bounds().Dx() > maxDimension || img.Bounds().Dy() > maxDimension {
			img = imaging.Fit(img, maxDimension, maxDimension, imaging.Lanczos)
		}
		filename := fmt.Sprintf("%d_%d.jpg", time.Now().UnixNano(), i)
		savePath := filepath.Join(uploadDir, filename)
		outFile, err := os.Create(savePath)
		if err != nil {
			continue
		}
		err = jpeg.Encode(outFile, img, &jpeg.Options{Quality: jpegQuality})
		outFile.Close()
		if err != nil {
			os.Remove(savePath)
			continue
		}
		imageURL := fmt.Sprintf("/static/uploads/%s/%s", userDir, filename)
		photo := model.Photo{
			UserID:       user.ID,
			Title:        title,
			Description:  ref.Description,
			ImageURL:     imageURL,
			Category:     ref.Category,
			Translations: ref.Translations,
		}
		if result := h.DB.Create(&photo); result.Error != nil {
			os.Remove(savePath)
			continue
		}
		addedURLs = append(addedURLs, imageURL)
	}

	c.JSON(http.StatusOK, gin.H{"message": "添加成功", "count": len(addedURLs), "urls": addedURLs})
}

// DeleteGroup 删除整个图集（同标题下所有图片）
func (h *UploadHandler) DeleteGroup(c *gin.Context) {
	user := middleware.GetCurrentUser(c)
	title := c.Param("title")
	if title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少标题"})
		return
	}

	var photos []model.Photo
	h.DB.Where("user_id = ? AND title = ?", user.ID, title).Find(&photos)
	if len(photos) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "图集不存在"})
		return
	}

	for _, p := range photos {
		if p.ImageURL != "" {
			os.Remove(strings.TrimPrefix(p.ImageURL, "/"))
		}
	}
	h.DB.Where("user_id = ? AND title = ?", user.ID, title).Delete(&model.Photo{})

	c.JSON(http.StatusOK, gin.H{"message": "图集已删除", "count": len(photos)})
}

// Delete 删除图片（只能删除自己的）
func (h *UploadHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的图片ID"})
		return
	}

	user := middleware.GetCurrentUser(c)
	var photo model.Photo
	if result := h.DB.Where("id = ? AND user_id = ?", id, user.ID).First(&photo); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "图片不存在"})
		return
	}

	// 删除文件
	if photo.ImageURL != "" {
		filePath := strings.TrimPrefix(photo.ImageURL, "/")
		os.Remove(filePath)
	}

	h.DB.Delete(&photo)
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

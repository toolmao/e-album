package handler

import (
	"github.com/toolmao/e-album/model"
	"github.com/toolmao/e-album/service"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AlbumHandler struct {
	DB *gorm.DB
}

func NewAlbumHandler(db *gorm.DB) *AlbumHandler {
	return &AlbumHandler{DB: db}
}

// GroupedPhoto 按标题分组的图片集合（同一标题 = 一个图集，支持左右滑动）
type GroupedPhoto struct {
	Title        string
	Category     string
	Description  string
	Translations string
	TransMap     map[string]map[string]string
	FirstID      uint
	IDs          []uint
	ImageURLs    []string
	Count        int
}

// buildGroupedPhotos 将 Photo 列表按标题分组
func buildGroupedPhotos(photos []model.Photo) []GroupedPhoto {
	groupMap := make(map[string]*GroupedPhoto)
	var groupOrder []string
	for _, p := range photos {
		if g, ok := groupMap[p.Title]; ok {
			g.ImageURLs = append(g.ImageURLs, p.ImageURL)
			g.IDs = append(g.IDs, p.ID)
			g.Count++
		} else {
			var tm map[string]map[string]string
			if p.Translations != "" {
				json.Unmarshal([]byte(p.Translations), &tm)
			}
			groupMap[p.Title] = &GroupedPhoto{
				Title:        p.Title,
				Category:     p.Category,
				Description:  p.Description,
				Translations: p.Translations,
				TransMap:     tm,
				FirstID:      p.ID,
				IDs:          []uint{p.ID},
				ImageURLs:    []string{p.ImageURL},
				Count:        1,
			}
			groupOrder = append(groupOrder, p.Title)
		}
	}
	var groupedPhotos []GroupedPhoto
	for _, title := range groupOrder {
		groupedPhotos = append(groupedPhotos, *groupMap[title])
	}
	return groupedPhotos
}

// Index 相册首页
func (h *AlbumHandler) Index(c *gin.Context) {
	user, err := model.Owner(h.DB)
	if err != nil {
		c.String(http.StatusServiceUnavailable, "相册尚未初始化")
		return
	}

	var photos []model.Photo
	h.DB.Where("user_id = ?", user.ID).Order("created_at desc").Limit(50).Find(&photos)

	// 查询所有不空分类
	var categories []string
	h.DB.Model(&model.Photo{}).Where("user_id = ? AND category != ''", user.ID).
		Distinct("category").Pluck("category", &categories)

	// 按标题分组（同一标题下的图片支持左右滑动）
	groupedPhotos := buildGroupedPhotos(photos)

	enabledLangs := model.GetEnabledLangs(user.Languages)

	c.HTML(http.StatusOK, "index.html", gin.H{
		"photos":        photos,
		"groupedPhotos": groupedPhotos,
		"user":          user,
		"categories":    categories,
		"translations":  user.Translations,
		"about_trans":   user.AboutTrans,
		"enabledLangs":  enabledLangs,
	})
}

// Detail 图片详情（HTMX）
func (h *AlbumHandler) Detail(c *gin.Context) {
	user, err := model.Owner(h.DB)
	if err != nil {
		c.String(http.StatusNotFound, "相册不存在")
		return
	}

	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var photo model.Photo
	if result := h.DB.Where("id = ? AND user_id = ?", id, user.ID).First(&photo); result.Error != nil {
		c.String(http.StatusNotFound, "图片不存在")
		return
	}

	c.HTML(http.StatusOK, "detail.html", gin.H{
		"photo": photo,
	})
}

// ConsultForm 咨询表单（HTMX）
func (h *AlbumHandler) ConsultForm(c *gin.Context) {
	user, err := model.Owner(h.DB)
	if err != nil {
		c.String(http.StatusNotFound, "相册不存在")
		return
	}

	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var photo model.Photo
	if result := h.DB.Where("id = ? AND user_id = ?", id, user.ID).First(&photo); result.Error != nil {
		c.String(http.StatusNotFound, "图片不存在")
		return
	}

	c.HTML(http.StatusOK, "consult.html", gin.H{
		"photo": photo,
	})
}

// ConsultSubmit 提交咨询 + 通知推送
func (h *AlbumHandler) ConsultSubmit(c *gin.Context) {
	user, err := model.Owner(h.DB)
	if err != nil {
		c.String(http.StatusBadRequest, "相册不存在")
		return
	}

	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var photo model.Photo
	if result := h.DB.Where("id = ? AND user_id = ?", id, user.ID).First(&photo); result.Error != nil {
		c.String(http.StatusNotFound, "图片不存在")
		return
	}

	name := c.PostForm("name")
	email := c.PostForm("email")
	phone := c.PostForm("phone")
	message := c.PostForm("message")

	if name == "" {
		c.String(http.StatusBadRequest, "请填写姓名")
		return
	}
	if email == "" {
		c.String(http.StatusBadRequest, "请填写邮箱")
		return
	}

	consultation := model.Consultation{
		PhotoID: photo.ID,
		UserID:  user.ID,
		Name:    name,
		Email:   email,
		Phone:   phone,
		Message: message,
	}

	if result := h.DB.Create(&consultation); result.Error != nil {
		c.String(http.StatusInternalServerError, "提交失败，请稍后重试")
		return
	}

	// 异步推送通知（企业微信/钉钉/飞书/邮件）
	if user.WebhookURL != "" {
		notify("企业微信", func() error {
			return service.SendWechat(user.WebhookURL, photo.Title, name, email, phone, message)
		})
	}
	if user.DingtalkURL != "" {
		notify("钉钉", func() error {
			return service.SendDingtalk(user.DingtalkURL, photo.Title, name, email, phone, message)
		})
	}
	if user.FeishuURL != "" {
		notify("飞书", func() error {
			return service.SendFeishu(user.FeishuURL, photo.Title, name, email, phone, message)
		})
	}
	if user.SMTPHost != "" && user.SMTPRecipients != "" {
		notify("邮件", func() error {
			return service.SendEmail(user.SMTPHost, user.SMTPPort, user.SMTPUser, user.SMTPPassword, user.SMTPRecipients, photo.Title, name, email, phone, message)
		})
	}

	c.HTML(http.StatusOK, "consult_success.html", gin.H{
		"photo": photo,
	})
}

// notify 异步执行通知发送，失败时记录日志
func notify(platform string, send func() error) {
	go func() {
		if err := send(); err != nil {
			log.Printf("%s通知发送失败: %v", platform, err)
		}
	}()
}

// QRCodePNG 生成相册二维码 PNG
func (h *AlbumHandler) QRCodePNG(c *gin.Context) {
	scheme := "http"
	if c.Request.TLS != nil {
		scheme = "https"
	}
	albumURL := fmt.Sprintf("%s://%s/", scheme, c.Request.Host)

	png, err := service.GenerateQR(albumURL, 256)
	if err != nil {
		c.String(http.StatusInternalServerError, "二维码生成失败")
		return
	}

	c.Data(http.StatusOK, "image/png", png)
}

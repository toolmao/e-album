package handler

import (
	"github.com/toolmao/e-album/middleware"
	"github.com/toolmao/e-album/model"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PhotoHandler struct {
	DB *gorm.DB
}

func NewPhotoHandler(db *gorm.DB) *PhotoHandler {
	return &PhotoHandler{DB: db}
}

// renderSettings 渲染设置页（统一传入模板数据）
func (h *PhotoHandler) renderSettings(c *gin.Context, user *model.User, extra gin.H) {
	trans := model.ParseTranslations(user.Translations)
	enabledLangs := model.GetEnabledLangs(user.Languages)

	// 提取关于翻译（每个非默认语种）
	aboutTransMap := make(map[string]string)
	if user.AboutTrans != "" {
		var at map[string]map[string]string
		if err := json.Unmarshal([]byte(user.AboutTrans), &at); err == nil {
			for _, lang := range enabledLangs {
				if lang.Code == "zh" {
					continue
				}
				if langMap, ok := at[lang.Code]; ok {
					aboutTransMap[lang.Code] = langMap["about"]
				}
			}
		}
	}

	data := gin.H{
		"user":           user,
		"i18nSchema":     model.I18nSchema,
		"translations":   trans,
		"allLanguages":   model.AllLanguages,
		"enabledLangs":   enabledLangs,
		"aboutTransMap":  aboutTransMap,
	}
	for k, v := range extra {
		data[k] = v
	}
	c.HTML(http.StatusOK, "settings.html", data)
}

// SettingsPage 个人设置页
func (h *PhotoHandler) SettingsPage(c *gin.Context) {
	user := middleware.GetCurrentUser(c)
	extra := gin.H{}
	if s := c.Query("success"); s != "" {
		extra["success"] = s
	}
	h.renderSettings(c, user, extra)
}

// SettingsUpdate 保存设置
func (h *PhotoHandler) SettingsUpdate(c *gin.Context) {
	user := middleware.GetCurrentUser(c)

	user.DisplayName = c.PostForm("display_name")
	user.WebhookURL = c.PostForm("webhook_url")
	user.DingtalkURL = c.PostForm("dingtalk_url")
	user.FeishuURL = c.PostForm("feishu_url")
	user.SMTPHost = c.PostForm("smtp_host")
	user.SMTPPort = c.PostForm("smtp_port")
	user.SMTPUser = c.PostForm("smtp_user")
	user.SMTPPassword = c.PostForm("smtp_password")
	user.SMTPRecipients = c.PostForm("smtp_recipients")
	user.About = c.PostForm("about")

	// 保存启用的语种
	langCodes := c.PostFormArray("languages")
	if len(langCodes) > 0 {
		// 确保 zh 始终在第一位
		hasZh := false
		for _, code := range langCodes {
			if code == "zh" {
				hasZh = true
				break
			}
		}
		if !hasZh {
			langCodes = append([]string{"zh"}, langCodes...)
		} else {
			// 把 zh 移到第一位
			var ordered []string
			ordered = append(ordered, "zh")
			for _, code := range langCodes {
				if code != "zh" {
					ordered = append(ordered, code)
				}
			}
			langCodes = ordered
		}
		b, _ := json.Marshal(langCodes)
		user.Languages = string(b)
	}

	enabledLangs := model.GetEnabledLangs(user.Languages)

	// 保存关于翻译（每个非默认语种）
	aboutTrans := make(map[string]map[string]string)
	for _, lang := range enabledLangs {
		if lang.Code == "zh" {
			continue
		}
		if val := c.PostForm("about_" + lang.Code); val != "" {
			aboutTrans[lang.Code] = map[string]string{"about": val}
		}
	}
	if len(aboutTrans) > 0 {
		b, _ := json.Marshal(aboutTrans)
		user.AboutTrans = string(b)
	} else {
		user.AboutTrans = ""
	}

	// 保存多语言配置（动态遍历启用的语种）
	allTrans := make(map[string]map[string]string)
	for _, lang := range enabledLangs {
		langMap := make(map[string]string)
		for _, group := range model.I18nSchema {
			for _, entry := range group.Entries {
				formKey := strings.ReplaceAll(entry.Key, ".", "_")
				if v := c.PostForm("t" + lang.Code + "_" + formKey); v != "" {
					langMap[entry.Key] = v
				}
			}
		}
		if len(langMap) > 0 {
			allTrans[lang.Code] = langMap
		}
	}
	user.Translations = model.MarshalTranslations(allTrans)

	if password := c.PostForm("new_password"); password != "" {
		hash, err := model.HashPassword(password)
		if err != nil {
			h.renderSettings(c, user, gin.H{"error": "密码加密失败"})
			return
		}
		user.Password = hash
	}

	if result := h.DB.Save(user); result.Error != nil {
		h.renderSettings(c, user, gin.H{"error": "保存失败"})
		return
	}

	h.renderSettings(c, user, gin.H{"success": "保存成功"})
}

// ConsultationsPage 咨询记录页面
func (h *PhotoHandler) ConsultationsPage(c *gin.Context) {
	user := middleware.GetCurrentUser(c)

	type ConsultWithPhoto struct {
		model.Consultation
		PhotoTitle string
		PhotoImage string
	}

	var consultations []model.Consultation
	h.DB.Where("user_id = ?", user.ID).Order("created_at desc").Find(&consultations)

	// 批量查询关联的图片信息
	photoIDs := make([]uint, 0, len(consultations))
	for _, c := range consultations {
		photoIDs = append(photoIDs, c.PhotoID)
	}
	photoMap := make(map[uint]model.Photo)
	if len(photoIDs) > 0 {
		var photos []model.Photo
		h.DB.Where("id IN ?", photoIDs).Find(&photos)
		for _, p := range photos {
			photoMap[p.ID] = p
		}
	}

	var items []ConsultWithPhoto
	for _, c := range consultations {
		item := ConsultWithPhoto{Consultation: c}
		if p, ok := photoMap[c.PhotoID]; ok {
			item.PhotoTitle = p.Title
			item.PhotoImage = p.ImageURL
		}
		items = append(items, item)
	}

	c.HTML(http.StatusOK, "consultations.html", gin.H{
		"current":       user,
		"consultations": items,
		"totalCount":    len(items),
	})
}

// QRCodePage 相册二维码页面
func (h *PhotoHandler) QRCodePage(c *gin.Context) {
	scheme := "http"
	if c.Request.TLS != nil {
		scheme = "https"
	}
	albumURL := fmt.Sprintf("%s://%s/", scheme, c.Request.Host)

	c.HTML(http.StatusOK, "qrcode.html", gin.H{
		"albumURL": albumURL,
	})
}

package handler

import (
	"github.com/toolmao/e-album/model"
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AuthHandler struct {
	DB *gorm.DB
}

func NewAuthHandler(db *gorm.DB) *AuthHandler {
	return &AuthHandler{DB: db}
}

// LoginPage 登录页面
func (h *AuthHandler) LoginPage(c *gin.Context) {
	// 已登录则跳转后台
	session := sessions.Default(c)
	if session.Get("user_id") != nil {
		c.Redirect(http.StatusFound, "/admin")
		return
	}
	c.HTML(http.StatusOK, "login.html", gin.H{
		"error": c.Query("error"),
	})
}

// Login 登录验证
func (h *AuthHandler) Login(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")

	var user model.User
	if result := h.DB.Where("username = ? AND status = 1", username).First(&user); result.Error != nil {
		c.Redirect(http.StatusFound, "/login?error=用户名或密码错误")
		return
	}

	if !model.CheckPassword(password, user.Password) {
		c.Redirect(http.StatusFound, "/login?error=用户名或密码错误")
		return
	}

	session := sessions.Default(c)
	session.Set("user_id", user.ID)
	session.Set("role", user.Role)
	session.Save()

	c.Redirect(http.StatusFound, "/admin")
}

// Logout 登出
func (h *AuthHandler) Logout(c *gin.Context) {
	session := sessions.Default(c)
	session.Clear()
	session.Save()
	c.Redirect(http.StatusFound, "/login")
}

package router

import (
	"github.com/toolmao/e-album/handler"
	"github.com/toolmao/e-album/middleware"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Setup(r *gin.Engine, db *gorm.DB, cssFS http.FileSystem, jsFS http.FileSystem) {
	// 静态资源
	r.StaticFS("/static/css", cssFS)
	r.StaticFS("/static/js", jsFS)
	r.StaticFS("/static/uploads", http.Dir("static/uploads"))

	authHandler := handler.NewAuthHandler(db)
	photoHandler := handler.NewPhotoHandler(db)
	uploadHandler := handler.NewUploadHandler(db)
	albumHandler := handler.NewAlbumHandler(db)

	// ============================
	// 公开路由（相册）
	// ============================
	r.GET("/", albumHandler.Index)
	r.GET("/qrcode.png", albumHandler.QRCodePNG)
	r.GET("/api/photos/:id/detail", albumHandler.Detail)
	r.GET("/api/photos/:id/consult", albumHandler.ConsultForm)
	r.POST("/api/photos/:id/consult", albumHandler.ConsultSubmit)

	r.GET("/login", authHandler.LoginPage)
	r.POST("/login", authHandler.Login)

	// ============================
	// 需登录路由（管理后台）
	// ============================
	auth := r.Group("/")
	auth.Use(middleware.AuthRequired(db))
	{
		auth.POST("/logout", authHandler.Logout)
		auth.GET("/admin", uploadHandler.AdminPage)

		auth.POST("/admin/upload", uploadHandler.Upload)
		auth.PUT("/admin/groups", uploadHandler.UpdateGroup)
		auth.POST("/admin/groups/add", uploadHandler.AddToGroup)
		auth.DELETE("/admin/groups/:title", uploadHandler.DeleteGroup)
		auth.DELETE("/admin/photos/:id", uploadHandler.Delete)

		auth.GET("/admin/settings", photoHandler.SettingsPage)
		auth.POST("/admin/settings", photoHandler.SettingsUpdate)
		auth.GET("/admin/consultations", photoHandler.ConsultationsPage)
		auth.GET("/admin/qrcode", photoHandler.QRCodePage)
	}
}
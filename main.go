package main

import (
	"crypto/rand"
	"embed"
	"github.com/toolmao/e-album/config"
	"github.com/toolmao/e-album/model"
	"github.com/toolmao/e-album/router"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	_ "golang.org/x/image/webp" // 注册 WebP 解码器
	"gorm.io/gorm"
)

//go:embed templates/*
var templateFS embed.FS

//go:embed static/css/*
var cssFS embed.FS

//go:embed static/js/*
var jsFS embed.FS

func main() {
	cfg := config.Load()

	// 确保数据库目录存在
	if dir := filepath.Dir(cfg.DBPath); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			log.Fatalf("创建数据库目录失败: %v", err)
		}
	}

	// 连接 SQLite
	db, err := gorm.Open(sqlite.Open(cfg.DSN()), &gorm.Config{})
	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}

	// 自动建表
	if err := model.AutoMigrate(db); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}

	// 初始化唯一所有者账号
	owner, err := model.SeedOwner(db)
	if err != nil {
		log.Fatalf("初始化所有者账号失败: %v", err)
	}

	// 确保上传目录存在
	os.MkdirAll("static/uploads", 0755)

	// 迁移旧图片到用户子目录
	migrateUploadDirs(db)

	// 多用户版数据合并到唯一所有者
	migrateToSingleUser(db, owner.ID)

	// 创建 Gin 引擎
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	// 初始化 Session（Cookie Store）
	secret := os.Getenv("SESSION_SECRET")
	if secret == "" {
		buf := make([]byte, 32)
		if _, err := rand.Read(buf); err != nil {
			log.Fatalf("生成会话密钥失败: %v", err)
		}
		secret = base64.StdEncoding.EncodeToString(buf)
		log.Printf("未设置 SESSION_SECRET，已生成临时密钥（重启后登录状态失效）；生产环境请固定该变量")
	}
	store := cookie.NewStore([]byte(secret))
	store.Options(sessions.Options{
		Path:     "/",
		MaxAge:   86400 * 7, // 7 天
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	r.Use(sessions.Sessions("e_album_session", store))

	// 加载模板
	tmpl := template.Must(template.New("").Funcs(template.FuncMap{
		"tval": func(trans map[string]map[string]string, key, lang string) string {
			if trans == nil {
				return ""
			}
			if m, ok := trans[lang]; ok {
				return m[key]
			}
			return ""
		},
		"contains": func(langs []model.LangMeta, code string) bool {
			for _, l := range langs {
				if l.Code == code {
					return true
				}
			}
			return false
		},
		"jsonLangMeta": func(langs []model.LangMeta) template.JS {
			m := make(map[string]map[string]string)
			for _, l := range langs {
				m[l.Code] = map[string]string{"flag": l.Flag, "name": l.Name}
			}
			b, _ := json.Marshal(m)
			return template.JS(b)
		},
		"mult": func(a, b int) int {
			return a * b
		},
	}).ParseFS(templateFS, "templates/*.html"))
	r.SetHTMLTemplate(tmpl)

	// 构建静态资源：embed(css/js) + 本地文件系统(uploads)
	cssSub, _ := fs.Sub(cssFS, "static/css")
	jsSub, _ := fs.Sub(jsFS, "static/js")

	// 注册路由
	router.Setup(r, db, http.FS(cssSub), http.FS(jsSub))

	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("E-album 启动在 http://localhost%s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}

// migrateUploadDirs 将旧版扁平存储的图片迁移到用户子目录
// 旧路径: /static/uploads/{filename}  →  新路径: /static/uploads/{userID}/{filename}
func migrateUploadDirs(db *gorm.DB) {
	var photos []model.Photo
	db.Find(&photos)

	migrated := 0
	for _, p := range photos {
		if p.ImageURL == "" {
			continue
		}
		// 只处理旧格式：/static/uploads/{filename}（不含子目录）
		after := strings.TrimPrefix(p.ImageURL, "/static/uploads/")
		if strings.Contains(after, "/") {
			continue // 已是新格式，跳过
		}

		userDir := fmt.Sprintf("%d", p.UserID)
		newDir := filepath.Join("static", "uploads", userDir)
		oldPath := strings.TrimPrefix(p.ImageURL, "/")
		newPath := filepath.Join(newDir, after)

		// 旧文件不存在则跳过
		if _, err := os.Stat(oldPath); os.IsNotExist(err) {
			continue
		}

		os.MkdirAll(newDir, 0755)
		if err := os.Rename(oldPath, newPath); err != nil {
			log.Printf("迁移文件失败 %s → %s: %v", oldPath, newPath, err)
			continue
		}

		newURL := fmt.Sprintf("/static/uploads/%s/%s", userDir, after)
		db.Model(&model.Photo{}).Where("id = ?", p.ID).Update("image_url", newURL)
		migrated++
	}
	if migrated > 0 {
		log.Printf("已迁移 %d 张图片到用户子目录", migrated)
	}
}

// migrateToSingleUser 将多用户版遗留数据合并到唯一所有者
func migrateToSingleUser(db *gorm.DB, ownerID uint) {
	var photos []model.Photo
	db.Where("user_id <> ?", ownerID).Find(&photos)

	ownerDir := filepath.Join("static", "uploads", fmt.Sprintf("%d", ownerID))
	os.MkdirAll(ownerDir, 0755)

	moved := 0
	for _, p := range photos {
		base := filepath.Base(p.ImageURL)
		newURL := p.ImageURL

		if p.ImageURL != "" {
			relPath := strings.TrimPrefix(p.ImageURL, "/")
			if _, err := os.Stat(relPath); err == nil {
				newPath := filepath.Join(ownerDir, base)
				// 避免同名覆盖
				if _, err := os.Stat(newPath); err == nil {
					base = fmt.Sprintf("%d_%s", p.ID, base)
					newPath = filepath.Join(ownerDir, base)
				}
				if err := os.Rename(relPath, newPath); err != nil {
					log.Printf("合并图片失败 %s → %s: %v", relPath, newPath, err)
					continue
				}
				newURL = fmt.Sprintf("/static/uploads/%d/%s", ownerID, base)
				moved++
			}
		}

		db.Model(&model.Photo{}).Where("id = ?", p.ID).Updates(map[string]interface{}{
			"user_id":   ownerID,
			"image_url": newURL,
		})
	}

	// 清理遗留的空目录
	entries, _ := os.ReadDir(filepath.Join("static", "uploads"))
	ownerDirName := fmt.Sprintf("%d", ownerID)
	for _, e := range entries {
		if !e.IsDir() || e.Name() == ownerDirName {
			continue
		}
		oldDir := filepath.Join("static", "uploads", e.Name())
		if items, err := os.ReadDir(oldDir); err == nil && len(items) == 0 {
			os.Remove(oldDir)
		}
	}

	db.Model(&model.Consultation{}).Where("user_id <> ?", ownerID).Update("user_id", ownerID)

	if moved > 0 {
		log.Printf("已将 %d 张图片合并到所有者目录", moved)
	}
}

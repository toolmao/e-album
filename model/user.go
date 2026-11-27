package model

import (
	"log"
	"os"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type User struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Username    string         `gorm:"size:50;uniqueIndex;not null" json:"username"`
	Password    string         `gorm:"size:200;not null" json:"-"`
	Role        string         `gorm:"size:20;default:user" json:"role"`
	DisplayName string         `gorm:"size:100" json:"display_name"`
	Slug        string         `gorm:"size:50;uniqueIndex;not null" json:"slug"`
	WebhookURL  string         `gorm:"size:500" json:"webhook_url"`
	DingtalkURL string         `gorm:"size:500" json:"dingtalk_url"`
	FeishuURL   string         `gorm:"size:500" json:"feishu_url"`
	SMTPHost    string         `gorm:"size:200" json:"smtp_host"`
	SMTPPort    string         `gorm:"size:10" json:"smtp_port"`
	SMTPUser    string         `gorm:"size:200" json:"smtp_user"`
	SMTPPassword string        `gorm:"size:200" json:"smtp_password"`
	SMTPRecipients string      `gorm:"type:text" json:"smtp_recipients"`
	About        string         `gorm:"type:text" json:"about"`
	AboutTrans   string         `gorm:"type:text" json:"about_trans"`
	Translations string        `gorm:"type:text" json:"translations"`
	Languages    string        `gorm:"type:varchar(200);default:'[\"zh\",\"en\"]'" json:"languages"`
	ExpiresAt   *time.Time     `json:"expires_at"`
	Status      int            `gorm:"default:1" json:"status"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// Owner 返回站点唯一所有者记录（取最早创建的一条）
func Owner(db *gorm.DB) (*User, error) {
	var user User
	if err := db.Order("id asc").First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// IsExpired 检查用户是否已过期
func (u *User) IsExpired() bool {
	if u.ExpiresAt == nil {
		return false
	}
	return time.Now().After(*u.ExpiresAt)
}

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func CheckPassword(password, hash string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// SeedOwner 首次启动时创建唯一所有者账号
func SeedOwner(db *gorm.DB) (*User, error) {
	var count int64
	db.Model(&User{}).Count(&count)
	if count > 0 {
		return Owner(db)
	}

	password := os.Getenv("ADMIN_PASSWORD")
	if password == "" {
		password = "admin123"
		log.Printf("已创建默认账号 admin/admin123，请登录后立即修改密码（也可通过 ADMIN_PASSWORD 指定初始密码）")
	}

	hash, err := HashPassword(password)
	if err != nil {
		return nil, err
	}

	owner := User{
		Username:    "admin",
		Password:    hash,
		Role:        "owner",
		DisplayName: "我的相册",
		Slug:        "album",
		Status:      1,
	}
	if err := db.Create(&owner).Error; err != nil {
		return nil, err
	}
	return &owner, nil
}

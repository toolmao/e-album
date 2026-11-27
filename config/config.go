package config

import (
	"os"
	"strings"
)

type Config struct {
	DBPath string
	Port   string
}

func Load() *Config {
	return &Config{
		DBPath: getEnv("DB_PATH", "data/e-album.db"),
		Port:   getEnv("PORT", "8080"),
	}
}

// DSN 返回 SQLite 连接串，默认启用 WAL 与忙等待以支持并发访问
func (c *Config) DSN() string {
	if strings.Contains(c.DBPath, "?") {
		return c.DBPath
	}
	return c.DBPath + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
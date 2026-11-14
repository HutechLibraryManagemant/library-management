// Package config đọc cấu hình từ biến môi trường.
package config

import (
	"errors"
	"os"
	"time"
)

type Config struct {
	Port          string
	DatabaseURL   string
	JWTSecret     string
	TokenTTL      time.Duration
	CookieSecure  bool   // true khi chạy sau HTTPS
	AdminEmail    string // tài khoản admin đầu tiên, chỉ tạo khi chưa có admin nào
	AdminPassword string
	Timezone      string // múi giờ để tính "hôm nay" (hạn trả, tiền phạt)
}

func Load() (Config, error) {
	cfg := Config{
		Port:          getenv("PORT", "8080"),
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		JWTSecret:     os.Getenv("JWT_SECRET"),
		TokenTTL:      8 * time.Hour,
		CookieSecure:  os.Getenv("COOKIE_SECURE") == "true",
		AdminEmail:    os.Getenv("ADMIN_EMAIL"),
		AdminPassword: os.Getenv("ADMIN_PASSWORD"),
		Timezone:      getenv("APP_TZ", "Asia/Ho_Chi_Minh"),
	}
	if cfg.DatabaseURL == "" {
		return cfg, errors.New("thiếu DATABASE_URL")
	}
	if len(cfg.JWTSecret) < 32 {
		return cfg, errors.New("JWT_SECRET phải dài ít nhất 32 ký tự")
	}
	return cfg, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

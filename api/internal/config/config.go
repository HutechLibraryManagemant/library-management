// Package config đọc cấu hình từ biến môi trường.
package config

import (
	"errors"
	"os"
	"strings"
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

	// Cổng VNPay thu phí mượn (YC16). Để trống TMN code/secret thì chỉ cho mượn được khi phí mượn = 0.
	VNPayTmnCode    string
	VNPayHashSecret string
	VNPayURL        string
	VNPayMock       bool   // chưa có mã VNPay thì dùng cổng giả lập để demo, không thu tiền thật
	PublicURL       string // địa chỉ người dùng mở web; VNPay chuyển người trả về <PublicURL>/api/v1/payments/vnpay/return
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

		VNPayTmnCode:    os.Getenv("VNPAY_TMN_CODE"),
		VNPayHashSecret: os.Getenv("VNPAY_HASH_SECRET"),
		VNPayURL:        getenv("VNPAY_URL", "https://sandbox.vnpayment.vn/paymentv2/vpcpay.html"),
		VNPayMock:       os.Getenv("VNPAY_MOCK") == "true",
		PublicURL:       strings.TrimRight(getenv("PUBLIC_URL", "http://localhost:5173"), "/"),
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

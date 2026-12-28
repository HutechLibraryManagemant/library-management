package main

import (
	"context"
	"log"
	"net/http"
	"time"
	_ "time/tzdata" // có dữ liệu múi giờ cả khi image không cài tzdata

	"github.com/HutechLibraryManagemant/library-management/api/internal/config"
	"github.com/HutechLibraryManagemant/library-management/api/internal/database"
	"github.com/HutechLibraryManagemant/library-management/api/internal/handler"
	"github.com/HutechLibraryManagemant/library-management/api/internal/repository"
	"github.com/HutechLibraryManagemant/library-management/api/internal/router"
	"github.com/HutechLibraryManagemant/library-management/api/internal/service"
	"github.com/HutechLibraryManagemant/library-management/api/internal/vnpay"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("cấu hình: %v", err)
	}
	loc, err := time.LoadLocation(cfg.Timezone)
	if err != nil {
		log.Fatalf("múi giờ %s: %v", cfg.Timezone, err)
	}
	time.Local = loc

	if err := database.Migrate(cfg.DatabaseURL); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	db, err := database.Open(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("kết nối CSDL: %v", err)
	}

	users := repository.NewUserRepo(db)
	if err := service.EnsureAdmin(context.Background(), users, cfg.AdminEmail, cfg.AdminPassword); err != nil {
		log.Fatalf("tạo admin: %v", err)
	}
	perms := service.NewPermissionService(users)
	base := service.NewBase(db)

	loans := &service.LoanService{Base: base}
	switch {
	case cfg.VNPayTmnCode != "" && cfg.VNPayHashSecret != "":
		loans.VNPay = &vnpay.Client{
			TmnCode: cfg.VNPayTmnCode, HashSecret: cfg.VNPayHashSecret, PayURL: cfg.VNPayURL,
			ReturnURL: cfg.PublicURL + "/api/v1/payments/vnpay/return",
		}
		log.Printf("VNPay: %s, trả về %s", cfg.VNPayURL, loans.VNPay.ReturnURL)
	case cfg.VNPayMock && cfg.VNPayTmnCode == "" && cfg.VNPayHashSecret == "":
		loans.VNPay = vnpay.NewMock(cfg.PublicURL)
		log.Printf("VNPay giả lập để demo, không thu tiền thật: %s", loans.VNPay.PayURL)
	default:
		log.Print("VNPay chưa cấu hình (VNPAY_TMN_CODE, VNPAY_HASH_SECRET): chỉ cho mượn được khi phí mượn = 0")
	}
	// Trả lại sách đang giữ cho phiếu thanh toán đã quá hạn, kể cả khi quầy đóng màn hình
	go func() {
		for range time.Tick(time.Minute) {
			if err := loans.ExpireBorrowPayments(context.Background()); err != nil {
				log.Printf("đóng phiếu thanh toán quá hạn: %v", err)
			}
		}
	}()

	h := &handler.Handler{
		Auth:         service.NewAuthService(users, cfg.JWTSecret, cfg.TokenTTL),
		Catalog:      &service.CatalogService{Base: base},
		Readers:      &service.ReaderService{Base: base},
		Loans:        loans,
		Fines:        &service.FineService{Base: base},
		Me:           &service.MeService{Base: base},
		Reports:      &service.ReportService{Base: base},
		Settings:     &service.SettingService{Base: base},
		Staff:        &service.StaffService{Base: base, Perms: perms},
		Roles:        &service.RoleService{Base: base, Perms: perms},
		CookieMaxAge: int(cfg.TokenTTL.Seconds()),
		SecureCookie: cfg.CookieSecure,
	}
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router.New(cfg.JWTSecret, h, perms),
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Printf("API chạy ở http://localhost:%s (múi giờ %s)", cfg.Port, cfg.Timezone)
	log.Fatal(srv.ListenAndServe())
}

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

	h := &handler.Handler{
		Auth:         service.NewAuthService(users, cfg.JWTSecret, cfg.TokenTTL),
		Catalog:      &service.CatalogService{Base: base},
		Readers:      &service.ReaderService{Base: base},
		Loans:        &service.LoanService{Base: base},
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

package main

import (
	"context"
	"log"
	"net/http"
	"time"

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
	authSvc := service.NewAuthService(users, cfg.JWTSecret, cfg.TokenTTL)

	h := &handler.Handlers{
		Auth: handler.NewAuthHandler(authSvc, cfg.TokenTTL, cfg.CookieSecure),
	}
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router.New(cfg.JWTSecret, h, perms),
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Printf("API chạy ở http://localhost:%s", cfg.Port)
	log.Fatal(srv.ListenAndServe())
}

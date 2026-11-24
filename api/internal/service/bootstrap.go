package service

import (
	"context"
	"log"
	"strings"

	"github.com/HutechLibraryManagemant/library-management/api/internal/auth"
	"github.com/HutechLibraryManagemant/library-management/api/internal/domain"
	"github.com/HutechLibraryManagemant/library-management/api/internal/repository"
)

// EnsureAdmin tạo tài khoản admin đầu tiên từ ADMIN_EMAIL/ADMIN_PASSWORD
// khi CSDL chưa có admin nào đang hoạt động. Đã có admin thì không làm gì.
func EnsureAdmin(ctx context.Context, users *repository.UserRepo, email, password string) error {
	n, err := users.CountActiveWithRole(ctx, domain.RoleAdmin)
	if err != nil || n > 0 {
		return err
	}
	if email == "" || password == "" {
		log.Println("cảnh báo: chưa có tài khoản admin; đặt ADMIN_EMAIL và ADMIN_PASSWORD rồi khởi động lại")
		return nil
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}
	u := &domain.User{
		Email:              strings.ToLower(email),
		PasswordHash:       hash,
		FullName:           "Quản trị viên",
		IsActive:           true,
		MustChangePassword: true,
	}
	if err := users.CreateWithRole(ctx, u, domain.RoleAdmin); err != nil {
		return err
	}
	log.Printf("đã tạo tài khoản admin %s", u.Email)
	return nil
}

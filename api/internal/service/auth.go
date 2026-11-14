package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/HutechLibraryManagemant/library-management/api/internal/auth"
	"github.com/HutechLibraryManagemant/library-management/api/internal/domain"
	"github.com/HutechLibraryManagemant/library-management/api/internal/repository"
)

type AuthService struct {
	users  *repository.UserRepo
	secret string
	ttl    time.Duration
}

func NewAuthService(users *repository.UserRepo, secret string, ttl time.Duration) *AuthService {
	return &AuthService{users: users, secret: secret, ttl: ttl}
}

// Login kiểm tra email/mật khẩu và trả JWT. Sai email hay sai mật khẩu
// đều trả cùng một lỗi để không lộ email nào đã có tài khoản.
func (s *AuthService) Login(ctx context.Context, email, password string) (string, *domain.User, error) {
	u, err := s.users.FindByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if errors.Is(err, domain.ErrNotFound) {
		return "", nil, domain.ErrInvalidLogin
	}
	if err != nil {
		return "", nil, err
	}
	if !u.IsActive || !auth.CheckPassword(u.PasswordHash, password) {
		return "", nil, domain.ErrInvalidLogin
	}
	token, err := auth.Sign(u.ID, s.secret, s.ttl, time.Now())
	return token, u, err
}

type Me struct {
	User  *domain.User `json:"user"`
	Roles []string     `json:"roles"`
}

func (s *AuthService) Me(ctx context.Context, userID int64) (*Me, error) {
	u, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	roles, err := s.users.RoleCodes(ctx, userID)
	if err != nil {
		return nil, err
	}
	if roles == nil {
		roles = []string{}
	}
	return &Me{User: u, Roles: roles}, nil
}

// Package service chứa quy định nghiệp vụ (QĐ1–QĐ7).
package service

import (
	"context"
	"errors"
	"sync"

	"github.com/HutechLibraryManagemant/library-management/api/internal/domain"
	"github.com/HutechLibraryManagemant/library-management/api/internal/repository"
)

// PermissionService nạp tập quyền hiệu lực của tài khoản và cache trong bộ nhớ.
// Mọi thao tác đổi quyền của vai trò, gán/gỡ vai trò hay khóa tài khoản
// phải gọi Invalidate/InvalidateAll để thay đổi có hiệu lực ngay.
type PermissionService struct {
	users *repository.UserRepo
	mu    sync.RWMutex
	cache map[int64]map[string]struct{}
}

func NewPermissionService(users *repository.UserRepo) *PermissionService {
	return &PermissionService{users: users, cache: map[int64]map[string]struct{}{}}
}

// ForUser trả domain.ErrUnauthenticated nếu tài khoản không tồn tại hoặc bị khóa.
func (s *PermissionService) ForUser(ctx context.Context, userID int64) (map[string]struct{}, error) {
	s.mu.RLock()
	set, ok := s.cache[userID]
	s.mu.RUnlock()
	if ok {
		return set, nil
	}

	u, err := s.users.FindByID(ctx, userID)
	if errors.Is(err, domain.ErrNotFound) || (err == nil && !u.IsActive) {
		return nil, domain.ErrUnauthenticated
	}
	if err != nil {
		return nil, err
	}
	codes, err := s.users.PermissionCodes(ctx, userID)
	if err != nil {
		return nil, err
	}
	set = make(map[string]struct{}, len(codes))
	for _, c := range codes {
		set[c] = struct{}{}
	}

	s.mu.Lock()
	s.cache[userID] = set
	s.mu.Unlock()
	return set, nil
}

func (s *PermissionService) Invalidate(userID int64) {
	s.mu.Lock()
	delete(s.cache, userID)
	s.mu.Unlock()
}

func (s *PermissionService) InvalidateAll() {
	s.mu.Lock()
	s.cache = map[int64]map[string]struct{}{}
	s.mu.Unlock()
}

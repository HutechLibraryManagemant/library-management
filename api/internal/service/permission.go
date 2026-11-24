// Package service chứa quy định nghiệp vụ (QĐ1–QĐ7).
package service

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/HutechLibraryManagemant/library-management/api/internal/domain"
)

// cacheTTL giới hạn thời gian dùng lại tập quyền đã nạp. Đường sửa quyền nào
// quên gọi Invalidate, hoặc sửa thẳng trong CSDL (khóa tài khoản, gỡ vai trò),
// vẫn có hiệu lực sau tối đa chừng này.
const cacheTTL = 30 * time.Second

// userLoader là phần của repository.UserRepo mà PermissionService cần.
type userLoader interface {
	FindByID(ctx context.Context, id int64) (*domain.User, error)
	PermissionCodes(ctx context.Context, userID int64) ([]string, error)
}

type cacheEntry struct {
	codes   map[string]struct{}
	expires time.Time
}

// PermissionService nạp tập quyền hiệu lực của tài khoản và cache trong bộ nhớ
// tối đa cacheTTL. Mọi thao tác đổi quyền của vai trò, gán/gỡ vai trò hay khóa
// tài khoản phải gọi Invalidate/InvalidateAll để thay đổi có hiệu lực ngay.
type PermissionService struct {
	users userLoader
	now   func() time.Time
	mu    sync.RWMutex
	cache map[int64]cacheEntry
}

func NewPermissionService(users userLoader) *PermissionService {
	return &PermissionService{users: users, now: time.Now, cache: map[int64]cacheEntry{}}
}

// ForUser trả domain.ErrUnauthenticated nếu tài khoản không tồn tại hoặc bị khóa.
func (s *PermissionService) ForUser(ctx context.Context, userID int64) (map[string]struct{}, error) {
	s.mu.RLock()
	e, ok := s.cache[userID]
	s.mu.RUnlock()
	if ok && s.now().Before(e.expires) {
		return e.codes, nil
	}

	u, err := s.users.FindByID(ctx, userID)
	if errors.Is(err, domain.ErrNotFound) || (err == nil && !u.IsActive) {
		s.Invalidate(userID)
		return nil, domain.ErrUnauthenticated
	}
	if err != nil {
		return nil, err
	}
	codes, err := s.users.PermissionCodes(ctx, userID)
	if err != nil {
		return nil, err
	}
	set := make(map[string]struct{}, len(codes))
	for _, c := range codes {
		set[c] = struct{}{}
	}

	s.mu.Lock()
	s.cache[userID] = cacheEntry{codes: set, expires: s.now().Add(cacheTTL)}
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
	s.cache = map[int64]cacheEntry{}
	s.mu.Unlock()
}

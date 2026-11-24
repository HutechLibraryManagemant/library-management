package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/HutechLibraryManagemant/library-management/api/internal/domain"
)

// fakeUsers giả lập CSDL: một tài khoản id 1, đếm số lần nạp quyền.
type fakeUsers struct {
	active bool
	codes  []string
	loads  int
}

func (f *fakeUsers) FindByID(_ context.Context, id int64) (*domain.User, error) {
	if id != 1 {
		return nil, domain.ErrNotFound
	}
	return &domain.User{ID: 1, IsActive: f.active}, nil
}

func (f *fakeUsers) PermissionCodes(context.Context, int64) ([]string, error) {
	f.loads++
	return f.codes, nil
}

func newService(users *fakeUsers) (*PermissionService, *time.Time) {
	clock := time.Date(2026, 11, 14, 9, 0, 0, 0, time.UTC)
	s := NewPermissionService(users)
	s.now = func() time.Time { return clock }
	return s, &clock
}

func TestForUserCachesWithinTTL(t *testing.T) {
	users := &fakeUsers{active: true, codes: []string{"loan:create"}}
	s, _ := newService(users)
	ctx := context.Background()

	for range 3 {
		set, err := s.ForUser(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := set["loan:create"]; !ok {
			t.Fatal("thiếu quyền loan:create")
		}
	}
	if users.loads != 1 {
		t.Fatalf("nạp quyền %d lần trong TTL, muốn 1", users.loads)
	}
}

// Sửa thẳng trong CSDL (không gọi Invalidate) vẫn có hiệu lực sau TTL.
func TestForUserReloadsAfterTTL(t *testing.T) {
	users := &fakeUsers{active: true, codes: []string{"loan:create"}}
	s, clock := newService(users)
	ctx := context.Background()
	if _, err := s.ForUser(ctx, 1); err != nil {
		t.Fatal(err)
	}

	users.codes = nil // gỡ quyền
	*clock = clock.Add(cacheTTL + time.Second)
	set, err := s.ForUser(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := set["loan:create"]; ok {
		t.Fatal("quyền đã gỡ vẫn còn sau TTL")
	}

	users.active = false // khóa tài khoản
	*clock = clock.Add(cacheTTL + time.Second)
	if _, err := s.ForUser(ctx, 1); !errors.Is(err, domain.ErrUnauthenticated) {
		t.Fatalf("tài khoản bị khóa: err = %v, muốn ErrUnauthenticated", err)
	}
}

func TestInvalidateTakesEffectImmediately(t *testing.T) {
	users := &fakeUsers{active: true, codes: []string{"loan:create"}}
	s, _ := newService(users)
	ctx := context.Background()
	if _, err := s.ForUser(ctx, 1); err != nil {
		t.Fatal(err)
	}

	users.active = false
	s.Invalidate(1)
	if _, err := s.ForUser(ctx, 1); !errors.Is(err, domain.ErrUnauthenticated) {
		t.Fatalf("sau Invalidate: err = %v, muốn ErrUnauthenticated", err)
	}
}

func TestUnknownUser(t *testing.T) {
	s, _ := newService(&fakeUsers{active: true})
	if _, err := s.ForUser(context.Background(), 99); !errors.Is(err, domain.ErrUnauthenticated) {
		t.Fatalf("err = %v, muốn ErrUnauthenticated", err)
	}
}

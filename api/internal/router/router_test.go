package router

import (
	"strings"
	"testing"

	"github.com/HutechLibraryManagemant/library-management/api/internal/domain/perm"
	"github.com/HutechLibraryManagemant/library-management/api/internal/handler"
)

// Mọi route trong /me và /admin phải gắn một mã quyền có thật.
func TestProtectedRoutesHaveKnownPermission(t *testing.T) {
	known := map[string]bool{}
	for _, code := range perm.All {
		known[code] = true
	}
	seen := map[string]bool{}
	for _, rt := range Protected(&handler.Handler{}) {
		key := rt.Method + " " + rt.Path
		if seen[key] {
			t.Errorf("route trùng: %s", key)
		}
		seen[key] = true
		if !strings.HasPrefix(rt.Path, "/me/") && !strings.HasPrefix(rt.Path, "/admin/") {
			t.Errorf("%s: route cần quyền phải nằm dưới /me hoặc /admin", key)
		}
		if !known[rt.Permission] {
			t.Errorf("%s: mã quyền %q không có trong perm.All", key, rt.Permission)
		}
		if rt.Handler == nil {
			t.Errorf("%s: thiếu handler", key)
		}
	}
}

func TestPermissionCodesUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, code := range perm.All {
		if seen[code] {
			t.Errorf("mã quyền trùng: %s", code)
		}
		seen[code] = true
	}
	if len(perm.All) != 17 {
		t.Errorf("có %d mã quyền, thiết kế có 17", len(perm.All))
	}
}

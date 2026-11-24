package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/HutechLibraryManagemant/library-management/api/internal/auth"
	"github.com/HutechLibraryManagemant/library-management/api/internal/domain"
)

const secret = "test-secret-test-secret-test-secret!"

// fakePerms thay PermissionService: user 1 có loan:create, user 2 bị khóa.
type fakePerms struct{}

func (fakePerms) ForUser(_ context.Context, userID int64) (map[string]struct{}, error) {
	if userID == 2 {
		return nil, domain.ErrUnauthenticated
	}
	return map[string]struct{}{"loan:create": {}}, nil
}

func newEngine() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	g := r.Group("", AuthJWT(secret, fakePerms{}))
	g.POST("/loans", RequirePermission("loan:create"), func(c *gin.Context) { c.Status(http.StatusCreated) })
	g.PUT("/settings", RequirePermission("setting:update"), func(c *gin.Context) { c.Status(http.StatusOK) })
	return r
}

func do(r *gin.Engine, method, path string, userID int64) int {
	req := httptest.NewRequest(method, path, nil)
	if userID > 0 {
		token, _ := auth.Sign(userID, secret, time.Hour, time.Now())
		req.AddCookie(&http.Cookie{Name: CookieName, Value: token})
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w.Code
}

func TestRBAC(t *testing.T) {
	r := newEngine()
	cases := []struct {
		name         string
		method, path string
		userID       int64
		want         int
	}{
		{"chưa đăng nhập", http.MethodPost, "/loans", 0, http.StatusUnauthorized},
		{"có quyền", http.MethodPost, "/loans", 1, http.StatusCreated},
		{"thiếu quyền", http.MethodPut, "/settings", 1, http.StatusForbidden},
		{"tài khoản bị khóa", http.MethodPost, "/loans", 2, http.StatusUnauthorized},
	}
	for _, tc := range cases {
		if got := do(r, tc.method, tc.path, tc.userID); got != tc.want {
			t.Errorf("%s: %s %s = %d, muốn %d", tc.name, tc.method, tc.path, got, tc.want)
		}
	}
}

func TestRejectsBadToken(t *testing.T) {
	r := newEngine()
	req := httptest.NewRequest(http.MethodPost, "/loans", nil)
	req.AddCookie(&http.Cookie{Name: CookieName, Value: "khong-phai-jwt"})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("token rác = %d, muốn 401", w.Code)
	}
}

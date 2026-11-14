package middleware

import (
	"github.com/gin-gonic/gin"

	"github.com/HutechLibraryManagemant/library-management/api/internal/auth"
	"github.com/HutechLibraryManagemant/library-management/api/internal/domain"
	"github.com/HutechLibraryManagemant/library-management/api/internal/httpx"
)

// RequirePermission chặn request khi tài khoản thiếu mã quyền code.
// Phải đứng sau AuthJWT.
func RequirePermission(code string) gin.HandlerFunc {
	return func(c *gin.Context) {
		p, ok := auth.CurrentPrincipal(c)
		if !ok {
			httpx.Abort(c, domain.ErrUnauthenticated)
			return
		}
		if !p.Can(code) {
			httpx.Abort(c, domain.Forbidden(code))
			return
		}
		c.Next()
	}
}

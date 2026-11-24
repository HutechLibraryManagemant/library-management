// Package middleware xác thực JWT và kiểm tra mã quyền.
package middleware

import (
	"context"

	"github.com/gin-gonic/gin"

	"github.com/HutechLibraryManagemant/library-management/api/internal/auth"
	"github.com/HutechLibraryManagemant/library-management/api/internal/domain"
	"github.com/HutechLibraryManagemant/library-management/api/internal/httpx"
)

const CookieName = "access_token"

// PermissionLoader trả tập quyền hiệu lực của tài khoản (service.PermissionService).
type PermissionLoader interface {
	ForUser(ctx context.Context, userID int64) (map[string]struct{}, error)
}

// AuthJWT đọc cookie, kiểm tra token rồi nạp quyền vào Principal của request.
func AuthJWT(secret string, perms PermissionLoader) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw, err := c.Cookie(CookieName)
		if err != nil {
			httpx.Abort(c, domain.ErrUnauthenticated)
			return
		}
		userID, err := auth.Parse(raw, secret)
		if err != nil {
			httpx.Abort(c, domain.ErrUnauthenticated)
			return
		}
		set, err := perms.ForUser(c.Request.Context(), userID)
		if err != nil {
			httpx.Abort(c, err)
			return
		}
		auth.SetPrincipal(c, auth.Principal{UserID: userID, Permissions: set})
		c.Next()
	}
}

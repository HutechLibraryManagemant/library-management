// Package handler nhận request, bind DTO, gọi service và trả JSON.
package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/HutechLibraryManagemant/library-management/api/internal/domain"
	"github.com/HutechLibraryManagemant/library-management/api/internal/httpx"
)

// Handlers gom các handler để router gắn vào route.
type Handlers struct {
	Auth *AuthHandler
}

func Health(c *gin.Context) {
	c.JSON(200, gin.H{"status": "ok"})
}

// NotImplemented giữ chỗ cho route đã khai báo quyền nhưng chưa làm (sprint sau).
func NotImplemented(c *gin.Context) {
	httpx.Abort(c, domain.ErrNotImplemented)
}

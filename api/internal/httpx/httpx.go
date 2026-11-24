// Package httpx viết phản hồi lỗi theo quy ước {"error": {"code", "message"}}.
package httpx

import (
	"errors"
	"log"

	"github.com/gin-gonic/gin"

	"github.com/HutechLibraryManagemant/library-management/api/internal/domain"
)

// Abort dừng request với lỗi; lỗi không phải AppError được log và trả 500.
func Abort(c *gin.Context, err error) {
	var appErr *domain.AppError
	if !errors.As(err, &appErr) {
		log.Printf("lỗi %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		appErr = domain.ErrInternal
	}
	c.AbortWithStatusJSON(appErr.Status, gin.H{
		"error": gin.H{"code": appErr.Code, "message": appErr.Message},
	})
}

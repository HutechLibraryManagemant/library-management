// Package handler nhận request, bind DTO, gọi service và trả JSON.
package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/HutechLibraryManagemant/library-management/api/internal/auth"
	"github.com/HutechLibraryManagemant/library-management/api/internal/domain"
	"github.com/HutechLibraryManagemant/library-management/api/internal/httpx"
	"github.com/HutechLibraryManagemant/library-management/api/internal/service"
)

// Handler gom các service; mỗi method là một API (xem router.go).
type Handler struct {
	Auth     *service.AuthService
	Catalog  *service.CatalogService
	Readers  *service.ReaderService
	Loans    *service.LoanService
	Fines    *service.FineService
	Me       *service.MeService
	Reports  *service.ReportService
	Settings *service.SettingService
	Staff    *service.StaffService
	Roles    *service.RoleService

	CookieMaxAge int
	SecureCookie bool
}

func Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// NotImplemented giữ chỗ cho route đã khai báo quyền nhưng chưa làm.
func NotImplemented(c *gin.Context) {
	httpx.Abort(c, domain.ErrNotImplemented)
}

// ---------- Tiện ích dùng chung ----------

func bind(c *gin.Context, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		httpx.Abort(c, domain.BadRequest("Dữ liệu gửi lên không hợp lệ hoặc thiếu trường bắt buộc"))
		return false
	}
	return true
}

func idParam(c *gin.Context, name string) (int64, bool) {
	id, err := strconv.ParseInt(c.Param(name), 10, 64)
	if err != nil || id <= 0 {
		httpx.Abort(c, domain.BadRequest("Mã "+name+" không hợp lệ"))
		return 0, false
	}
	return id, true
}

func queryInt(c *gin.Context, name string) int {
	v, _ := strconv.Atoi(c.Query(name))
	return v
}

func page(c *gin.Context) service.Page {
	return service.NewPage(queryInt(c, "page"), queryInt(c, "page_size"))
}

func userID(c *gin.Context) int64 {
	p, _ := auth.CurrentPrincipal(c)
	return p.UserID
}

// reply trả data (status 200, hoặc status truyền vào) hoặc lỗi.
func reply(c *gin.Context, data any, err error, status ...int) {
	if err != nil {
		httpx.Abort(c, err)
		return
	}
	code := http.StatusOK
	if len(status) > 0 {
		code = status[0]
	}
	if data == nil {
		c.Status(code)
		return
	}
	c.JSON(code, data)
}

// Package router khai báo mọi route và mã quyền của từng route.
package router

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/HutechLibraryManagemant/library-management/api/internal/domain"
	"github.com/HutechLibraryManagemant/library-management/api/internal/domain/perm"
	"github.com/HutechLibraryManagemant/library-management/api/internal/handler"
	"github.com/HutechLibraryManagemant/library-management/api/internal/httpx"
	"github.com/HutechLibraryManagemant/library-management/api/internal/middleware"
	"github.com/HutechLibraryManagemant/library-management/api/web"
)

// Route là một API cần quyền. Mọi route trong /me và /admin phải nằm ở đây
// để không route nào bị quên gắn RequirePermission (router_test kiểm tra).
type Route struct {
	Method     string
	Path       string
	Permission string
	Handler    gin.HandlerFunc
}

// Protected khớp bảng API trong docs/DESIGN.md.
func Protected(h *handler.Handler) []Route {
	const get, post, put, patch, del = http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete
	return []Route{
		// Độc giả tự phục vụ (YC09, YC12, YC14)
		{get, "/me/card", perm.SelfRead, h.MyCard},
		{get, "/me/loans", perm.SelfRead, h.MyLoans},
		{post, "/me/loans/:itemId/renew", perm.SelfRenew, h.RenewLoan},
		{get, "/me/fines", perm.SelfRead, h.MyFines},
		{get, "/me/reservations", perm.SelfReserve, h.MyReservations},
		{post, "/me/reservations", perm.SelfReserve, h.Reserve},
		{del, "/me/reservations/:id", perm.SelfReserve, h.CancelReservation},

		{get, "/admin/dashboard", perm.AdminAccess, h.Dashboard},

		// Sách (YC04)
		{get, "/admin/books", perm.BookManage, h.SearchBooks},
		{post, "/admin/books", perm.BookManage, h.CreateBook},
		{get, "/admin/books/:id", perm.BookManage, h.GetBook},
		{put, "/admin/books/:id", perm.BookManage, h.UpdateBook},
		{del, "/admin/books/:id", perm.BookManage, h.DeleteBook},
		{get, "/admin/books/:id/copies", perm.BookManage, h.ListCopies},
		{post, "/admin/books/:id/copies", perm.BookManage, h.AddCopies},

		// Đọc danh mục chỉ cần vào khu quản trị (form sách dùng); sửa cần catalog:manage
		{get, "/admin/categories", perm.AdminAccess, h.ListNamed("categories")},
		{post, "/admin/categories", perm.CatalogManage, h.CreateNamed("categories")},
		{put, "/admin/categories/:id", perm.CatalogManage, h.UpdateNamed("categories")},
		{get, "/admin/authors", perm.AdminAccess, h.ListNamed("authors")},
		{post, "/admin/authors", perm.CatalogManage, h.CreateNamed("authors")},
		{put, "/admin/authors/:id", perm.CatalogManage, h.UpdateNamed("authors")},
		{get, "/admin/publishers", perm.AdminAccess, h.ListNamed("publishers")},
		{post, "/admin/publishers", perm.CatalogManage, h.CreateNamed("publishers")},
		{put, "/admin/publishers/:id", perm.CatalogManage, h.UpdateNamed("publishers")},

		// Độc giả, thẻ (YC02, YC03)
		{get, "/admin/readers", perm.ReaderRead, h.ListReaders},
		{post, "/admin/readers", perm.ReaderCreate, h.CreateReader},
		{get, "/admin/readers/:id", perm.ReaderRead, h.GetReader},
		{post, "/admin/readers/:id/card/renew", perm.CardManage, h.RenewCard},
		{patch, "/admin/cards/:id", perm.CardManage, h.SetCardStatus},

		// Mượn, trả, phí mượn, phạt, đặt giữ (YC06, YC07, YC16, YC08, YC14)
		{get, "/admin/loans/check", perm.LoanCreate, h.CheckCard},
		{get, "/admin/loans/copy", perm.LoanCreate, h.LookupCopy},
		{post, "/admin/loans", perm.LoanCreate, h.Borrow},
		{get, "/admin/borrow-payments/:id", perm.LoanCreate, h.GetBorrowPayment},
		{post, "/admin/borrow-payments/:id/cancel", perm.LoanCreate, h.CancelBorrowPayment},
		{get, "/admin/returns/lookup", perm.LoanReturn, h.ReturnLookup},
		{post, "/admin/returns", perm.LoanReturn, h.Return},
		{get, "/admin/payments", perm.FineCollect, h.ListPayments},
		{get, "/admin/payments/debt", perm.FineCollect, h.DebtByCard},
		{post, "/admin/payments", perm.FineCollect, h.CollectPayment},
		{get, "/admin/reservations", perm.LoanCreate, h.AdminReservations},

		// Báo cáo, quy định (YC13, YC10)
		{get, "/admin/reports/:type", perm.ReportView, h.Report},
		{get, "/admin/settings", perm.SettingRead, h.GetSettings},
		{put, "/admin/settings", perm.SettingUpdate, h.UpdateSettings},

		// Nhân viên, vai trò (YC11, YC15)
		{get, "/admin/staff", perm.UserManage, h.ListStaff},
		{post, "/admin/staff", perm.UserManage, h.CreateStaff},
		{patch, "/admin/staff/:id", perm.UserManage, h.UpdateStaff},
		{put, "/admin/staff/:id/roles", perm.RoleManage, h.AssignRoles},
		{get, "/admin/permissions", perm.RoleManage, h.ListPermissions},
		{get, "/admin/roles", perm.RoleManage, h.ListRoles},
		{post, "/admin/roles", perm.RoleManage, h.CreateRole},
		{put, "/admin/roles/:id", perm.RoleManage, h.UpdateRole},
		{del, "/admin/roles/:id", perm.RoleManage, h.DeleteRole},
	}
}

func New(jwtSecret string, h *handler.Handler, perms middleware.PermissionLoader) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	_ = r.SetTrustedProxies(nil)

	v1 := r.Group("/api/v1")
	v1.GET("/health", handler.Health)
	v1.POST("/auth/login", h.Login)
	v1.POST("/auth/register", h.Register)
	v1.GET("/books", h.SearchBooks)
	v1.GET("/books/:id", h.GetBook)
	v1.GET("/categories", h.ListNamed("categories"))
	v1.GET("/library", h.LibraryInfo)
	// VNPay gọi không kèm phiên đăng nhập; tin cậy nhờ chữ ký (YC16)
	v1.GET("/payments/vnpay/ipn", h.VNPayIPN)
	v1.GET("/payments/vnpay/return", h.VNPayReturn)
	v1.GET("/payments/vnpay/mock", h.VNPayMock)

	authed := v1.Group("", middleware.AuthJWT(jwtSecret, perms))
	authed.GET("/auth/me", h.AuthMe)
	authed.POST("/auth/logout", h.Logout)
	authed.PUT("/auth/password", h.ChangePassword)
	for _, rt := range Protected(h) {
		authed.Handle(rt.Method, rt.Path, middleware.RequirePermission(rt.Permission), rt.Handler)
	}

	spa := web.Handler()
	r.NoRoute(func(c *gin.Context) {
		if spa == nil || strings.HasPrefix(c.Request.URL.Path, "/api/") {
			httpx.Abort(c, domain.ErrNotFound)
			return
		}
		spa(c)
	})
	return r
}

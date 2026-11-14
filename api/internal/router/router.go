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

// Protected khớp bảng API trong docs/DESIGN.md. Chức năng chưa làm trỏ tới
// handler.NotImplemented (501); thay bằng handler thật ở sprint tương ứng.
func Protected() []Route {
	ni := handler.NotImplemented
	return []Route{
		{http.MethodGet, "/me/card", perm.SelfRead, ni},
		{http.MethodGet, "/me/loans", perm.SelfRead, ni},
		{http.MethodPost, "/me/loans/:itemId/renew", perm.SelfRenew, ni},
		{http.MethodGet, "/me/fines", perm.SelfRead, ni},

		{http.MethodGet, "/admin/dashboard", perm.AdminAccess, ni},

		{http.MethodGet, "/admin/books", perm.BookManage, ni},
		{http.MethodPost, "/admin/books", perm.BookManage, ni},
		{http.MethodPut, "/admin/books/:id", perm.BookManage, ni},
		{http.MethodDelete, "/admin/books/:id", perm.BookManage, ni},
		{http.MethodGet, "/admin/books/:id/copies", perm.BookManage, ni},
		{http.MethodPost, "/admin/books/:id/copies", perm.BookManage, ni},

		{http.MethodGet, "/admin/categories", perm.CatalogManage, ni},
		{http.MethodPost, "/admin/categories", perm.CatalogManage, ni},
		{http.MethodPut, "/admin/categories/:id", perm.CatalogManage, ni},
		{http.MethodGet, "/admin/authors", perm.CatalogManage, ni},
		{http.MethodPost, "/admin/authors", perm.CatalogManage, ni},
		{http.MethodPut, "/admin/authors/:id", perm.CatalogManage, ni},
		{http.MethodGet, "/admin/publishers", perm.CatalogManage, ni},
		{http.MethodPost, "/admin/publishers", perm.CatalogManage, ni},
		{http.MethodPut, "/admin/publishers/:id", perm.CatalogManage, ni},

		{http.MethodGet, "/admin/readers", perm.ReaderRead, ni},
		{http.MethodPost, "/admin/readers", perm.ReaderCreate, ni},
		{http.MethodPost, "/admin/readers/:id/card/renew", perm.CardManage, ni},
		{http.MethodPatch, "/admin/cards/:id", perm.CardManage, ni},

		{http.MethodPost, "/admin/loans", perm.LoanCreate, ni},
		{http.MethodPost, "/admin/returns", perm.LoanReturn, ni},
		{http.MethodGet, "/admin/payments", perm.FineCollect, ni},
		{http.MethodPost, "/admin/payments", perm.FineCollect, ni},
		{http.MethodGet, "/admin/reports/:type", perm.ReportView, ni},

		{http.MethodGet, "/admin/settings", perm.SettingRead, ni},
		{http.MethodPut, "/admin/settings", perm.SettingUpdate, ni},

		{http.MethodGet, "/admin/staff", perm.UserManage, ni},
		{http.MethodPost, "/admin/staff", perm.UserManage, ni},
		{http.MethodPatch, "/admin/staff/:id", perm.UserManage, ni},
		{http.MethodPut, "/admin/staff/:id/roles", perm.RoleManage, ni},
		{http.MethodGet, "/admin/permissions", perm.RoleManage, ni},
		{http.MethodGet, "/admin/roles", perm.RoleManage, ni},
		{http.MethodPost, "/admin/roles", perm.RoleManage, ni},
		{http.MethodPut, "/admin/roles/:id", perm.RoleManage, ni},
		{http.MethodDelete, "/admin/roles/:id", perm.RoleManage, ni},
	}
}

func New(jwtSecret string, h *handler.Handlers, perms middleware.PermissionLoader) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	_ = r.SetTrustedProxies(nil)

	v1 := r.Group("/api/v1")
	v1.GET("/health", handler.Health)
	v1.POST("/auth/login", h.Auth.Login)
	v1.GET("/books", handler.NotImplemented)
	v1.GET("/books/:id", handler.NotImplemented)
	v1.GET("/categories", handler.NotImplemented)

	authed := v1.Group("", middleware.AuthJWT(jwtSecret, perms))
	authed.GET("/auth/me", h.Auth.Me)
	authed.POST("/auth/logout", h.Auth.Logout)
	authed.PUT("/auth/password", handler.NotImplemented)
	for _, rt := range Protected() {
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

package handler

import (
	"net/http"
	"sort"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/HutechLibraryManagemant/library-management/api/internal/auth"
	"github.com/HutechLibraryManagemant/library-management/api/internal/domain"
	"github.com/HutechLibraryManagemant/library-management/api/internal/httpx"
	"github.com/HutechLibraryManagemant/library-management/api/internal/middleware"
	"github.com/HutechLibraryManagemant/library-management/api/internal/service"
)

type AuthHandler struct {
	svc    *service.AuthService
	maxAge int
	secure bool
}

func NewAuthHandler(svc *service.AuthService, ttl time.Duration, secureCookie bool) *AuthHandler {
	return &AuthHandler{svc: svc, maxAge: int(ttl.Seconds()), secure: secureCookie}
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// Login: POST /auth/login — đặt JWT vào cookie httpOnly.
func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Abort(c, domain.ErrBadRequest)
		return
	}
	token, user, err := h.svc.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		httpx.Abort(c, err)
		return
	}
	h.setCookie(c, token, h.maxAge)
	c.JSON(http.StatusOK, gin.H{"user": user})
}

// Logout: POST /auth/logout — xóa cookie.
func (h *AuthHandler) Logout(c *gin.Context) {
	h.setCookie(c, "", -1)
	c.Status(http.StatusNoContent)
}

// Me: GET /auth/me — người dùng, vai trò và danh sách mã quyền để Vue dựng menu.
func (h *AuthHandler) Me(c *gin.Context) {
	p, _ := auth.CurrentPrincipal(c)
	me, err := h.svc.Me(c.Request.Context(), p.UserID)
	if err != nil {
		httpx.Abort(c, err)
		return
	}
	perms := make([]string, 0, len(p.Permissions))
	for code := range p.Permissions {
		perms = append(perms, code)
	}
	sort.Strings(perms)
	c.JSON(http.StatusOK, gin.H{"user": me.User, "roles": me.Roles, "permissions": perms})
}

func (h *AuthHandler) setCookie(c *gin.Context, value string, maxAge int) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(middleware.CookieName, value, maxAge, "/", "", h.secure, true)
}

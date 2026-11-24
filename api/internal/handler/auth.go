package handler

import (
	"net/http"
	"sort"

	"github.com/gin-gonic/gin"

	"github.com/HutechLibraryManagemant/library-management/api/internal/auth"
	"github.com/HutechLibraryManagemant/library-management/api/internal/httpx"
	"github.com/HutechLibraryManagemant/library-management/api/internal/middleware"
)

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// Login: POST /auth/login — đặt JWT vào cookie httpOnly.
func (h *Handler) Login(c *gin.Context) {
	var req loginRequest
	if !bind(c, &req) {
		return
	}
	token, user, err := h.Auth.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		httpx.Abort(c, err)
		return
	}
	h.setCookie(c, token, h.CookieMaxAge)
	c.JSON(http.StatusOK, gin.H{"user": user})
}

// Logout: POST /auth/logout — xóa cookie.
func (h *Handler) Logout(c *gin.Context) {
	h.setCookie(c, "", -1)
	c.Status(http.StatusNoContent)
}

// AuthMe: GET /auth/me — người dùng, vai trò và danh sách mã quyền để Vue dựng menu.
func (h *Handler) AuthMe(c *gin.Context) {
	p, _ := auth.CurrentPrincipal(c)
	me, err := h.Auth.Me(c.Request.Context(), p.UserID)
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

type passwordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required"`
}

// ChangePassword: PUT /auth/password.
func (h *Handler) ChangePassword(c *gin.Context) {
	var req passwordRequest
	if !bind(c, &req) {
		return
	}
	err := h.Auth.ChangePassword(c.Request.Context(), userID(c), req.OldPassword, req.NewPassword)
	reply(c, nil, err, http.StatusNoContent)
}

func (h *Handler) setCookie(c *gin.Context, value string, maxAge int) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(middleware.CookieName, value, maxAge, "/", "", h.SecureCookie, true)
}

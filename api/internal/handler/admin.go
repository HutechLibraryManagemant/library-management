package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/HutechLibraryManagemant/library-management/api/internal/auth"
	"github.com/HutechLibraryManagemant/library-management/api/internal/domain"
	"github.com/HutechLibraryManagemant/library-management/api/internal/domain/perm"
	"github.com/HutechLibraryManagemant/library-management/api/internal/httpx"
	"github.com/HutechLibraryManagemant/library-management/api/internal/service"
)

// ---------- Dashboard, báo cáo, đặt giữ (YC13, YC14) ----------

func (h *Handler) Dashboard(c *gin.Context) {
	res, err := h.Reports.Dashboard(c.Request.Context())
	reply(c, res, err)
}

// Report: GET /admin/reports/:type — loans-by-category (?from=&to=), overdue, debtors.
func (h *Handler) Report(c *gin.Context) {
	ctx := c.Request.Context()
	switch c.Param("type") {
	case "loans-by-category":
		today := domain.Today(h.Reports.Now())
		from, to := today.AddDays(1-today.Day()), today
		if v := c.Query("from"); v != "" {
			d, err := domain.ParseDate(v)
			if err != nil {
				httpx.Abort(c, domain.BadRequest("Ngày bắt đầu phải có dạng YYYY-MM-DD"))
				return
			}
			from = d
		}
		if v := c.Query("to"); v != "" {
			d, err := domain.ParseDate(v)
			if err != nil {
				httpx.Abort(c, domain.BadRequest("Ngày kết thúc phải có dạng YYYY-MM-DD"))
				return
			}
			to = d
		}
		rows, err := h.Reports.LoansByCategory(ctx, from, to)
		reply(c, gin.H{"from": from, "to": to, "rows": rows}, err)
	case "overdue":
		rows, err := h.Reports.Overdue(ctx)
		reply(c, gin.H{"rows": rows}, err)
	case "debtors":
		rows, err := h.Reports.Debtors(ctx)
		reply(c, gin.H{"rows": rows}, err)
	default:
		httpx.Abort(c, domain.NotFound("REPORT_NOT_FOUND", "Không có báo cáo "+c.Param("type")))
	}
}

// AdminReservations: GET /admin/reservations?status=waiting|ready|… (rỗng = đang mở).
func (h *Handler) AdminReservations(c *gin.Context) {
	res, err := h.Reports.Reservations(c.Request.Context(), c.Query("status"))
	reply(c, res, err)
}

// ---------- Quy định (YC10) ----------

func (h *Handler) GetSettings(c *gin.Context) {
	res, err := h.Settings.List(c.Request.Context())
	reply(c, res, err)
}

type settingsRequest struct {
	Values map[string]int `json:"values" binding:"required"`
}

func (h *Handler) UpdateSettings(c *gin.Context) {
	var req settingsRequest
	if !bind(c, &req) {
		return
	}
	if err := h.Settings.Update(c.Request.Context(), req.Values); err != nil {
		httpx.Abort(c, err)
		return
	}
	h.GetSettings(c)
}

// ---------- Nhân viên (YC11) ----------

func (h *Handler) ListStaff(c *gin.Context) {
	res, err := h.Staff.List(c.Request.Context())
	reply(c, res, err)
}

// CreateStaff: gán vai trò khác mặc định (librarian) cần thêm quyền role:manage.
func (h *Handler) CreateStaff(c *gin.Context) {
	var in service.StaffInput
	if !bind(c, &in) {
		return
	}
	if p, _ := auth.CurrentPrincipal(c); len(in.RoleIDs) > 0 && !p.Can(perm.RoleManage) {
		httpx.Abort(c, domain.Forbidden(perm.RoleManage))
		return
	}
	res, err := h.Staff.Create(c.Request.Context(), userID(c), in)
	reply(c, res, err, http.StatusCreated)
}

func (h *Handler) UpdateStaff(c *gin.Context) {
	id, ok := idParam(c, "id")
	var in service.StaffUpdate
	if !ok || !bind(c, &in) {
		return
	}
	res, err := h.Staff.Update(c.Request.Context(), userID(c), id, in)
	reply(c, res, err)
}

type rolesRequest struct {
	RoleIDs []int64 `json:"role_ids" binding:"required"`
}

func (h *Handler) AssignRoles(c *gin.Context) {
	id, ok := idParam(c, "id")
	var req rolesRequest
	if !ok || !bind(c, &req) {
		return
	}
	res, err := h.Staff.AssignRoles(c.Request.Context(), userID(c), id, req.RoleIDs)
	reply(c, res, err)
}

// ---------- Vai trò và quyền (YC15) ----------

func (h *Handler) ListPermissions(c *gin.Context) {
	res, err := h.Roles.Permissions(c.Request.Context())
	reply(c, res, err)
}

func (h *Handler) ListRoles(c *gin.Context) {
	res, err := h.Roles.List(c.Request.Context())
	reply(c, res, err)
}

func (h *Handler) CreateRole(c *gin.Context) {
	var in service.RoleInput
	if !bind(c, &in) {
		return
	}
	res, err := h.Roles.Save(c.Request.Context(), userID(c), 0, in)
	reply(c, res, err, http.StatusCreated)
}

func (h *Handler) UpdateRole(c *gin.Context) {
	id, ok := idParam(c, "id")
	var in service.RoleInput
	if !ok || !bind(c, &in) {
		return
	}
	res, err := h.Roles.Save(c.Request.Context(), userID(c), id, in)
	reply(c, res, err)
}

func (h *Handler) DeleteRole(c *gin.Context) {
	id, ok := idParam(c, "id")
	if !ok {
		return
	}
	reply(c, nil, h.Roles.Delete(c.Request.Context(), id), http.StatusNoContent)
}

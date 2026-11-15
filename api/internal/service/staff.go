package service

import (
	"context"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/HutechLibraryManagemant/library-management/api/internal/auth"
	"github.com/HutechLibraryManagemant/library-management/api/internal/domain"
)

// StaffService: tài khoản nhân viên và gán vai trò (YC11, YC15, QĐ7).
// Nhân viên = tài khoản không có hồ sơ độc giả.
type StaffService struct {
	Base
	Perms *PermissionService
}

type StaffRow struct {
	ID                 int64     `json:"id"`
	Email              string    `json:"email"`
	FullName           string    `json:"full_name"`
	IsActive           bool      `json:"is_active"`
	MustChangePassword bool      `json:"must_change_password"`
	CreatedAt          time.Time `json:"created_at"`
	Roles              []string  `json:"roles" gorm:"-"`
	RoleIDs            []int64   `json:"role_ids" gorm:"-"`
	RoleCodes          string    `json:"-"`
	RoleIDList         string    `json:"-"`
}

const staffSelect = `
SELECT u.id, u.email, u.full_name, u.is_active, u.must_change_password, u.created_at,
       COALESCE(string_agg(ro.code, ',' ORDER BY ro.code), '') AS role_codes,
       COALESCE(string_agg(ro.id::text, ',' ORDER BY ro.code), '') AS role_id_list
FROM users u
LEFT JOIN user_roles ur ON ur.user_id = u.id
LEFT JOIN roles ro ON ro.id = ur.role_id
WHERE NOT EXISTS (SELECT 1 FROM readers r WHERE r.user_id = u.id)`

func (r *StaffRow) splitRoles() {
	r.Roles, r.RoleIDs = []string{}, []int64{}
	if r.RoleCodes != "" {
		r.Roles = strings.Split(r.RoleCodes, ",")
	}
	for s := range strings.SplitSeq(r.RoleIDList, ",") {
		if id, err := strconv.ParseInt(s, 10, 64); err == nil {
			r.RoleIDs = append(r.RoleIDs, id)
		}
	}
}

func (s *StaffService) List(ctx context.Context) ([]StaffRow, error) {
	rows := []StaffRow{}
	if err := s.db(ctx).Raw(staffSelect + " GROUP BY u.id ORDER BY u.id").Scan(&rows).Error; err != nil {
		return nil, err
	}
	for i := range rows {
		rows[i].splitRoles()
	}
	return rows, nil
}

func (s *StaffService) get(db *gorm.DB, id int64) (*StaffRow, error) {
	var row StaffRow
	found, err := scanOne(db, &row, staffSelect+" AND u.id = ? GROUP BY u.id", id)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, domain.NotFound("STAFF_NOT_FOUND", "Không tìm thấy tài khoản nhân viên")
	}
	row.splitRoles()
	return &row, nil
}

type StaffInput struct {
	Email    string  `json:"email" binding:"required,email,max=255"`
	FullName string  `json:"full_name" binding:"required,max=100"`
	RoleIDs  []int64 `json:"role_ids"`
}

type CreatedStaff struct {
	Staff        *StaffRow `json:"staff"`
	TempPassword string    `json:"temp_password"`
}

// Create tạo tài khoản nhân viên với mật khẩu tạm. Không truyền role_ids thì
// gán vai trò librarian; truyền role_ids cần quyền role:manage (handler kiểm).
// Người tạo (actorID) phải có đủ quyền của các vai trò được gán (STAFF_OUTRANKS).
func (s *StaffService) Create(ctx context.Context, actorID int64, in StaffInput) (*CreatedStaff, error) {
	name := strings.TrimSpace(in.FullName)
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if name == "" {
		return nil, domain.BadRequest("Họ tên không được để trống")
	}
	password, err := tempPassword()
	if err != nil {
		return nil, err
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return nil, err
	}
	var id int64
	err = s.inTx(ctx, func(tx *gorm.DB) error {
		roleIDs := uniqueIDs(in.RoleIDs)
		if len(roleIDs) == 0 {
			if err := tx.Raw("SELECT id FROM roles WHERE code = ?", domain.RoleLibrarian).Scan(&roleIDs).Error; err != nil {
				return err
			}
		}
		if err := checkStaffRoles(tx, roleIDs); err != nil {
			return err
		}
		if err := ensureCoversRoles(tx, actorID, roleIDs); err != nil {
			return err
		}
		if err := tx.Raw(`INSERT INTO users (email, password_hash, full_name, must_change_password)
			VALUES (?, ?, ?, TRUE) RETURNING id`, email, hash, name).Scan(&id).Error; err != nil {
			return err
		}
		return setRoles(tx, id, roleIDs)
	})
	if isUniqueViolation(err) {
		return nil, domain.Conflict("EMAIL_TAKEN", "Email "+email+" đã có tài khoản")
	}
	if err != nil {
		return nil, err
	}
	row, err := s.get(s.db(ctx), id)
	if err != nil {
		return nil, err
	}
	return &CreatedStaff{Staff: row, TempPassword: password}, nil
}

type StaffUpdate struct {
	FullName      *string `json:"full_name" binding:"omitempty,max=100"`
	IsActive      *bool   `json:"is_active"`
	ResetPassword bool    `json:"reset_password"`
}

type UpdatedStaff struct {
	Staff        *StaffRow `json:"staff"`
	TempPassword string    `json:"temp_password,omitempty"`
}

// Update đổi tên, khóa/mở hoặc đặt lại mật khẩu tài khoản nhân viên (YC11).
func (s *StaffService) Update(ctx context.Context, actorID, id int64, in StaffUpdate) (*UpdatedStaff, error) {
	out := &UpdatedStaff{}
	err := s.inTx(ctx, func(tx *gorm.DB) error {
		target, err := s.get(tx, id)
		if err != nil {
			return err
		}
		if err := ensureNotOutranked(tx, actorID, id); err != nil {
			return err
		}
		if in.FullName != nil {
			name := strings.TrimSpace(*in.FullName)
			if name == "" {
				return domain.BadRequest("Họ tên không được để trống")
			}
			if err := tx.Exec("UPDATE users SET full_name = ? WHERE id = ?", name, id).Error; err != nil {
				return err
			}
		}
		if in.IsActive != nil && *in.IsActive != target.IsActive {
			if !*in.IsActive {
				if id == actorID {
					return domain.Rule("SELF_LOCK", "Không tự khóa tài khoản của chính mình")
				}
				if err := ensureAdminRemains(tx, id); err != nil {
					return err
				}
			}
			if err := tx.Exec("UPDATE users SET is_active = ? WHERE id = ?", *in.IsActive, id).Error; err != nil {
				return err
			}
		}
		if in.ResetPassword {
			password, err := tempPassword()
			if err != nil {
				return err
			}
			hash, err := auth.HashPassword(password)
			if err != nil {
				return err
			}
			if err := tx.Exec("UPDATE users SET password_hash = ?, must_change_password = TRUE WHERE id = ?",
				hash, id).Error; err != nil {
				return err
			}
			out.TempPassword = password
		}
		out.Staff, err = s.get(tx, id)
		return err
	})
	if err != nil {
		return nil, err
	}
	s.Perms.Invalidate(id)
	return out, nil
}

// AssignRoles thay toàn bộ vai trò của một nhân viên (YC15); giữ ít nhất 1 admin (QĐ7).
// Người gán (actorID) phải có đủ quyền của tài khoản đích và của các vai trò mới.
func (s *StaffService) AssignRoles(ctx context.Context, actorID, id int64, roleIDs []int64) (*StaffRow, error) {
	var row *StaffRow
	err := s.inTx(ctx, func(tx *gorm.DB) error {
		target, err := s.get(tx, id)
		if err != nil {
			return err
		}
		ids := uniqueIDs(roleIDs)
		if len(ids) == 0 {
			return domain.BadRequest("Nhân viên phải có ít nhất một vai trò")
		}
		if err := checkStaffRoles(tx, ids); err != nil {
			return err
		}
		if err := ensureNotOutranked(tx, actorID, id); err != nil {
			return err
		}
		if err := ensureCoversRoles(tx, actorID, ids); err != nil {
			return err
		}
		var keepsAdmin bool
		if err := tx.Raw("SELECT EXISTS (SELECT 1 FROM roles WHERE id IN ? AND code = ?)", ids, domain.RoleAdmin).
			Scan(&keepsAdmin).Error; err != nil {
			return err
		}
		if !keepsAdmin && target.IsActive && slices.Contains(target.Roles, domain.RoleAdmin) {
			if err := ensureAdminRemains(tx, id); err != nil {
				return err
			}
		}
		if err := setRoles(tx, id, ids); err != nil {
			return err
		}
		row, err = s.get(tx, id)
		return err
	})
	if err != nil {
		return nil, err
	}
	s.Perms.Invalidate(id)
	return row, nil
}

// checkStaffRoles: vai trò phải tồn tại và không được là reader (reader cần hồ sơ độc giả).
func checkStaffRoles(tx *gorm.DB, ids []int64) error {
	var rows []struct {
		ID   int64
		Code string
	}
	if err := tx.Raw("SELECT id, code FROM roles WHERE id IN ?", ids).Scan(&rows).Error; err != nil {
		return err
	}
	if len(rows) != len(ids) {
		return domain.BadRequest("Có vai trò không tồn tại")
	}
	for _, r := range rows {
		if r.Code == domain.RoleReader {
			return domain.Rule("INVALID_ROLE", "Vai trò reader chỉ dành cho độc giả có thẻ")
		}
	}
	return nil
}

func setRoles(tx *gorm.DB, userID int64, roleIDs []int64) error {
	if err := tx.Exec("DELETE FROM user_roles WHERE user_id = ?", userID).Error; err != nil {
		return err
	}
	for _, rid := range roleIDs {
		if err := tx.Exec("INSERT INTO user_roles (user_id, role_id) VALUES (?, ?)", userID, rid).Error; err != nil {
			return err
		}
	}
	return nil
}

// ensureNotOutranked báo STAFF_OUTRANKS nếu tài khoản targetID có quyền mà actorID không có.
// Đặt lại mật khẩu trả mật khẩu tạm cho người thao tác, nên nếu không chặn, người chỉ có
// user:manage sẽ chiếm được tài khoản admin (hoặc bất kỳ tài khoản quyền cao hơn).
func ensureNotOutranked(tx *gorm.DB, actorID, targetID int64) error {
	var roleIDs []int64
	if err := tx.Raw("SELECT role_id FROM user_roles WHERE user_id = ?", targetID).Scan(&roleIDs).Error; err != nil {
		return err
	}
	return ensureCoversRoles(tx, actorID, roleIDs)
}

// ensureCoversRoles báo STAFF_OUTRANKS nếu các vai trò roleIDs có quyền (trừ self:*) mà
// actorID không có. Dùng khi tạo nhân viên (người tạo nhận mật khẩu tạm) và khi gán vai trò.
func ensureCoversRoles(tx *gorm.DB, actorID int64, roleIDs []int64) error {
	var permIDs []int64
	if len(roleIDs) > 0 {
		if err := tx.Raw("SELECT DISTINCT permission_id FROM role_permissions WHERE role_id IN ?", roleIDs).
			Scan(&permIDs).Error; err != nil {
			return err
		}
	}
	lacks, err := actorLacks(tx, actorID, permIDs)
	if err != nil {
		return err
	}
	if lacks {
		return domain.Rule("STAFF_OUTRANKS", "Không được tạo hoặc sửa tài khoản có quyền mà bạn không có")
	}
	return nil
}

// ensureGrantable báo ROLE_OUTRANKS nếu permIDs có quyền mà actorID không có. Nếu không chặn,
// người có role:manage tự thêm quyền bất kỳ vào một vai trò rồi gán vai trò đó cho mình.
func ensureGrantable(tx *gorm.DB, actorID int64, permIDs []int64) error {
	lacks, err := actorLacks(tx, actorID, permIDs)
	if err != nil {
		return err
	}
	if lacks {
		return domain.Rule("ROLE_OUTRANKS", "Không được cấp hoặc sửa vai trò có quyền mà bạn không có")
	}
	return nil
}

// actorLacks cho biết trong permIDs (trừ self:*) có quyền nào mà actorID không có.
func actorLacks(tx *gorm.DB, actorID int64, permIDs []int64) (bool, error) {
	if len(permIDs) == 0 {
		return false, nil
	}
	var lacks bool
	err := tx.Raw(`SELECT EXISTS (
		SELECT id FROM permissions WHERE id IN ? AND code NOT LIKE 'self:%'
		EXCEPT
		SELECT rp.permission_id FROM user_roles ur
		JOIN role_permissions rp ON rp.role_id = ur.role_id
		WHERE ur.user_id = ?)`, permIDs, actorID).Scan(&lacks).Error
	return lacks, err
}

// ensureAdminRemains báo LAST_ADMIN nếu bỏ tài khoản userID khỏi nhóm admin đang hoạt động
// thì không còn admin nào (QĐ7). Khóa các dòng admin để hai thao tác song song không cùng lọt.
func ensureAdminRemains(tx *gorm.DB, userID int64) error {
	var others []int64
	if err := tx.Raw(`SELECT u.id FROM users u JOIN user_roles ur ON ur.user_id = u.id
		JOIN roles r ON r.id = ur.role_id
		WHERE r.code = ? AND u.is_active AND u.id <> ? FOR UPDATE OF u`, domain.RoleAdmin, userID).
		Scan(&others).Error; err != nil {
		return err
	}
	if len(others) == 0 {
		return domain.Rule("LAST_ADMIN", "Phải còn ít nhất một tài khoản quản trị viên đang hoạt động")
	}
	return nil
}

// ---------- Vai trò và quyền (YC15) ----------

type RoleService struct {
	Base
	Perms *PermissionService
}

type PermissionRow struct {
	ID     int64  `json:"id"`
	Code   string `json:"code"`
	Name   string `json:"name"`
	Module string `json:"module"`
}

type RoleRow struct {
	ID          int64    `json:"id"`
	Code        string   `json:"code"`
	Name        string   `json:"name"`
	Description *string  `json:"description"`
	IsSystem    bool     `json:"is_system"`
	UserCount   int      `json:"user_count"`
	Permissions []string `json:"permissions" gorm:"-"`
	PermCodes   string   `json:"-"`
}

func (s *RoleService) Permissions(ctx context.Context) ([]PermissionRow, error) {
	rows := []PermissionRow{}
	err := s.db(ctx).Raw("SELECT id, code, name, module FROM permissions ORDER BY id").Scan(&rows).Error
	return rows, err
}

const roleSelect = `
SELECT ro.id, ro.code, ro.name, ro.description, ro.is_system,
       (SELECT count(*) FROM user_roles ur WHERE ur.role_id = ro.id) AS user_count,
       COALESCE((SELECT string_agg(p.code, ',' ORDER BY p.id) FROM role_permissions rp
                 JOIN permissions p ON p.id = rp.permission_id WHERE rp.role_id = ro.id), '') AS perm_codes
FROM roles ro`

func (s *RoleService) List(ctx context.Context) ([]RoleRow, error) {
	rows := []RoleRow{}
	if err := s.db(ctx).Raw(roleSelect + " ORDER BY ro.is_system DESC, ro.id").Scan(&rows).Error; err != nil {
		return nil, err
	}
	for i := range rows {
		rows[i].splitPerms()
	}
	return rows, nil
}

func (r *RoleRow) splitPerms() {
	r.Permissions = []string{}
	if r.PermCodes != "" {
		r.Permissions = strings.Split(r.PermCodes, ",")
	}
}

func (s *RoleService) get(db *gorm.DB, id int64) (*RoleRow, error) {
	var row RoleRow
	found, err := scanOne(db, &row, roleSelect+" WHERE ro.id = ?", id)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, domain.NotFound("ROLE_NOT_FOUND", "Không tìm thấy vai trò")
	}
	row.splitPerms()
	return &row, nil
}

type RoleInput struct {
	Code        string   `json:"code" binding:"omitempty,max=50"`
	Name        string   `json:"name" binding:"required,max=100"`
	Description *string  `json:"description" binding:"omitempty,max=255"`
	Permissions []string `json:"permissions"`
}

var roleCodePattern = regexp.MustCompile(`^[a-z][a-z0-9_]{1,49}$`)

// Save tạo (id = 0) hoặc sửa vai trò kèm tập quyền. Vai trò admin bị khóa (QĐ7).
// Người thao tác (actorID) chỉ cấp được quyền mình có (ROLE_OUTRANKS).
func (s *RoleService) Save(ctx context.Context, actorID, id int64, in RoleInput) (*RoleRow, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, domain.BadRequest("Tên vai trò không được để trống")
	}
	var row *RoleRow
	err := s.inTx(ctx, func(tx *gorm.DB) error {
		var permIDs []int64
		codes := uniqueStrings(in.Permissions)
		if len(codes) > 0 {
			if err := tx.Raw("SELECT id FROM permissions WHERE code IN ?", codes).Scan(&permIDs).Error; err != nil {
				return err
			}
			if len(permIDs) != len(codes) {
				return domain.BadRequest("Có mã quyền không tồn tại")
			}
		}
		if err := ensureGrantable(tx, actorID, permIDs); err != nil {
			return err
		}
		if id == 0 {
			code := strings.TrimSpace(in.Code)
			if !roleCodePattern.MatchString(code) {
				return domain.BadRequest("Mã vai trò gồm chữ thường, số, dấu _ và bắt đầu bằng chữ (2–50 ký tự)")
			}
			if err := tx.Raw(`INSERT INTO roles (code, name, description) VALUES (?, ?, ?) RETURNING id`,
				code, name, trimPtr(in.Description)).Scan(&id).Error; err != nil {
				return err
			}
		} else {
			cur, err := s.get(tx, id)
			if err != nil {
				return err
			}
			if cur.Code == domain.RoleAdmin {
				return domain.Rule("SYSTEM_ROLE_LOCKED", "Vai trò admin luôn có đủ mọi quyền, không sửa được")
			}
			var curPerms []int64
			if err := tx.Raw("SELECT permission_id FROM role_permissions WHERE role_id = ?", id).
				Scan(&curPerms).Error; err != nil {
				return err
			}
			if err := ensureGrantable(tx, actorID, curPerms); err != nil {
				return err
			}
			if err := tx.Exec("UPDATE roles SET name = ?, description = ? WHERE id = ?",
				name, trimPtr(in.Description), id).Error; err != nil {
				return err
			}
			if err := tx.Exec("DELETE FROM role_permissions WHERE role_id = ?", id).Error; err != nil {
				return err
			}
		}
		for _, pid := range permIDs {
			if err := tx.Exec("INSERT INTO role_permissions (role_id, permission_id) VALUES (?, ?)", id, pid).Error; err != nil {
				return err
			}
		}
		var err error
		row, err = s.get(tx, id)
		return err
	})
	if isUniqueViolation(err) {
		return nil, domain.Conflict("ROLE_CODE_TAKEN", "Mã vai trò đã có")
	}
	if err != nil {
		return nil, err
	}
	s.Perms.InvalidateAll()
	return row, nil
}

// Delete xóa vai trò tự tạo không còn ai giữ (QĐ7).
func (s *RoleService) Delete(ctx context.Context, id int64) error {
	err := s.inTx(ctx, func(tx *gorm.DB) error {
		cur, err := s.get(tx, id)
		if err != nil {
			return err
		}
		if cur.IsSystem {
			return domain.Rule("SYSTEM_ROLE_LOCKED", "Không xóa được vai trò hệ thống "+cur.Code)
		}
		if cur.UserCount > 0 {
			return domain.Rule("ROLE_IN_USE", "Vai trò đang được gán cho tài khoản, gỡ trước khi xóa")
		}
		return tx.Exec("DELETE FROM roles WHERE id = ?", id).Error
	})
	if err == nil {
		s.Perms.InvalidateAll()
	}
	return err
}

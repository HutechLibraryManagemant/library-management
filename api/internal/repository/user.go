// Package repository chỉ truy vấn dữ liệu, không chứa quy định nghiệp vụ.
package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/HutechLibraryManagemant/library-management/api/internal/domain"
)

type UserRepo struct{ db *gorm.DB }

func NewUserRepo(db *gorm.DB) *UserRepo { return &UserRepo{db: db} }

// FindByEmail trả domain.ErrNotFound khi không có tài khoản.
func (r *UserRepo) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	return r.first(ctx, "email = ?", email)
}

func (r *UserRepo) FindByID(ctx context.Context, id int64) (*domain.User, error) {
	return r.first(ctx, "id = ?", id)
}

func (r *UserRepo) first(ctx context.Context, query string, arg any) (*domain.User, error) {
	var u domain.User
	err := r.db.WithContext(ctx).Where(query, arg).First(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrNotFound
	}
	return &u, err
}

func (r *UserRepo) RoleCodes(ctx context.Context, userID int64) ([]string, error) {
	var codes []string
	err := r.db.WithContext(ctx).Raw(`
		SELECT r.code FROM user_roles ur
		JOIN roles r ON r.id = ur.role_id
		WHERE ur.user_id = ? ORDER BY r.code`, userID).Scan(&codes).Error
	return codes, err
}

// PermissionCodes trả tập quyền hiệu lực = hợp quyền của mọi vai trò được gán (QĐ7).
func (r *UserRepo) PermissionCodes(ctx context.Context, userID int64) ([]string, error) {
	var codes []string
	err := r.db.WithContext(ctx).Raw(`
		SELECT DISTINCT p.code FROM user_roles ur
		JOIN role_permissions rp ON rp.role_id = ur.role_id
		JOIN permissions p ON p.id = rp.permission_id
		WHERE ur.user_id = ? ORDER BY p.code`, userID).Scan(&codes).Error
	return codes, err
}

func (r *UserRepo) CountActiveWithRole(ctx context.Context, roleCode string) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Raw(`
		SELECT COUNT(*) FROM users u
		JOIN user_roles ur ON ur.user_id = u.id
		JOIN roles r ON r.id = ur.role_id
		WHERE r.code = ? AND u.is_active`, roleCode).Scan(&n).Error
	return n, err
}

// UpdatePassword lưu mật khẩu mới và bỏ cờ bắt đổi mật khẩu.
func (r *UserRepo) UpdatePassword(ctx context.Context, userID int64, hash string) error {
	return r.db.WithContext(ctx).Exec(
		"UPDATE users SET password_hash = ?, must_change_password = FALSE WHERE id = ?", hash, userID).Error
}

// CreateWithRole tạo tài khoản và gán một vai trò trong cùng transaction.
func (r *UserRepo) CreateWithRole(ctx context.Context, u *domain.User, roleCode string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(u).Error; err != nil {
			return err
		}
		res := tx.Exec(`INSERT INTO user_roles (user_id, role_id)
			SELECT ?, id FROM roles WHERE code = ?`, u.ID, roleCode)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return errors.New("không có vai trò " + roleCode)
		}
		return nil
	})
}

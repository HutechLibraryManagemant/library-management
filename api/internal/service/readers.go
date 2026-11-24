package service

import (
	"context"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"github.com/HutechLibraryManagemant/library-management/api/internal/auth"
	"github.com/HutechLibraryManagemant/library-management/api/internal/domain"
)

// ReaderService: độc giả, lập thẻ, gia hạn và khóa thẻ (YC02, YC03, QĐ1).
type ReaderService struct{ Base }

// ReaderRow là hồ sơ độc giả kèm thẻ hiện tại và tình hình mượn/nợ.
type ReaderRow struct {
	ID            int64        `json:"id"`
	UserID        int64        `json:"user_id"`
	FullName      string       `json:"full_name"`
	Email         string       `json:"email"`
	Phone         *string      `json:"phone"`
	DateOfBirth   domain.Date  `json:"date_of_birth"`
	Gender        *string      `json:"gender"`
	Address       *string      `json:"address"`
	CardID        *int64       `json:"card_id"`
	CardNo        *string      `json:"card_no"`
	CardStatus    *string      `json:"card_status"`
	CardIssuedAt  *domain.Date `json:"card_issued_at"`
	CardExpiresAt *domain.Date `json:"card_expires_at"`
	ActiveLoans   int          `json:"active_loans"`
	OverdueLoans  int          `json:"overdue_loans"`
	Debt          int          `json:"debt"`
}

// readerSelect cần 1 tham số: ngày hôm nay (để đếm sách quá hạn).
const readerSelect = `
SELECT r.id, r.user_id, u.full_name, u.email, r.phone, r.date_of_birth, r.gender, r.address,
       c.id AS card_id, c.card_no, c.status AS card_status, c.issued_at AS card_issued_at, c.expires_at AS card_expires_at,
       (SELECT count(*) FROM loan_items li JOIN loans l ON l.id = li.loan_id
        WHERE l.reader_id = r.id AND li.returned_at IS NULL) AS active_loans,
       (SELECT count(*) FROM loan_items li JOIN loans l ON l.id = li.loan_id
        WHERE l.reader_id = r.id AND li.returned_at IS NULL AND li.due_date < ?) AS overdue_loans,
       COALESCE((SELECT sum(f.amount) FROM fines f JOIN loan_items li ON li.id = f.loan_item_id
                 JOIN loans l ON l.id = li.loan_id WHERE l.reader_id = r.id), 0)
       - COALESCE((SELECT sum(pm.amount) FROM payments pm WHERE pm.reader_id = r.id), 0) AS debt
FROM readers r
JOIN users u ON u.id = r.user_id
LEFT JOIN LATERAL (SELECT lc.id, lc.card_no, lc.status, lc.issued_at, lc.expires_at FROM library_cards lc
                   WHERE lc.reader_id = r.id ORDER BY (lc.status = 'active') DESC, lc.id DESC LIMIT 1) c ON TRUE`

func findReader(db *gorm.DB, today domain.Date, where string, args ...any) (*ReaderRow, error) {
	var row ReaderRow
	found, err := scanOne(db, &row, readerSelect+" WHERE "+where, append([]any{today}, args...)...)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, domain.NotFound("READER_NOT_FOUND", "Không tìm thấy độc giả")
	}
	return &row, nil
}

func (s *ReaderService) List(ctx context.Context, q string, p Page) (PageResult[ReaderRow], error) {
	q = strings.TrimSpace(q)
	like := likePattern(q)
	where := ` WHERE (? = '' OR u.full_name ILIKE ? OR u.email ILIKE ? OR r.phone ILIKE ? OR c.card_no ILIKE ?)`
	args := []any{q, like, like, like, like}

	db := s.db(ctx)
	var total int64
	if err := db.Raw(`SELECT count(*) FROM readers r JOIN users u ON u.id = r.user_id
		LEFT JOIN LATERAL (SELECT lc.card_no FROM library_cards lc WHERE lc.reader_id = r.id
		ORDER BY (lc.status = 'active') DESC, lc.id DESC LIMIT 1) c ON TRUE`+where, args...).Scan(&total).Error; err != nil {
		return PageResult[ReaderRow]{}, err
	}
	var rows []ReaderRow
	err := db.Raw(readerSelect+where+" ORDER BY r.id DESC LIMIT ? OFFSET ?",
		append(append([]any{s.today()}, args...), p.Size, p.Offset())...).Scan(&rows).Error
	return newPageResult(rows, p, total), err
}

func (s *ReaderService) Get(ctx context.Context, id int64) (*ReaderRow, error) {
	return findReader(s.db(ctx), s.today(), "r.id = ?", id)
}

type ReaderInput struct {
	FullName    string      `json:"full_name" binding:"required,max=100"`
	Email       string      `json:"email" binding:"required,email,max=255"`
	DateOfBirth domain.Date `json:"date_of_birth"`
	Gender      *string     `json:"gender" binding:"omitempty,oneof=Nam Nữ Khác"`
	Phone       *string     `json:"phone" binding:"omitempty,max=15"`
	Address     *string     `json:"address" binding:"omitempty,max=255"`
}

type CreatedReader struct {
	Reader       *ReaderRow `json:"reader"`
	TempPassword string     `json:"temp_password"`
}

// Create lập thẻ độc giả (YC02): tạo tài khoản vai trò reader, hồ sơ độc giả và thẻ.
// Mật khẩu tạm chỉ trả về một lần; độc giả phải đổi ở lần đăng nhập đầu.
func (s *ReaderService) Create(ctx context.Context, in ReaderInput, issuedBy int64) (*CreatedReader, error) {
	password, err := tempPassword()
	if err != nil {
		return nil, err
	}
	row, err := s.create(ctx, in, password, true, issuedBy)
	if err != nil {
		return nil, err
	}
	return &CreatedReader{Reader: row, TempPassword: password}, nil
}

// RegisterInput là form độc giả tự đăng ký trên web (YC17).
type RegisterInput struct {
	ReaderInput
	Password string `json:"password" binding:"required"`
}

// Register: độc giả tự đăng ký trên web (YC17) với mật khẩu tự đặt. Thẻ cấp ngay như lập thẻ
// tại quầy (vẫn kiểm QĐ1); người cấp thẻ ghi là chính tài khoản vừa tạo.
func (s *ReaderService) Register(ctx context.Context, in RegisterInput) (*ReaderRow, error) {
	if len([]rune(in.Password)) < 8 {
		return nil, domain.Rule("PASSWORD_TOO_SHORT", "Mật khẩu phải có ít nhất 8 ký tự")
	}
	if len(in.Password) > 72 { // giới hạn của bcrypt, tính theo byte
		return nil, domain.Rule("PASSWORD_TOO_LONG", "Mật khẩu quá dài, tối đa 72 ký tự không dấu")
	}
	return s.create(ctx, in.ReaderInput, in.Password, false, 0)
}

// create tạo tài khoản reader + hồ sơ + thẻ trong một transaction.
// issuedBy = 0: độc giả tự đăng ký, thẻ ghi người cấp là chính tài khoản mới.
func (s *ReaderService) create(ctx context.Context, in ReaderInput, password string, mustChange bool, issuedBy int64) (*ReaderRow, error) {
	name := strings.TrimSpace(in.FullName)
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if name == "" {
		return nil, domain.BadRequest("Họ tên không được để trống")
	}
	if in.DateOfBirth.IsZero() {
		return nil, domain.BadRequest("Thiếu ngày sinh")
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return nil, err
	}

	today := s.today()
	var readerID int64
	err = s.inTx(ctx, func(tx *gorm.DB) error {
		st, err := loadSettings(tx)
		if err != nil {
			return err
		}
		if age := in.DateOfBirth.AgeOn(today); age < st.ReaderMinAge || age > st.ReaderMaxAge {
			return domain.Rule("READER_AGE_INVALID", fmt.Sprintf(
				"Độc giả phải từ %d đến %d tuổi (QĐ1), người này %d tuổi", st.ReaderMinAge, st.ReaderMaxAge, age))
		}
		var userID int64
		if err := tx.Raw(`INSERT INTO users (email, password_hash, full_name, must_change_password)
			VALUES (?, ?, ?, ?) RETURNING id`, email, hash, name, mustChange).Scan(&userID).Error; err != nil {
			return err
		}
		if issuedBy == 0 {
			issuedBy = userID
		}
		if err := tx.Exec(`INSERT INTO user_roles (user_id, role_id)
			SELECT ?, id FROM roles WHERE code = ?`, userID, domain.RoleReader).Error; err != nil {
			return err
		}
		if err := tx.Raw(`INSERT INTO readers (user_id, date_of_birth, gender, phone, address)
			VALUES (?, ?, ?, ?, ?) RETURNING id`, userID, in.DateOfBirth, trimPtr(in.Gender), trimPtr(in.Phone),
			trimPtr(in.Address)).Scan(&readerID).Error; err != nil {
			return err
		}
		return tx.Exec(`
			WITH n AS (SELECT nextval('library_cards_id_seq') AS id)
			INSERT INTO library_cards (id, card_no, reader_id, issued_by, issued_at, expires_at)
			SELECT id, 'TV' || lpad(id::text, 6, '0'), ?, ?, ?, ? FROM n`,
			readerID, issuedBy, today, today.AddMonths(st.CardValidMonths)).Error
	})
	if isUniqueViolation(err) {
		return nil, domain.Conflict("EMAIL_TAKEN", "Email "+email+" đã có tài khoản")
	}
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, readerID)
}

// RenewCard gia hạn thẻ (YC03): hạn mới = hôm nay + card_valid_months (QĐ1).
func (s *ReaderService) RenewCard(ctx context.Context, readerID int64) (*ReaderRow, error) {
	today := s.today()
	err := s.inTx(ctx, func(tx *gorm.DB) error {
		st, err := loadSettings(tx)
		if err != nil {
			return err
		}
		var card struct {
			ID     int64
			Status string
		}
		found, err := scanOne(tx, &card, `SELECT id, status FROM library_cards WHERE reader_id = ?
			ORDER BY (status = 'active') DESC, id DESC LIMIT 1 FOR UPDATE`, readerID)
		if err != nil {
			return err
		}
		if !found {
			return domain.NotFound("CARD_NOT_FOUND", "Độc giả chưa có thẻ")
		}
		if card.Status != "active" {
			return domain.Rule("CARD_LOCKED", "Thẻ đang bị khóa, mở khóa trước khi gia hạn")
		}
		return tx.Exec("UPDATE library_cards SET expires_at = ? WHERE id = ?",
			today.AddMonths(st.CardValidMonths), card.ID).Error
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, readerID)
}

// SetCardStatus khóa (locked) hoặc mở (active) thẻ (YC03).
func (s *ReaderService) SetCardStatus(ctx context.Context, cardID int64, status string) (*ReaderRow, error) {
	if status != "active" && status != "locked" {
		return nil, domain.BadRequest("Trạng thái thẻ chỉ nhận active hoặc locked")
	}
	var readerID int64
	found, err := scanOne(s.db(ctx), &readerID, `UPDATE library_cards SET status = ?
		WHERE id = ? AND status IN ('active', 'locked') RETURNING reader_id`, status, cardID)
	if isUniqueViolation(err) {
		return nil, domain.Conflict("CARD_ACTIVE_EXISTS", "Độc giả đã có một thẻ khác đang hiệu lực")
	}
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, domain.NotFound("CARD_NOT_FOUND", "Không tìm thấy thẻ")
	}
	return s.Get(ctx, readerID)
}

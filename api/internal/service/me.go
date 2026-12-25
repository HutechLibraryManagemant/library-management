package service

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/HutechLibraryManagemant/library-management/api/internal/domain"
)

// MeService: độc giả tự xem thẻ, sách mượn, tiền phạt, gia hạn và đặt giữ (YC09, YC12, YC14).
// Mọi truy vấn đều lọc theo user id lấy từ token: chỉ thấy dữ liệu của chính mình.
type MeService struct{ Base }

func (s *MeService) reader(db *gorm.DB, userID int64) (*ReaderRow, error) {
	r, err := findReader(db, s.today(), "r.user_id = ?", userID)
	if err != nil {
		return nil, domain.NotFound("NOT_A_READER", "Tài khoản này chưa có hồ sơ độc giả")
	}
	return r, nil
}

func (s *MeService) Card(ctx context.Context, userID int64) (*ReaderRow, error) {
	return s.reader(s.db(ctx), userID)
}

type MyLoanItem struct {
	ItemID          int64       `json:"item_id"`
	BookID          int64       `json:"book_id"`
	CategoryID      int64       `json:"category_id"`
	Title           string      `json:"title"`
	Barcode         string      `json:"barcode"`
	BorrowedAt      time.Time   `json:"borrowed_at"`
	DueDate         domain.Date `json:"due_date"`
	ReturnedAt      *time.Time  `json:"returned_at"`
	RenewCount      int         `json:"renew_count"`
	ReturnCondition *string     `json:"return_condition"`
	Overdue         bool        `json:"overdue"`
	CanRenew        bool        `json:"can_renew"`
	OthersWaiting   int         `json:"others_waiting"`
}

// Loans trả sách đang mượn (status=active) hoặc lịch sử đã trả (status=history).
func (s *MeService) Loans(ctx context.Context, userID int64, status string) ([]MyLoanItem, error) {
	db := s.db(ctx)
	r, err := s.reader(db, userID)
	if err != nil {
		return nil, err
	}
	st, err := loadSettings(db)
	if err != nil {
		return nil, err
	}
	cond := "li.returned_at IS NULL ORDER BY li.due_date, li.id"
	if status == "history" {
		cond = "li.returned_at IS NOT NULL ORDER BY li.returned_at DESC, li.id DESC"
	}
	items := []MyLoanItem{}
	if err := db.Raw(`
		SELECT li.id AS item_id, b.id AS book_id, b.category_id, b.title, bc.barcode, l.borrowed_at, li.due_date, li.returned_at,
		       li.renew_count, li.return_condition,
		       (SELECT count(*) FROM reservations rs WHERE rs.book_id = b.id AND rs.status = 'waiting'
		        AND rs.reader_id <> l.reader_id) AS others_waiting
		FROM loan_items li JOIN loans l ON l.id = li.loan_id
		JOIN book_copies bc ON bc.id = li.copy_id JOIN books b ON b.id = bc.book_id
		WHERE l.reader_id = ? AND `+cond, r.ID).Scan(&items).Error; err != nil {
		return nil, err
	}
	today := s.today()
	for i := range items {
		it := &items[i]
		if it.ReturnedAt == nil {
			it.Overdue = it.DueDate.Before(today)
			it.CanRenew = renewProblem(it, today, st) == nil
		}
	}
	return items, nil
}

// renewProblem trả lý do không được gia hạn (QĐ3), nil nếu được.
func renewProblem(it *MyLoanItem, today domain.Date, st Settings) error {
	switch {
	case it.ReturnedAt != nil:
		return domain.Rule("RENEW_NOT_ALLOWED", "Cuốn sách đã trả")
	case it.DueDate.Before(today):
		return domain.Rule("RENEW_NOT_ALLOWED", "Sách đã quá hạn, không gia hạn được")
	case it.RenewCount >= st.MaxRenewals:
		return domain.Rule("RENEW_NOT_ALLOWED", fmt.Sprintf("Đã gia hạn tối đa %d lần (QĐ3)", st.MaxRenewals))
	case it.OthersWaiting > 0:
		return domain.Rule("RENEW_NOT_ALLOWED", "Đang có người đặt giữ sách này, không gia hạn được")
	}
	return nil
}

// Renew gia hạn một cuốn đang mượn thêm renew_days ngày (YC12).
func (s *MeService) Renew(ctx context.Context, userID, itemID int64) (*MyLoanItem, error) {
	today := s.today()
	var out MyLoanItem
	err := s.inTx(ctx, func(tx *gorm.DB) error {
		st, err := loadSettings(tx)
		if err != nil {
			return err
		}
		found, err := scanOne(tx, &out, `
			SELECT li.id AS item_id, b.id AS book_id, b.category_id, b.title, bc.barcode, l.borrowed_at, li.due_date,
			       li.returned_at, li.renew_count,
			       (SELECT count(*) FROM reservations rs WHERE rs.book_id = b.id AND rs.status = 'waiting'
			        AND rs.reader_id <> l.reader_id) AS others_waiting
			FROM loan_items li JOIN loans l ON l.id = li.loan_id JOIN readers r ON r.id = l.reader_id
			JOIN book_copies bc ON bc.id = li.copy_id JOIN books b ON b.id = bc.book_id
			WHERE li.id = ? AND r.user_id = ? FOR UPDATE OF li`, itemID, userID)
		if err != nil {
			return err
		}
		if !found {
			return domain.NotFound("LOAN_NOT_FOUND", "Không tìm thấy lượt mượn của bạn")
		}
		if err := renewProblem(&out, today, st); err != nil {
			return err
		}
		out.DueDate = out.DueDate.AddDays(st.RenewDays)
		out.RenewCount++
		return tx.Exec("UPDATE loan_items SET due_date = ?, renew_count = ? WHERE id = ?",
			out.DueDate, out.RenewCount, itemID).Error
	})
	if err != nil {
		return nil, err
	}
	out.CanRenew = false
	return &out, nil
}

func (s *MeService) Fines(ctx context.Context, userID int64) (*DebtInfo, error) {
	db := s.db(ctx)
	r, err := s.reader(db, userID)
	if err != nil {
		return nil, err
	}
	return debtInfo(db, r)
}

// ---------- Đặt giữ (YC14) ----------

type ReservationRow struct {
	ID         int64        `json:"id"`
	BookID     int64        `json:"book_id"`
	CategoryID int64        `json:"category_id"`
	Title      string       `json:"title"`
	Status     string       `json:"status"`
	CreatedAt  time.Time    `json:"created_at"`
	ReadyAt    *time.Time   `json:"ready_at"`
	ExpiresAt  *domain.Date `json:"expires_at"`
	Barcode    *string      `json:"barcode"`
	Position   int          `json:"position"`
	ReaderName string       `json:"reader_name"`
	CardNo     string       `json:"card_no"`
}

const reservationSelect = `
SELECT rs.id, rs.book_id, b.category_id, b.title, rs.status, rs.created_at, rs.ready_at, rs.expires_at, bc.barcode,
       CASE WHEN rs.status = 'waiting' THEN
         (SELECT count(*) FROM reservations w WHERE w.book_id = rs.book_id AND w.status = 'waiting'
          AND (w.created_at, w.id) <= (rs.created_at, rs.id))
       ELSE 0 END AS position,
       u.full_name AS reader_name,
       COALESCE((SELECT card_no FROM library_cards WHERE reader_id = rs.reader_id
                 ORDER BY (status = 'active') DESC, id DESC LIMIT 1), '') AS card_no
FROM reservations rs
JOIN books b ON b.id = rs.book_id
JOIN readers r ON r.id = rs.reader_id
JOIN users u ON u.id = r.user_id
LEFT JOIN book_copies bc ON bc.id = rs.copy_id`

// Reservations trả các lượt đặt giữ của độc giả, mới nhất trước.
func (s *MeService) Reservations(ctx context.Context, userID int64) ([]ReservationRow, error) {
	rows := []ReservationRow{}
	err := s.inTx(ctx, func(tx *gorm.DB) error {
		st, err := loadSettings(tx)
		if err != nil {
			return err
		}
		if err := expireHolds(tx, s.today(), st.HoldDays, s.Now()); err != nil {
			return err
		}
		r, err := s.reader(tx, userID)
		if err != nil {
			return err
		}
		return tx.Raw(reservationSelect+" WHERE rs.reader_id = ? ORDER BY rs.created_at DESC, rs.id DESC", r.ID).
			Scan(&rows).Error
	})
	return rows, err
}

// Reserve đặt giữ một đầu sách đang không còn cuốn nào sẵn sàng (YC14).
func (s *MeService) Reserve(ctx context.Context, userID, bookID int64) (*ReservationRow, error) {
	today := s.today()
	var resID int64
	err := s.inTx(ctx, func(tx *gorm.DB) error {
		st, err := loadSettings(tx)
		if err != nil {
			return err
		}
		if err := expireHolds(tx, today, st.HoldDays, s.Now()); err != nil {
			return err
		}
		r, err := s.reader(tx, userID)
		if err != nil {
			return err
		}
		// Khóa dòng độc giả để đếm số lượt đặt giữ cho đúng khi bấm liên tục.
		if err := tx.Exec("SELECT id FROM readers WHERE id = ? FOR UPDATE", r.ID).Error; err != nil {
			return err
		}
		switch {
		case r.CardStatus == nil || *r.CardStatus != "active":
			return domain.Rule("CARD_LOCKED", "Thẻ của bạn đang bị khóa")
		case r.CardExpiresAt != nil && r.CardExpiresAt.Before(today):
			return domain.Rule("CARD_EXPIRED", "Thẻ của bạn đã hết hạn ngày "+r.CardExpiresAt.VN())
		}

		var book struct {
			BookExists bool
			Available  int
			Borrowing  int
			Open       int
		}
		if _, err := scanOne(tx, &book, `
			SELECT EXISTS (SELECT 1 FROM books WHERE id = ?) AS book_exists,
			       (SELECT count(*) FROM book_copies WHERE book_id = ? AND status = 'available') AS available,
			       (SELECT count(*) FROM loan_items li JOIN loans l ON l.id = li.loan_id
			        JOIN book_copies bc ON bc.id = li.copy_id
			        WHERE l.reader_id = ? AND bc.book_id = ? AND li.returned_at IS NULL) AS borrowing,
			       (SELECT count(*) FROM reservations WHERE reader_id = ? AND status IN ('waiting', 'ready')) AS open`,
			bookID, bookID, r.ID, bookID, r.ID); err != nil {
			return err
		}
		switch {
		case !book.BookExists:
			return domain.NotFound("BOOK_NOT_FOUND", "Không tìm thấy đầu sách")
		case book.Available > 0:
			return domain.Rule("RESERVE_NOT_NEEDED", "Sách đang có sẵn, mời bạn đến thư viện mượn trực tiếp")
		case book.Borrowing > 0:
			return domain.Rule("ALREADY_BORROWED", "Bạn đang mượn một cuốn của đầu sách này")
		case book.Open >= st.MaxReservations:
			return domain.Rule("RESERVATION_LIMIT", fmt.Sprintf("Mỗi độc giả đặt giữ tối đa %d đầu sách cùng lúc", st.MaxReservations))
		}
		return tx.Raw(`INSERT INTO reservations (reader_id, book_id, created_at) VALUES (?, ?, ?) RETURNING id`,
			r.ID, bookID, s.Now()).Scan(&resID).Error
	})
	if isUniqueViolation(err) {
		return nil, domain.Conflict("RESERVATION_EXISTS", "Bạn đã đặt giữ đầu sách này rồi")
	}
	if err != nil {
		return nil, err
	}
	var row ReservationRow
	_, err = scanOne(s.db(ctx), &row, reservationSelect+" WHERE rs.id = ?", resID)
	return &row, err
}

// CancelReservation hủy lượt đặt giữ còn mở; cuốn đang giữ (nếu có) chuyển cho người kế tiếp.
func (s *MeService) CancelReservation(ctx context.Context, userID, resID int64) error {
	today := s.today()
	return s.inTx(ctx, func(tx *gorm.DB) error {
		st, err := loadSettings(tx)
		if err != nil {
			return err
		}
		var rs struct {
			ID     int64
			BookID int64
			CopyID *int64
			Status string
		}
		found, err := scanOne(tx, &rs, `SELECT rs.id, rs.book_id, rs.copy_id, rs.status FROM reservations rs
			JOIN readers r ON r.id = rs.reader_id WHERE rs.id = ? AND r.user_id = ? FOR UPDATE OF rs`, resID, userID)
		if err != nil {
			return err
		}
		if !found {
			return domain.NotFound("RESERVATION_NOT_FOUND", "Không tìm thấy lượt đặt giữ của bạn")
		}
		if rs.Status != "waiting" && rs.Status != "ready" {
			return domain.Rule("RESERVATION_CLOSED", "Lượt đặt giữ đã kết thúc, không hủy được")
		}
		if err := tx.Exec("UPDATE reservations SET status = 'cancelled' WHERE id = ?", rs.ID).Error; err != nil {
			return err
		}
		if rs.Status == "ready" && rs.CopyID != nil {
			_, err = assignHold(tx, *rs.CopyID, rs.BookID, today, st.HoldDays, s.Now())
		}
		return err
	})
}

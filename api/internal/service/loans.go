package service

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/HutechLibraryManagemant/library-management/api/internal/domain"
	"github.com/HutechLibraryManagemant/library-management/api/internal/vnpay"
)

// LoanService: cho mượn, nhận trả, sinh phiếu phạt, thu phí mượn (YC06, YC07, YC16, QĐ3, QĐ4, QĐ9).
type LoanService struct {
	Base
	VNPay *vnpay.Client // nil khi chưa cấu hình VNPay; khi đó chỉ cho mượn được nếu phí mượn = 0
}

// ---------- Kiểm tra trước khi cho mượn ----------

type Eligibility struct {
	Reader    *ReaderRow  `json:"reader"`
	MaxLoans  int         `json:"max_loans"`
	BorrowFee int         `json:"borrow_fee"`
	DueDate   domain.Date `json:"due_date"` // hạn trả nếu lập phiếu hôm nay
	Problems  []string    `json:"problems"`
}

// CheckCard trả hồ sơ độc giả theo số thẻ và các lý do không được mượn (để báo sớm trên màn hình).
func (s *LoanService) CheckCard(ctx context.Context, cardNo string) (*Eligibility, error) {
	db := s.db(ctx)
	today := s.today()
	st, err := loadSettings(db)
	if err != nil {
		return nil, err
	}
	reader, err := findReader(db, today, "c.card_no = ?", strings.TrimSpace(cardNo))
	if err != nil {
		return nil, domain.NotFound("CARD_NOT_FOUND", "Không tìm thấy thẻ "+cardNo)
	}
	problems := []string{}
	switch {
	case reader.CardStatus == nil || *reader.CardStatus != "active":
		problems = append(problems, "Thẻ đang bị khóa")
	case reader.CardExpiresAt != nil && reader.CardExpiresAt.Before(today):
		problems = append(problems, "Thẻ hết hạn ngày "+reader.CardExpiresAt.VN())
	}
	if reader.OverdueLoans > 0 {
		problems = append(problems, fmt.Sprintf("Đang có %d cuốn quá hạn chưa trả", reader.OverdueLoans))
	}
	if reader.ActiveLoans >= st.MaxLoans {
		problems = append(problems, fmt.Sprintf("Đã mượn đủ %d cuốn", st.MaxLoans))
	}
	if st.BorrowFee > 0 && s.VNPay == nil {
		problems = append(problems, errPaymentNotConfigured.Message)
	}
	return &Eligibility{
		Reader: reader, MaxLoans: st.MaxLoans, BorrowFee: st.BorrowFee, DueDate: today.AddDays(st.LoanDays), Problems: problems,
	}, nil
}

type CopyInfo struct {
	ID         int64   `json:"id"`
	Barcode    string  `json:"barcode"`
	Status     string  `json:"status"`
	BookID     int64   `json:"book_id"`
	CategoryID int64   `json:"category_id"`
	Title      string  `json:"title"`
	Price      int     `json:"price"`
	HeldForID  *int64  `json:"held_for_reader_id"`
	HeldFor    *string `json:"held_for"`
}

const copySelect = `
SELECT bc.id, bc.barcode, bc.status, bc.book_id, b.category_id, b.title, b.price,
       rs.reader_id AS held_for_id, u.full_name AS held_for
FROM book_copies bc
JOIN books b ON b.id = bc.book_id
LEFT JOIN reservations rs ON rs.copy_id = bc.id AND rs.status = 'ready'
LEFT JOIN readers r ON r.id = rs.reader_id
LEFT JOIN users u ON u.id = r.user_id`

func (s *LoanService) LookupCopy(ctx context.Context, barcode string) (*CopyInfo, error) {
	var c CopyInfo
	found, err := scanOne(s.db(ctx), &c, copySelect+" WHERE bc.barcode = ?", strings.TrimSpace(barcode))
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, domain.NotFound("COPY_NOT_FOUND", "Không có cuốn sách mã vạch "+barcode)
	}
	return &c, nil
}

// ---------- Cho mượn ----------

type BorrowInput struct {
	CardNo   string   `json:"card_no" binding:"required"`
	Barcodes []string `json:"barcodes" binding:"required,min=1"`
	ClientIP string   `json:"-"` // IP máy quầy, gửi VNPay khi thu phí mượn
}

type LoanResultItem struct {
	ItemID  int64       `json:"item_id"`
	Barcode string      `json:"barcode"`
	Title   string      `json:"title"`
	DueDate domain.Date `json:"due_date"`
}

type LoanResult struct {
	LoanID     int64            `json:"loan_id"`
	ReaderName string           `json:"reader_name"`
	CardNo     string           `json:"card_no"`
	BorrowedAt time.Time        `json:"borrowed_at"`
	Items      []LoanResultItem `json:"items"`
	// Có khi phải thu phí mượn (QĐ9): phiếu mượn chưa lập (loan_id = 0), các cuốn
	// được giữ chờ độc giả trả qua VNPay; hạn trả trong items là dự kiến.
	Payment *BorrowPayment `json:"payment,omitempty"`
}

// Borrow lập phiếu mượn trong một transaction, kiểm lại toàn bộ QĐ3:
// thẻ còn hạn và không khóa, không có sách quá hạn, không vượt số cuốn tối đa,
// cuốn sách sẵn sàng (hoặc đang được giữ đúng cho độc giả này - YC14).
// Có phí mượn (QĐ9) thì chỉ giữ sách và tạo phiếu thanh toán VNPay; phiếu mượn
// được lập khi VNPay báo đã trả (ConfirmVNPay).
func (s *LoanService) Borrow(ctx context.Context, in BorrowInput, librarianID int64) (*LoanResult, error) {
	barcodes := uniqueStrings(in.Barcodes)
	if len(barcodes) == 0 {
		return nil, domain.BadRequest("Chưa có mã vạch nào")
	}
	today := s.today()
	now := s.Now()
	result := &LoanResult{BorrowedAt: now}

	err := s.inTx(ctx, func(tx *gorm.DB) error {
		st, err := loadSettings(tx)
		if err != nil {
			return err
		}
		if err := expireHolds(tx, today, st.HoldDays, now); err != nil {
			return err
		}
		if err := expireBorrowPayments(tx, today, st.HoldDays, now); err != nil {
			return err
		}
		if st.BorrowFee > 0 && s.VNPay == nil {
			return errPaymentNotConfigured
		}

		// Khóa dòng thẻ: hai quầy cùng cho một độc giả mượn sẽ chạy lần lượt.
		var card struct {
			ID         int64
			ReaderID   int64
			CardNo     string
			Status     string
			ExpiresAt  domain.Date
			ReaderName string
		}
		found, err := scanOne(tx, &card, `
			SELECT lc.id, lc.reader_id, lc.card_no, lc.status, lc.expires_at, u.full_name AS reader_name
			FROM library_cards lc JOIN readers r ON r.id = lc.reader_id JOIN users u ON u.id = r.user_id
			WHERE lc.card_no = ? FOR UPDATE OF lc`, strings.TrimSpace(in.CardNo))
		if err != nil {
			return err
		}
		switch {
		case !found:
			return domain.NotFound("CARD_NOT_FOUND", "Không tìm thấy thẻ "+in.CardNo)
		case card.Status != "active":
			return domain.Rule("CARD_LOCKED", "Thẻ "+card.CardNo+" đang bị khóa")
		case card.ExpiresAt.Before(today):
			return domain.Rule("CARD_EXPIRED", "Thẻ "+card.CardNo+" đã hết hạn ngày "+card.ExpiresAt.VN())
		}

		var counts struct{ Active, Overdue int }
		if _, err := scanOne(tx, &counts, `
			SELECT count(*) AS active, count(*) FILTER (WHERE li.due_date < ?) AS overdue
			FROM loan_items li JOIN loans l ON l.id = li.loan_id
			WHERE l.reader_id = ? AND li.returned_at IS NULL`, today, card.ReaderID); err != nil {
			return err
		}
		pending, err := pendingPaymentCopies(tx, card.ReaderID)
		if err != nil {
			return err
		}
		counts.Active += pending
		if counts.Overdue > 0 {
			return domain.Rule("HAS_OVERDUE", fmt.Sprintf("Độc giả đang có %d cuốn quá hạn chưa trả", counts.Overdue))
		}
		if counts.Active+len(barcodes) > st.MaxLoans {
			return domain.Rule("LOAN_LIMIT_EXCEEDED", fmt.Sprintf(
				"Đang mượn %d cuốn, mượn thêm %d sẽ vượt tối đa %d cuốn (QĐ3)", counts.Active, len(barcodes), st.MaxLoans))
		}

		// Khóa các cuốn sách để không quầy nào khác cho mượn cùng lúc.
		var copies []CopyInfo
		if err := tx.Raw(copySelect+" WHERE bc.barcode IN ? FOR UPDATE OF bc", barcodes).Scan(&copies).Error; err != nil {
			return err
		}
		byBarcode := map[string]CopyInfo{}
		for _, c := range copies {
			byBarcode[c.Barcode] = c
		}
		for _, bc := range barcodes {
			c, ok := byBarcode[bc]
			switch {
			case !ok:
				return domain.NotFound("COPY_NOT_FOUND", "Không có cuốn sách mã vạch "+bc)
			case c.Status == "reserved" && (c.HeldForID == nil || *c.HeldForID != card.ReaderID):
				return domain.Rule("COPY_RESERVED", fmt.Sprintf("Cuốn %s đang được giữ cho %s", bc, deref(c.HeldFor)))
			case c.Status != "available" && c.Status != "reserved":
				return domain.Rule("COPY_NOT_AVAILABLE", fmt.Sprintf("Cuốn %s đang ở trạng thái %s", bc, copyStatusVN(c.Status)))
			}
		}

		ordered := make([]CopyInfo, 0, len(barcodes))
		for _, bc := range barcodes {
			ordered = append(ordered, byBarcode[bc])
		}
		result.ReaderName, result.CardNo = card.ReaderName, card.CardNo
		due := today.AddDays(st.LoanDays)
		if st.BorrowFee > 0 {
			return s.holdForPayment(tx, result, card.ReaderID, librarianID, ordered, st.BorrowFee, due, in.ClientIP)
		}
		return createLoan(tx, result, card.ReaderID, librarianID, ordered, due, now)
	})
	if isUniqueViolation(err) {
		return nil, domain.Rule("COPY_NOT_AVAILABLE", "Có cuốn sách vừa được cho mượn ở quầy khác, thử lại")
	}
	if err != nil {
		return nil, err
	}
	return result, nil
}

// createLoan ghi phiếu mượn và các dòng mượn, chuyển cuốn sang "borrowed",
// lượt đặt giữ của cuốn "reserved" thành "fulfilled". Điền LoanID, Items vào res.
func createLoan(tx *gorm.DB, res *LoanResult, readerID, librarianID int64, copies []CopyInfo, due domain.Date, now time.Time) error {
	if err := tx.Raw(`INSERT INTO loans (reader_id, librarian_id, borrowed_at) VALUES (?, ?, ?) RETURNING id`,
		readerID, librarianID, now).Scan(&res.LoanID).Error; err != nil {
		return err
	}
	for _, c := range copies {
		var itemID int64
		if err := tx.Raw(`INSERT INTO loan_items (loan_id, copy_id, due_date) VALUES (?, ?, ?) RETURNING id`,
			res.LoanID, c.ID, due).Scan(&itemID).Error; err != nil {
			return err
		}
		if err := tx.Exec("UPDATE book_copies SET status = 'borrowed' WHERE id = ?", c.ID).Error; err != nil {
			return err
		}
		if c.Status == "reserved" {
			if err := tx.Exec(`UPDATE reservations SET status = 'fulfilled'
				WHERE copy_id = ? AND status = 'ready'`, c.ID).Error; err != nil {
				return err
			}
		}
		res.Items = append(res.Items, LoanResultItem{ItemID: itemID, Barcode: c.Barcode, Title: c.Title, DueDate: due})
	}
	return nil
}

// ---------- Nhận trả ----------

type OpenLoanItem struct {
	ItemID     int64       `json:"item_id"`
	Barcode    string      `json:"barcode"`
	Title      string      `json:"title"`
	Price      int         `json:"price"`
	ReaderID   int64       `json:"reader_id"`
	ReaderName string      `json:"reader_name"`
	CardNo     string      `json:"card_no"`
	BorrowedAt time.Time   `json:"borrowed_at"`
	DueDate    domain.Date `json:"due_date"`
	DaysLate   int         `json:"days_late"`
	LateFine   int         `json:"late_fine"`
}

const openItemSelect = `
SELECT li.id AS item_id, bc.barcode, b.title, b.price, l.reader_id, u.full_name AS reader_name,
       COALESCE(lc.card_no, '') AS card_no, l.borrowed_at, li.due_date, li.copy_id, bc.book_id
FROM loan_items li
JOIN loans l ON l.id = li.loan_id
JOIN book_copies bc ON bc.id = li.copy_id
JOIN books b ON b.id = bc.book_id
JOIN readers r ON r.id = l.reader_id
JOIN users u ON u.id = r.user_id
LEFT JOIN LATERAL (SELECT card_no FROM library_cards WHERE reader_id = r.id
                   ORDER BY (status = 'active') DESC, id DESC LIMIT 1) lc ON TRUE
WHERE bc.barcode = ? AND li.returned_at IS NULL`

// lateFine tính tiền phạt trễ hạn (QĐ4): số ngày trễ × fine_per_day.
func lateFine(due, returned domain.Date, finePerDay int) (days, amount int) {
	days = max(0, domain.DaysBetween(due, returned))
	return days, days * finePerDay
}

// ReturnLookup hiện lượt mượn đang mở của một cuốn và tiền phạt trễ dự tính.
func (s *LoanService) ReturnLookup(ctx context.Context, barcode string) (*OpenLoanItem, error) {
	db := s.db(ctx)
	st, err := loadSettings(db)
	if err != nil {
		return nil, err
	}
	var it OpenLoanItem
	found, err := scanOne(db, &it, openItemSelect, strings.TrimSpace(barcode))
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, domain.NotFound("NO_OPEN_LOAN", "Cuốn "+barcode+" không có lượt mượn nào đang mở")
	}
	it.DaysLate, it.LateFine = lateFine(it.DueDate, s.today(), st.FinePerDay)
	return &it, nil
}

type ReturnItemInput struct {
	Barcode   string `json:"barcode" binding:"required"`
	Condition string `json:"condition" binding:"required,oneof=normal damaged lost"`
	DamageFee int    `json:"damage_fee" binding:"min=0"`
}

type ReturnInput struct {
	Items []ReturnItemInput `json:"items" binding:"required,min=1,dive"`
}

type ReturnedItem struct {
	Barcode    string  `json:"barcode"`
	Title      string  `json:"title"`
	ReaderName string  `json:"reader_name"`
	DaysLate   int     `json:"days_late"`
	Fines      int     `json:"fines"`
	Condition  string  `json:"condition"`
	HeldFor    *string `json:"held_for"`
}

type ReturnResult struct {
	Items      []ReturnedItem `json:"items"`
	TotalFines int            `json:"total_fines"`
}

// Return nhận trả sách (YC07): ghi ngày trả, sinh phiếu phạt trễ/hư/mất (QĐ4),
// đổi trạng thái cuốn và giao cuốn cho người đang chờ đặt giữ (YC14).
func (s *LoanService) Return(ctx context.Context, in ReturnInput, librarianID int64) (*ReturnResult, error) {
	today := s.today()
	now := s.Now()
	res := &ReturnResult{Items: []ReturnedItem{}}
	seen := map[string]bool{}

	err := s.inTx(ctx, func(tx *gorm.DB) error {
		st, err := loadSettings(tx)
		if err != nil {
			return err
		}
		if err := expireHolds(tx, today, st.HoldDays, now); err != nil {
			return err
		}
		for _, in := range in.Items {
			bc := strings.TrimSpace(in.Barcode)
			if seen[bc] {
				return domain.BadRequest("Mã vạch " + bc + " bị trùng")
			}
			seen[bc] = true

			var it struct {
				OpenLoanItem
				CopyID int64
				BookID int64
			}
			found, err := scanOne(tx, &it, openItemSelect+" FOR UPDATE OF li", bc)
			if err != nil {
				return err
			}
			if !found {
				return domain.NotFound("NO_OPEN_LOAN", "Cuốn "+bc+" không có lượt mượn nào đang mở")
			}

			out := ReturnedItem{Barcode: bc, Title: it.Title, ReaderName: it.ReaderName, Condition: in.Condition}
			addFine := func(reason string, amount int) error {
				if amount <= 0 {
					return nil
				}
				out.Fines += amount
				return tx.Exec(`INSERT INTO fines (loan_item_id, reason, amount, created_by, created_at)
					VALUES (?, ?, ?, ?, ?)`, it.ItemID, reason, amount, librarianID, now).Error
			}

			var lateAmount int
			out.DaysLate, lateAmount = lateFine(it.DueDate, today, st.FinePerDay)
			if err := addFine("late", lateAmount); err != nil {
				return err
			}

			switch in.Condition {
			case "damaged":
				if in.DamageFee <= 0 {
					return domain.BadRequest("Nhập tiền phạt hư sách cho cuốn " + bc)
				}
				if err := addFine("damaged", in.DamageFee); err != nil {
					return err
				}
				err = tx.Exec("UPDATE book_copies SET status = 'damaged' WHERE id = ?", it.CopyID).Error
			case "lost":
				if err := addFine("lost", it.Price); err != nil {
					return err
				}
				err = tx.Exec("UPDATE book_copies SET status = 'lost' WHERE id = ?", it.CopyID).Error
			default:
				out.HeldFor, err = assignHold(tx, it.CopyID, it.BookID, today, st.HoldDays, now)
			}
			if err != nil {
				return err
			}

			if err := tx.Exec(`UPDATE loan_items SET returned_at = ?, received_by = ?, return_condition = ?
				WHERE id = ?`, now, librarianID, in.Condition, it.ItemID).Error; err != nil {
				return err
			}
			res.TotalFines += out.Fines
			res.Items = append(res.Items, out)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}

// ---------- Tiện ích ----------

func uniqueStrings(in []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return out
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func copyStatusVN(status string) string {
	switch status {
	case "available":
		return "sẵn sàng"
	case "borrowed":
		return "đang được mượn"
	case "reserved":
		return "đang giữ cho người đặt"
	case "damaged":
		return "hư"
	case "lost":
		return "mất"
	}
	return status
}

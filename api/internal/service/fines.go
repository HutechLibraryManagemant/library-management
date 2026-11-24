package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/HutechLibraryManagemant/library-management/api/internal/domain"
)

// FineService: phiếu phạt, phiếu thu tiền phạt (YC08, QĐ5).
type FineService struct{ Base }

type FineRow struct {
	ID        int64     `json:"id"`
	Reason    string    `json:"reason"`
	Amount    int       `json:"amount"`
	CreatedAt time.Time `json:"created_at"`
	Title     string    `json:"title"`
	Barcode   string    `json:"barcode"`
}

type PaymentRow struct {
	ID          int64     `json:"id"`
	Amount      int       `json:"amount"`
	CreatedAt   time.Time `json:"created_at"`
	CollectedBy string    `json:"collected_by"`
	ReaderName  string    `json:"reader_name"`
	CardNo      string    `json:"card_no"`
}

type DebtInfo struct {
	Reader     *ReaderRow   `json:"reader"`
	Fines      []FineRow    `json:"fines"`
	Payments   []PaymentRow `json:"payments"`
	TotalFines int          `json:"total_fines"`
	TotalPaid  int          `json:"total_paid"`
	Debt       int          `json:"debt"`
}

const paymentSelect = `
SELECT pm.id, pm.amount, pm.created_at, cu.full_name AS collected_by, ru.full_name AS reader_name,
       COALESCE((SELECT card_no FROM library_cards WHERE reader_id = pm.reader_id
                 ORDER BY (status = 'active') DESC, id DESC LIMIT 1), '') AS card_no
FROM payments pm
JOIN users cu ON cu.id = pm.collected_by
JOIN readers r ON r.id = pm.reader_id
JOIN users ru ON ru.id = r.user_id`

// debtInfo gom phiếu phạt, phiếu thu và số nợ hiện tại của một độc giả.
func debtInfo(db *gorm.DB, reader *ReaderRow) (*DebtInfo, error) {
	info := &DebtInfo{Reader: reader, Fines: []FineRow{}, Payments: []PaymentRow{}}
	if err := db.Raw(`
		SELECT f.id, f.reason, f.amount, f.created_at, b.title, bc.barcode
		FROM fines f JOIN loan_items li ON li.id = f.loan_item_id JOIN loans l ON l.id = li.loan_id
		JOIN book_copies bc ON bc.id = li.copy_id JOIN books b ON b.id = bc.book_id
		WHERE l.reader_id = ? ORDER BY f.created_at DESC, f.id DESC`, reader.ID).Scan(&info.Fines).Error; err != nil {
		return nil, err
	}
	if err := db.Raw(paymentSelect+" WHERE pm.reader_id = ? ORDER BY pm.created_at DESC, pm.id DESC",
		reader.ID).Scan(&info.Payments).Error; err != nil {
		return nil, err
	}
	for _, f := range info.Fines {
		info.TotalFines += f.Amount
	}
	for _, p := range info.Payments {
		info.TotalPaid += p.Amount
	}
	info.Debt = info.TotalFines - info.TotalPaid
	return info, nil
}

// DebtByCard tra nợ của độc giả theo số thẻ (màn hình Thu tiền phạt).
func (s *FineService) DebtByCard(ctx context.Context, cardNo string) (*DebtInfo, error) {
	db := s.db(ctx)
	reader, err := findReader(db, s.today(), "c.card_no = ?", strings.TrimSpace(cardNo))
	if err != nil {
		return nil, domain.NotFound("CARD_NOT_FOUND", "Không tìm thấy thẻ "+cardNo)
	}
	return debtInfo(db, reader)
}

type PaymentInput struct {
	ReaderID int64 `json:"reader_id" binding:"required"`
	Amount   int   `json:"amount" binding:"required,min=1"`
}

// Collect lập phiếu thu; số tiền thu không vượt quá số nợ hiện tại (QĐ5).
func (s *FineService) Collect(ctx context.Context, in PaymentInput, collectorID int64) (*DebtInfo, error) {
	today := s.today()
	var info *DebtInfo
	err := s.inTx(ctx, func(tx *gorm.DB) error {
		// Khóa dòng độc giả: hai phiếu thu cùng lúc không thể cùng vượt số nợ.
		var locked int64
		found, err := scanOne(tx, &locked, "SELECT id FROM readers WHERE id = ? FOR UPDATE", in.ReaderID)
		if err != nil {
			return err
		}
		if !found {
			return domain.NotFound("READER_NOT_FOUND", "Không tìm thấy độc giả")
		}
		reader, err := findReader(tx, today, "r.id = ?", in.ReaderID)
		if err != nil {
			return err
		}
		if in.Amount > reader.Debt {
			return domain.Rule("PAYMENT_EXCEEDS_DEBT", fmt.Sprintf(
				"Số tiền thu %d đ vượt quá số nợ hiện tại %d đ (QĐ5)", in.Amount, reader.Debt))
		}
		if err := tx.Exec(`INSERT INTO payments (reader_id, amount, collected_by, created_at) VALUES (?, ?, ?, ?)`,
			in.ReaderID, in.Amount, collectorID, s.Now()).Error; err != nil {
			return err
		}
		reader, err = findReader(tx, today, "r.id = ?", in.ReaderID)
		if err != nil {
			return err
		}
		info, err = debtInfo(tx, reader)
		return err
	})
	return info, err
}

func (s *FineService) ListPayments(ctx context.Context, p Page) (PageResult[PaymentRow], error) {
	db := s.db(ctx)
	var total int64
	if err := db.Raw("SELECT count(*) FROM payments").Scan(&total).Error; err != nil {
		return PageResult[PaymentRow]{}, err
	}
	var rows []PaymentRow
	err := db.Raw(paymentSelect+" ORDER BY pm.created_at DESC, pm.id DESC LIMIT ? OFFSET ?", p.Size, p.Offset()).
		Scan(&rows).Error
	return newPageResult(rows, p, total), err
}

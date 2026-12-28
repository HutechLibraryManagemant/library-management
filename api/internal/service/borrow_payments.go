package service

import (
	"context"
	"crypto/rand"
	"math/big"
	"net/url"
	"time"

	"gorm.io/gorm"

	"github.com/HutechLibraryManagemant/library-management/api/internal/domain"
	"github.com/HutechLibraryManagemant/library-management/api/internal/vnpay"
)

// Thu phí mượn qua VNPay tại quầy (YC16, QĐ9):
//   - Quầy lập phiếu mượn khi phí mượn > 0 → phiếu thanh toán "pending", các cuốn
//     chuyển "borrowed" (giữ lại), độc giả quét QR trả trong paymentTTL.
//   - VNPay báo thành công (IPN hoặc trang return) → lập phiếu mượn, phiếu thanh toán "paid".
//   - Thất bại, thủ thư hủy, hoặc quá hạn → trả cuốn về: cuốn đang giữ cho người
//     đặt (YC14) thì giữ lại cho người đó, còn lại giao cho người chờ hoặc về kệ.

// paymentTTL là thời gian độc giả được trả; VNPay cũng khóa giao dịch sau mốc này.
const paymentTTL = 15 * time.Minute

// paymentGrace: chờ thêm sau hạn rồi mới trả cuốn về, để kết quả VNPay gửi trễ vài giây vẫn được nhận.
const paymentGrace = 5 * time.Minute

var errPaymentNotConfigured = domain.Rule("PAYMENT_NOT_CONFIGURED",
	"Chưa cấu hình cổng VNPay nên chưa thu được phí mượn. Đặt phí mượn bằng 0 ở trang Quy định để cho mượn không thu phí.")

// BorrowPayment là phiếu thanh toán phí mượn.
type BorrowPayment struct {
	ID        int64       `json:"id"`
	Status    string      `json:"status"` // pending, paid, failed, cancelled, expired
	Amount    int         `json:"amount"`
	PayURL    string      `json:"pay_url"`
	ExpiresAt time.Time   `json:"expires_at"`
	Mock      bool        `json:"mock"`           // cổng giả lập để demo, không thu tiền thật
	Loan      *LoanResult `json:"loan,omitempty"` // phiếu mượn, có khi đã trả
}

// pendingPaymentCopies đếm số cuốn đang giữ chờ thanh toán của độc giả (tính vào QĐ3).
func pendingPaymentCopies(tx *gorm.DB, readerID int64) (int, error) {
	var n int
	_, err := scanOne(tx, &n, `SELECT count(*) FROM borrow_payment_items bpi
		JOIN borrow_payments bp ON bp.id = bpi.payment_id
		WHERE bp.reader_id = ? AND bp.status = 'pending'`, readerID)
	return n, err
}

// holdForPayment giữ các cuốn và tạo phiếu thanh toán VNPay thay cho phiếu mượn.
func (s *LoanService) holdForPayment(tx *gorm.DB, res *LoanResult, readerID, librarianID int64,
	copies []CopyInfo, fee int, due domain.Date, clientIP string) error {
	ref, err := newTxnRef()
	if err != nil {
		return err
	}
	if clientIP == "" {
		clientIP = "127.0.0.1"
	}
	now := s.Now()
	p := &BorrowPayment{Status: "pending", Amount: fee * len(copies), ExpiresAt: now.Add(paymentTTL), Mock: s.VNPay.Mock}
	p.PayURL = s.VNPay.PaymentURL(vnpay.Order{
		TxnRef: ref, Amount: p.Amount, Info: "Thanh toan phi muon sach " + ref,
		IPAddr: clientIP, CreatedAt: now, ExpiresAt: p.ExpiresAt,
	})
	if err := tx.Raw(`INSERT INTO borrow_payments (txn_ref, reader_id, librarian_id, amount, pay_url, created_at, expires_at)
		VALUES (?, ?, ?, ?, ?, ?, ?) RETURNING id`,
		ref, readerID, librarianID, p.Amount, p.PayURL, now, p.ExpiresAt).Scan(&p.ID).Error; err != nil {
		return err
	}
	for _, c := range copies {
		var reservationID *int64
		if c.Status == "reserved" { // Borrow đã kiểm cuốn này giữ đúng cho độc giả
			var id int64
			found, err := scanOne(tx, &id, `UPDATE reservations SET status = 'fulfilled'
				WHERE copy_id = ? AND status = 'ready' RETURNING id`, c.ID)
			if err != nil {
				return err
			}
			if found {
				reservationID = &id
			}
		}
		if err := tx.Exec(`INSERT INTO borrow_payment_items (payment_id, copy_id, reservation_id) VALUES (?, ?, ?)`,
			p.ID, c.ID, reservationID).Error; err != nil {
			return err
		}
		if err := tx.Exec("UPDATE book_copies SET status = 'borrowed' WHERE id = ?", c.ID).Error; err != nil {
			return err
		}
		res.Items = append(res.Items, LoanResultItem{Barcode: c.Barcode, Title: c.Title, DueDate: due})
	}
	res.Payment = p
	return nil
}

// releasePayment trả các cuốn của phiếu thanh toán về như trước khi giữ.
func releasePayment(tx *gorm.DB, paymentID int64, today domain.Date, holdDays int, now time.Time) error {
	var items []struct {
		CopyID        int64
		BookID        int64
		ReservationID *int64
	}
	if err := tx.Raw(`SELECT bpi.copy_id, bc.book_id, bpi.reservation_id FROM borrow_payment_items bpi
		JOIN book_copies bc ON bc.id = bpi.copy_id WHERE bpi.payment_id = ? ORDER BY bpi.copy_id`, paymentID).
		Scan(&items).Error; err != nil {
		return err
	}
	for _, it := range items {
		if it.ReservationID != nil {
			// cuốn đang giữ cho chính người đặt: trả lại lượt giữ (hết hạn giữ thì expireHolds xử lý)
			if err := tx.Exec("UPDATE reservations SET status = 'ready' WHERE id = ?", *it.ReservationID).Error; err != nil {
				return err
			}
			if err := tx.Exec("UPDATE book_copies SET status = 'reserved' WHERE id = ?", it.CopyID).Error; err != nil {
				return err
			}
			continue
		}
		if _, err := assignHold(tx, it.CopyID, it.BookID, today, holdDays, now); err != nil {
			return err
		}
	}
	return nil
}

// expireBorrowPayments đóng các phiếu thanh toán quá hạn và trả cuốn về.
// Gọi ở đầu nghiệp vụ mượn, khi quầy hỏi trạng thái, và định kỳ mỗi phút (main.go).
func expireBorrowPayments(tx *gorm.DB, today domain.Date, holdDays int, now time.Time) error {
	var ids []int64
	if err := tx.Raw(`SELECT id FROM borrow_payments WHERE status = 'pending' AND expires_at < ?
		ORDER BY id FOR UPDATE SKIP LOCKED`, now.Add(-paymentGrace)).Scan(&ids).Error; err != nil {
		return err
	}
	for _, id := range ids {
		if err := releasePayment(tx, id, today, holdDays, now); err != nil {
			return err
		}
		if err := tx.Exec("UPDATE borrow_payments SET status = 'expired' WHERE id = ?", id).Error; err != nil {
			return err
		}
	}
	return nil
}

// ExpireBorrowPayments chạy expireBorrowPayments trong một transaction (cho tác vụ định kỳ).
func (s *LoanService) ExpireBorrowPayments(ctx context.Context) error {
	return s.inTx(ctx, func(tx *gorm.DB) error {
		st, err := loadSettings(tx)
		if err != nil {
			return err
		}
		return expireBorrowPayments(tx, s.today(), st.HoldDays, s.Now())
	})
}

// GetBorrowPayment trả trạng thái phiếu thanh toán; đã trả thì kèm phiếu mượn (quầy hỏi định kỳ).
func (s *LoanService) GetBorrowPayment(ctx context.Context, id int64) (*BorrowPayment, error) {
	var p BorrowPayment
	err := s.inTx(ctx, func(tx *gorm.DB) error {
		st, err := loadSettings(tx)
		if err != nil {
			return err
		}
		if err := expireBorrowPayments(tx, s.today(), st.HoldDays, s.Now()); err != nil {
			return err
		}
		var row struct {
			ID        int64
			Status    string
			Amount    int
			PayURL    string
			ExpiresAt time.Time
			LoanID    *int64
		}
		found, err := scanOne(tx, &row, `SELECT id, status, amount, pay_url, expires_at, loan_id
			FROM borrow_payments WHERE id = ?`, id)
		if err != nil {
			return err
		}
		if !found {
			return domain.NotFound("PAYMENT_NOT_FOUND", "Không tìm thấy phiếu thanh toán")
		}
		p = BorrowPayment{ID: row.ID, Status: row.Status, Amount: row.Amount, PayURL: row.PayURL, ExpiresAt: row.ExpiresAt,
			Mock: s.VNPay != nil && s.VNPay.Mock}
		if row.LoanID != nil {
			p.Loan, err = loanResult(tx, *row.LoanID)
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// CancelBorrowPayment: thủ thư hủy phiếu chưa trả (độc giả đổi ý); các cuốn được trả về.
func (s *LoanService) CancelBorrowPayment(ctx context.Context, id int64) error {
	return s.inTx(ctx, func(tx *gorm.DB) error {
		var status string
		found, err := scanOne(tx, &status, "SELECT status FROM borrow_payments WHERE id = ? FOR UPDATE", id)
		if err != nil {
			return err
		}
		if !found {
			return domain.NotFound("PAYMENT_NOT_FOUND", "Không tìm thấy phiếu thanh toán")
		}
		if status != "pending" {
			return domain.Rule("PAYMENT_NOT_PENDING", "Phiếu thanh toán đã "+paymentStatusVN(status))
		}
		st, err := loadSettings(tx)
		if err != nil {
			return err
		}
		if err := releasePayment(tx, id, s.today(), st.HoldDays, s.Now()); err != nil {
			return err
		}
		return tx.Exec("UPDATE borrow_payments SET status = 'cancelled' WHERE id = ?", id).Error
	})
}

// PaymentOutcome là kết quả xử lý thông báo của VNPay.
type PaymentOutcome struct {
	Code    string // RspCode trả lời VNPay: 00 nhận, 01 không có đơn, 02 đã xử lý, 04 sai tiền, 97 sai chữ ký, 99 lỗi
	Message string
	Status  string // trạng thái phiếu thanh toán sau khi xử lý; rỗng khi sai chữ ký hoặc không có đơn
	Amount  int
}

// ConfirmVNPay xử lý kết quả VNPay gửi về (IPN, hoặc trang return khi IPN chưa tới).
// Gọi nhiều lần cho cùng giao dịch cũng chỉ lập một phiếu mượn.
func (s *LoanService) ConfirmVNPay(ctx context.Context, q url.Values) (PaymentOutcome, error) {
	if s.VNPay == nil || !s.VNPay.Verify(q) {
		return PaymentOutcome{Code: "97", Message: "Invalid signature"}, nil
	}
	r := vnpay.ParseResult(q)
	out := PaymentOutcome{Amount: r.Amount}
	err := s.inTx(ctx, func(tx *gorm.DB) error {
		var p struct {
			ID          int64
			ReaderID    int64
			LibrarianID int64
			Amount      int
			Status      string
		}
		found, err := scanOne(tx, &p, `SELECT id, reader_id, librarian_id, amount, status
			FROM borrow_payments WHERE txn_ref = ? FOR UPDATE`, r.TxnRef)
		if err != nil {
			return err
		}
		switch {
		case !found:
			out.Code, out.Message = "01", "Order not found"
			return nil
		case p.Amount != r.Amount:
			out.Code, out.Message, out.Status = "04", "Invalid amount", p.Status
			return nil
		case p.Status != "pending":
			out.Code, out.Message, out.Status = "02", "Order already confirmed", p.Status
			return nil
		}

		st, err := loadSettings(tx)
		if err != nil {
			return err
		}
		now, today := s.Now(), s.today()
		out.Code, out.Message = "00", "Confirm Success"
		if !r.Success {
			out.Status = "failed"
			if err := releasePayment(tx, p.ID, today, st.HoldDays, now); err != nil {
				return err
			}
			return tx.Exec("UPDATE borrow_payments SET status = 'failed', bank_code = ? WHERE id = ?",
				r.BankCode, p.ID).Error
		}

		var copies []CopyInfo
		if err := tx.Raw(copySelect+` WHERE bc.id IN (SELECT copy_id FROM borrow_payment_items WHERE payment_id = ?)
			ORDER BY bc.barcode`, p.ID).Scan(&copies).Error; err != nil {
			return err
		}
		loan := &LoanResult{BorrowedAt: now}
		if err := createLoan(tx, loan, p.ReaderID, p.LibrarianID, copies, today.AddDays(st.LoanDays), now); err != nil {
			return err
		}
		out.Status = "paid"
		return tx.Exec(`UPDATE borrow_payments SET status = 'paid', loan_id = ?, paid_at = ?, bank_code = ?, gateway_txn_no = ?
			WHERE id = ?`, loan.LoanID, now, r.BankCode, r.TransactionNo, p.ID).Error
	})
	if err != nil {
		return PaymentOutcome{Code: "99", Message: "Unknown error"}, err
	}
	return out, nil
}

// loanResult đọc lại phiếu mượn đã lập để quầy in.
func loanResult(tx *gorm.DB, loanID int64) (*LoanResult, error) {
	var head struct {
		LoanID     int64
		ReaderName string
		CardNo     string
		BorrowedAt time.Time
	}
	if _, err := scanOne(tx, &head, `
		SELECT l.id AS loan_id, u.full_name AS reader_name, COALESCE(lc.card_no, '') AS card_no, l.borrowed_at
		FROM loans l JOIN readers r ON r.id = l.reader_id JOIN users u ON u.id = r.user_id
		LEFT JOIN LATERAL (SELECT card_no FROM library_cards WHERE reader_id = r.id
		                   ORDER BY (status = 'active') DESC, id DESC LIMIT 1) lc ON TRUE
		WHERE l.id = ?`, loanID); err != nil {
		return nil, err
	}
	res := &LoanResult{LoanID: head.LoanID, ReaderName: head.ReaderName, CardNo: head.CardNo, BorrowedAt: head.BorrowedAt}
	if err := tx.Raw(`SELECT li.id AS item_id, bc.barcode, b.title, li.due_date
		FROM loan_items li JOIN book_copies bc ON bc.id = li.copy_id JOIN books b ON b.id = bc.book_id
		WHERE li.loan_id = ? ORDER BY bc.barcode`, loanID).Scan(&res.Items).Error; err != nil {
		return nil, err
	}
	return res, nil
}

// newTxnRef tạo mã giao dịch gửi VNPay: "BP" + 10 ký tự chữ hoa/số ngẫu nhiên.
func newTxnRef() (string, error) {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	b := []byte("BP")
	for range 10 {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			return "", err
		}
		b = append(b, alphabet[n.Int64()])
	}
	return string(b), nil
}

func paymentStatusVN(status string) string {
	switch status {
	case "paid":
		return "thanh toán xong"
	case "failed":
		return "thanh toán không thành công"
	case "cancelled":
		return "bị hủy"
	case "expired":
		return "quá hạn thanh toán"
	}
	return status
}

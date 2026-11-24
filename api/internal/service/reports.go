package service

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/HutechLibraryManagemant/library-management/api/internal/domain"
)

// ReportService: Dashboard, báo cáo (YC13) và danh sách đặt giữ cho thủ thư.
type ReportService struct{ Base }

type DashboardStats struct {
	Titles       int `json:"titles"`
	Copies       int `json:"copies"`
	Available    int `json:"available"`
	Readers      int `json:"readers"`
	ActiveLoans  int `json:"active_loans"`
	OverdueLoans int `json:"overdue_loans"`
	TotalDebt    int `json:"total_debt"`
	Waiting      int `json:"waiting_reservations"`
	ReadyHolds   int `json:"ready_holds"`
}

func (s *ReportService) Dashboard(ctx context.Context) (*DashboardStats, error) {
	var d DashboardStats
	_, err := scanOne(s.db(ctx), &d, `
		SELECT (SELECT count(*) FROM books) AS titles,
		       (SELECT count(*) FROM book_copies WHERE status <> 'lost') AS copies,
		       (SELECT count(*) FROM book_copies WHERE status = 'available') AS available,
		       (SELECT count(*) FROM readers) AS readers,
		       (SELECT count(*) FROM loan_items WHERE returned_at IS NULL) AS active_loans,
		       (SELECT count(*) FROM loan_items WHERE returned_at IS NULL AND due_date < ?) AS overdue_loans,
		       COALESCE((SELECT sum(amount) FROM fines), 0) - COALESCE((SELECT sum(amount) FROM payments), 0) AS total_debt,
		       (SELECT count(*) FROM reservations WHERE status = 'waiting') AS waiting,
		       (SELECT count(*) FROM reservations WHERE status = 'ready' AND expires_at >= ?) AS ready_holds`,
		s.today(), s.today())
	return &d, err
}

type CategoryLoanRow struct {
	Category string `json:"category"`
	Loans    int    `json:"loans"`
	Readers  int    `json:"readers"`
}

// LoansByCategory: số lượt mượn theo thể loại trong khoảng [from, to] (theo ngày địa phương).
func (s *ReportService) LoansByCategory(ctx context.Context, from, to domain.Date) ([]CategoryLoanRow, error) {
	if to.Before(from) {
		return nil, domain.BadRequest("Ngày kết thúc phải sau ngày bắt đầu")
	}
	start := time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, time.Local)
	end := time.Date(to.Year(), to.Month(), to.Day(), 0, 0, 0, 0, time.Local).AddDate(0, 0, 1)
	rows := []CategoryLoanRow{}
	err := s.db(ctx).Raw(`
		SELECT c.name AS category, count(li.id) AS loans, count(DISTINCT l.reader_id) AS readers
		FROM loan_items li JOIN loans l ON l.id = li.loan_id
		JOIN book_copies bc ON bc.id = li.copy_id JOIN books b ON b.id = bc.book_id
		JOIN categories c ON c.id = b.category_id
		WHERE l.borrowed_at >= ? AND l.borrowed_at < ?
		GROUP BY c.name ORDER BY loans DESC, c.name`, start, end).Scan(&rows).Error
	return rows, err
}

type OverdueRow struct {
	ReaderName string      `json:"reader_name"`
	CardNo     string      `json:"card_no"`
	Phone      *string     `json:"phone"`
	Title      string      `json:"title"`
	Barcode    string      `json:"barcode"`
	DueDate    domain.Date `json:"due_date"`
	DaysLate   int         `json:"days_late"`
	LateFine   int         `json:"late_fine"`
}

// Overdue: các cuốn đang mượn đã quá hạn, trễ lâu nhất trước.
func (s *ReportService) Overdue(ctx context.Context) ([]OverdueRow, error) {
	db := s.db(ctx)
	st, err := loadSettings(db)
	if err != nil {
		return nil, err
	}
	today := s.today()
	rows := []OverdueRow{}
	if err := db.Raw(`
		SELECT u.full_name AS reader_name,
		       COALESCE((SELECT card_no FROM library_cards WHERE reader_id = r.id
		                 ORDER BY (status = 'active') DESC, id DESC LIMIT 1), '') AS card_no,
		       r.phone, b.title, bc.barcode, li.due_date
		FROM loan_items li JOIN loans l ON l.id = li.loan_id
		JOIN readers r ON r.id = l.reader_id JOIN users u ON u.id = r.user_id
		JOIN book_copies bc ON bc.id = li.copy_id JOIN books b ON b.id = bc.book_id
		WHERE li.returned_at IS NULL AND li.due_date < ?
		ORDER BY li.due_date, u.full_name`, today).Scan(&rows).Error; err != nil {
		return nil, err
	}
	for i := range rows {
		rows[i].DaysLate, rows[i].LateFine = lateFine(rows[i].DueDate, today, st.FinePerDay)
	}
	return rows, nil
}

// Debtors: độc giả còn nợ tiền phạt, nợ nhiều nhất trước.
func (s *ReportService) Debtors(ctx context.Context) ([]ReaderRow, error) {
	rows := []ReaderRow{}
	err := s.db(ctx).Raw("SELECT * FROM ("+readerSelect+") x WHERE x.debt > 0 ORDER BY x.debt DESC, x.full_name",
		s.today()).Scan(&rows).Error
	return rows, err
}

// Reservations: danh sách đặt giữ cho thủ thư (status rỗng = các lượt đang mở).
func (s *ReportService) Reservations(ctx context.Context, status string) ([]ReservationRow, error) {
	rows := []ReservationRow{}
	err := s.inTx(ctx, func(tx *gorm.DB) error {
		st, err := loadSettings(tx)
		if err != nil {
			return err
		}
		if err := expireHolds(tx, s.today(), st.HoldDays, s.Now()); err != nil {
			return err
		}
		where := " WHERE rs.status IN ('waiting', 'ready')"
		args := []any{}
		if status != "" {
			where, args = " WHERE rs.status = ?", []any{status}
		}
		return tx.Raw(reservationSelect+where+" ORDER BY rs.status, rs.created_at, rs.id", args...).Scan(&rows).Error
	})
	return rows, err
}

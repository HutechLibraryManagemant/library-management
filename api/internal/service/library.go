package service

import "context"

// LibraryInfo gồm số liệu công khai, quy định mượn (đọc từ bảng settings) và số đầu sách theo
// thể loại, dùng cho trang giới thiệu thư viện. Không chứa thông tin cá nhân.
type LibraryInfo struct {
	Stats      LibraryStats    `json:"stats"`
	Rules      LibraryRules    `json:"rules"`
	Categories []CategoryCount `json:"categories"`
}

type LibraryStats struct {
	Titles    int `json:"titles"`
	Copies    int `json:"copies"`
	Available int `json:"available"`
	Readers   int `json:"readers"`
}

type LibraryRules struct {
	ReaderMinAge    int `json:"reader_min_age"`
	ReaderMaxAge    int `json:"reader_max_age"`
	CardValidMonths int `json:"card_valid_months"`
	MaxLoans        int `json:"max_loans"`
	LoanDays        int `json:"loan_days"`
	MaxRenewals     int `json:"max_renewals"`
	RenewDays       int `json:"renew_days"`
	FinePerDay      int `json:"fine_per_day"`
	HoldDays        int `json:"hold_days"`
	MaxReservations int `json:"max_reservations"`
	BorrowFee       int `json:"borrow_fee"`
}

type CategoryCount struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Titles int    `json:"titles"`
}

func (s *CatalogService) LibraryInfo(ctx context.Context) (*LibraryInfo, error) {
	db := s.db(ctx)
	set, err := loadSettings(db)
	if err != nil {
		return nil, err
	}
	info := &LibraryInfo{Rules: LibraryRules{
		ReaderMinAge: set.ReaderMinAge, ReaderMaxAge: set.ReaderMaxAge, CardValidMonths: set.CardValidMonths,
		MaxLoans: set.MaxLoans, LoanDays: set.LoanDays, MaxRenewals: set.MaxRenewals, RenewDays: set.RenewDays,
		FinePerDay: set.FinePerDay, HoldDays: set.HoldDays, MaxReservations: set.MaxReservations,
		BorrowFee: set.BorrowFee,
	}}
	if _, err := scanOne(db, &info.Stats, `
		SELECT (SELECT count(*) FROM books) AS titles,
		       (SELECT count(*) FROM book_copies WHERE status <> 'lost') AS copies,
		       (SELECT count(*) FROM book_copies WHERE status = 'available') AS available,
		       (SELECT count(*) FROM readers) AS readers`); err != nil {
		return nil, err
	}
	info.Categories = []CategoryCount{}
	err = db.Raw(`SELECT c.id, c.name, count(b.id) AS titles
		FROM categories c LEFT JOIN books b ON b.category_id = c.id
		GROUP BY c.id ORDER BY c.name`).Scan(&info.Categories).Error
	return info, err
}

package service

import (
	"context"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"github.com/HutechLibraryManagemant/library-management/api/internal/domain"
)

// CatalogService: thể loại, tác giả, NXB, đầu sách, cuốn sách (YC04, YC05, QĐ2).
type CatalogService struct{ Base }

// ---------- Thể loại, tác giả, NXB ----------

type NamedItem struct {
	ID      int64   `json:"id"`
	Name    string  `json:"name"`
	Address *string `json:"address,omitempty"`
}

type NamedInput struct {
	Name    string  `json:"name" binding:"required,max=150"`
	Address *string `json:"address" binding:"omitempty,max=255"`
}

// catalogTables chỉ cho phép 3 bảng danh mục, tránh ghép tên bảng tùy ý vào SQL.
var catalogTables = map[string]string{
	"categories": "Thể loại",
	"authors":    "Tác giả",
	"publishers": "Nhà xuất bản",
}

func (s *CatalogService) ListNamed(ctx context.Context, table string) ([]NamedItem, error) {
	if _, ok := catalogTables[table]; !ok {
		return nil, domain.ErrNotFound
	}
	cols := "id, name"
	if table == "publishers" {
		cols += ", address"
	}
	items := []NamedItem{}
	err := s.db(ctx).Raw("SELECT " + cols + " FROM " + table + " ORDER BY name").Scan(&items).Error
	return items, err
}

func (s *CatalogService) SaveNamed(ctx context.Context, table string, id int64, in NamedInput) (*NamedItem, error) {
	label, ok := catalogTables[table]
	if !ok {
		return nil, domain.ErrNotFound
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, domain.BadRequest("Tên không được để trống")
	}
	var address *string
	if table == "publishers" {
		address = trimPtr(in.Address)
	}

	var item NamedItem
	var err error
	var found bool
	db := s.db(ctx)
	switch {
	case id == 0 && table == "publishers":
		found, err = scanOne(db, &item, "INSERT INTO publishers (name, address) VALUES (?, ?) RETURNING id, name, address", name, address)
	case id == 0:
		found, err = scanOne(db, &item, "INSERT INTO "+table+" (name) VALUES (?) RETURNING id, name", name)
	case table == "publishers":
		found, err = scanOne(db, &item, "UPDATE publishers SET name = ?, address = ? WHERE id = ? RETURNING id, name, address", name, address, id)
	default:
		found, err = scanOne(db, &item, "UPDATE "+table+" SET name = ? WHERE id = ? RETURNING id, name", name, id)
	}
	if isUniqueViolation(err) {
		return nil, domain.Conflict("NAME_TAKEN", label+" \""+name+"\" đã có")
	}
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, domain.NotFound("NOT_FOUND", "Không tìm thấy "+strings.ToLower(label))
	}
	return &item, nil
}

// ---------- Đầu sách ----------

type BookSummary struct {
	ID              int64   `json:"id"`
	Title           string  `json:"title"`
	ISBN            *string `json:"isbn" gorm:"column:isbn"`
	PublishYear     int     `json:"publish_year"`
	Price           int     `json:"price"`
	CategoryID      int64   `json:"category_id"`
	CategoryName    string  `json:"category_name"`
	PublisherID     *int64  `json:"publisher_id"`
	PublisherName   *string `json:"publisher_name"`
	Authors         string  `json:"authors"`
	TotalCopies     int     `json:"total_copies"`
	AvailableCopies int     `json:"available_copies"`
}

type BookDetail struct {
	BookSummary
	Pages               *int    `json:"pages"`
	Description         *string `json:"description"`
	AuthorIDs           []int64 `json:"author_ids"`
	WaitingReservations int     `json:"waiting_reservations"`
}

type BookFilter struct {
	Q          string
	CategoryID int64
	// Newest: sách nhập gần nhất lên trước (trang chủ "Sách mới về"); mặc định theo tên sách
	Newest bool
}

const bookSelect = `
SELECT b.id, b.title, b.isbn, b.publish_year, b.price, b.category_id, c.name AS category_name,
       b.publisher_id, p.name AS publisher_name,
       COALESCE((SELECT string_agg(a.name, ', ' ORDER BY a.name) FROM book_authors ba
                 JOIN authors a ON a.id = ba.author_id WHERE ba.book_id = b.id), '') AS authors,
       (SELECT count(*) FROM book_copies bc WHERE bc.book_id = b.id AND bc.status <> 'lost') AS total_copies,
       (SELECT count(*) FROM book_copies bc WHERE bc.book_id = b.id AND bc.status = 'available') AS available_copies
FROM books b
JOIN categories c ON c.id = b.category_id
LEFT JOIN publishers p ON p.id = b.publisher_id`

const bookWhere = `
WHERE (? = '' OR b.title ILIKE ? OR b.isbn = ? OR c.name ILIKE ?
       OR EXISTS (SELECT 1 FROM book_authors ba JOIN authors a ON a.id = ba.author_id
                  WHERE ba.book_id = b.id AND a.name ILIKE ?))
  AND (? = 0 OR b.category_id = ?)`

// SearchBooks tra cứu theo tên, tác giả, thể loại, ISBN (YC05).
func (s *CatalogService) SearchBooks(ctx context.Context, f BookFilter, p Page) (PageResult[BookSummary], error) {
	q := strings.TrimSpace(f.Q)
	like := likePattern(q)
	args := []any{q, like, q, like, like, f.CategoryID, f.CategoryID}

	var total int64
	db := s.db(ctx)
	if err := db.Raw(`SELECT count(*) FROM books b JOIN categories c ON c.id = b.category_id`+bookWhere, args...).
		Scan(&total).Error; err != nil {
		return PageResult[BookSummary]{}, err
	}
	order := " ORDER BY b.title, b.id"
	if f.Newest {
		order = " ORDER BY b.id DESC"
	}
	var items []BookSummary
	err := db.Raw(bookSelect+bookWhere+order+" LIMIT ? OFFSET ?",
		append(args, p.Size, p.Offset())...).Scan(&items).Error
	return newPageResult(items, p, total), err
}

func (s *CatalogService) GetBook(ctx context.Context, id int64) (*BookDetail, error) {
	db := s.db(ctx)
	var d BookDetail
	found, err := scanOne(db, &d.BookSummary, bookSelect+" WHERE b.id = ?", id)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, domain.NotFound("BOOK_NOT_FOUND", "Không tìm thấy đầu sách")
	}
	var extra struct {
		Pages       *int
		Description *string
	}
	if _, err := scanOne(db, &extra, "SELECT pages, description FROM books WHERE id = ?", id); err != nil {
		return nil, err
	}
	d.Pages, d.Description = extra.Pages, extra.Description
	d.AuthorIDs = []int64{}
	if err := db.Raw("SELECT author_id FROM book_authors WHERE book_id = ? ORDER BY author_id", id).
		Scan(&d.AuthorIDs).Error; err != nil {
		return nil, err
	}
	err = db.Raw("SELECT count(*) FROM reservations WHERE book_id = ? AND status = 'waiting'", id).
		Scan(&d.WaitingReservations).Error
	return &d, err
}

type BookInput struct {
	Title       string  `json:"title" binding:"required,max=255"`
	ISBN        *string `json:"isbn" binding:"omitempty,max=17"`
	CategoryID  int64   `json:"category_id" binding:"required"`
	PublisherID *int64  `json:"publisher_id"`
	PublishYear int     `json:"publish_year" binding:"required"`
	Pages       *int    `json:"pages" binding:"omitempty,min=1"`
	Price       int     `json:"price" binding:"min=0"`
	Description *string `json:"description"`
	AuthorIDs   []int64 `json:"author_ids"`
}

// SaveBook tạo (id = 0) hoặc sửa đầu sách; kiểm QĐ2 về năm xuất bản.
func (s *CatalogService) SaveBook(ctx context.Context, id int64, in BookInput) (*BookDetail, error) {
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return nil, domain.BadRequest("Tên sách không được để trống")
	}
	isbn := trimPtr(in.ISBN)
	desc := trimPtr(in.Description)
	if in.PublisherID != nil && *in.PublisherID == 0 {
		in.PublisherID = nil
	}

	err := s.inTx(ctx, func(tx *gorm.DB) error {
		st, err := loadSettings(tx)
		if err != nil {
			return err
		}
		year := s.today().Year()
		if in.PublishYear > year || in.PublishYear < year-st.MaxBookAgeYears {
			return domain.Rule("BOOK_TOO_OLD", fmt.Sprintf(
				"Chỉ nhận sách xuất bản từ năm %d đến %d (QĐ2)", year-st.MaxBookAgeYears, year))
		}

		if id == 0 {
			if err := tx.Raw(`INSERT INTO books (isbn, title, category_id, publisher_id, publish_year, pages, price, description)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?) RETURNING id`,
				isbn, title, in.CategoryID, in.PublisherID, in.PublishYear, in.Pages, in.Price, desc).Scan(&id).Error; err != nil {
				return err
			}
		} else {
			res := tx.Exec(`UPDATE books SET isbn = ?, title = ?, category_id = ?, publisher_id = ?, publish_year = ?,
				pages = ?, price = ?, description = ? WHERE id = ?`,
				isbn, title, in.CategoryID, in.PublisherID, in.PublishYear, in.Pages, in.Price, desc, id)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				return domain.NotFound("BOOK_NOT_FOUND", "Không tìm thấy đầu sách")
			}
			if err := tx.Exec("DELETE FROM book_authors WHERE book_id = ?", id).Error; err != nil {
				return err
			}
		}
		for _, aid := range uniqueIDs(in.AuthorIDs) {
			if err := tx.Exec("INSERT INTO book_authors (book_id, author_id) VALUES (?, ?)", id, aid).Error; err != nil {
				return err
			}
		}
		return nil
	})
	switch {
	case isUniqueViolation(err):
		return nil, domain.Conflict("ISBN_TAKEN", "ISBN này đã có trong thư viện")
	case isForeignKeyViolation(err):
		return nil, domain.BadRequest("Thể loại, NXB hoặc tác giả không tồn tại")
	case err != nil:
		return nil, err
	}
	return s.GetBook(ctx, id)
}

// DeleteBook chỉ xóa được đầu sách chưa có cuốn nào và chưa ai đặt giữ.
func (s *CatalogService) DeleteBook(ctx context.Context, id int64) error {
	return s.inTx(ctx, func(tx *gorm.DB) error {
		var used int64
		if err := tx.Raw(`SELECT (SELECT count(*) FROM book_copies WHERE book_id = ?)
			+ (SELECT count(*) FROM reservations WHERE book_id = ?)`, id, id).Scan(&used).Error; err != nil {
			return err
		}
		if used > 0 {
			return domain.Rule("BOOK_IN_USE", "Đầu sách đã có cuốn sách hoặc lượt đặt giữ, không xóa được")
		}
		res := tx.Exec("DELETE FROM books WHERE id = ?", id)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return domain.NotFound("BOOK_NOT_FOUND", "Không tìm thấy đầu sách")
		}
		return nil
	})
}

// ---------- Cuốn sách ----------

type CopyRow struct {
	ID           int64        `json:"id"`
	Barcode      string       `json:"barcode"`
	Status       string       `json:"status"`
	ReceivedAt   domain.Date  `json:"received_at"`
	BorrowerName *string      `json:"borrower_name"`
	DueDate      *domain.Date `json:"due_date"`
	HeldFor      *string      `json:"held_for"`
}

func (s *CatalogService) ListCopies(ctx context.Context, bookID int64) ([]CopyRow, error) {
	rows := []CopyRow{}
	err := s.db(ctx).Raw(`
		SELECT bc.id, bc.barcode, bc.status, bc.received_at,
		       (SELECT u.full_name FROM loan_items li JOIN loans l ON l.id = li.loan_id
		        JOIN readers r ON r.id = l.reader_id JOIN users u ON u.id = r.user_id
		        WHERE li.copy_id = bc.id AND li.returned_at IS NULL) AS borrower_name,
		       (SELECT li.due_date FROM loan_items li WHERE li.copy_id = bc.id AND li.returned_at IS NULL) AS due_date,
		       (SELECT u.full_name FROM reservations rs JOIN readers r ON r.id = rs.reader_id
		        JOIN users u ON u.id = r.user_id WHERE rs.copy_id = bc.id AND rs.status = 'ready') AS held_for
		FROM book_copies bc WHERE bc.book_id = ? ORDER BY bc.id`, bookID).Scan(&rows).Error
	return rows, err
}

// AddCopies tiếp nhận count cuốn mới cho đầu sách, mã vạch tự sinh dạng C0000123.
// Cuốn mới được giao ngay cho người đang chờ đặt giữ (YC14).
func (s *CatalogService) AddCopies(ctx context.Context, bookID int64, count int) ([]CopyRow, error) {
	if count < 1 || count > 50 {
		return nil, domain.BadRequest("Số cuốn phải từ 1 đến 50")
	}
	today := s.today()
	err := s.inTx(ctx, func(tx *gorm.DB) error {
		var exists bool
		if err := tx.Raw("SELECT EXISTS (SELECT 1 FROM books WHERE id = ?)", bookID).Scan(&exists).Error; err != nil {
			return err
		}
		if !exists {
			return domain.NotFound("BOOK_NOT_FOUND", "Không tìm thấy đầu sách")
		}
		var ids []int64
		if err := tx.Raw(`
			WITH n AS (SELECT nextval('book_copies_id_seq') AS id FROM generate_series(1, ?))
			INSERT INTO book_copies (id, book_id, barcode, received_at)
			SELECT id, ?, 'C' || lpad(id::text, 7, '0'), ? FROM n RETURNING id`, count, bookID, today).
			Scan(&ids).Error; err != nil {
			return err
		}
		st, err := loadSettings(tx)
		if err != nil {
			return err
		}
		for _, cid := range ids {
			if _, err := assignHold(tx, cid, bookID, today, st.HoldDays, s.Now()); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.ListCopies(ctx, bookID)
}

func uniqueIDs(ids []int64) []int64 {
	seen := map[int64]bool{}
	out := []int64{}
	for _, id := range ids {
		if id > 0 && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

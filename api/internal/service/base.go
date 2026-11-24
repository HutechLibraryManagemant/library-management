package service

import (
	"context"
	"crypto/rand"
	"errors"
	"math/big"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"

	"github.com/HutechLibraryManagemant/library-management/api/internal/domain"
)

// Base gom CSDL và đồng hồ dùng chung cho các service (đồng hồ thay được khi test).
type Base struct {
	DB  *gorm.DB
	Now func() time.Time
}

func NewBase(db *gorm.DB) Base { return Base{DB: db, Now: time.Now} }

func (b Base) today() domain.Date { return domain.Today(b.Now()) }

func (b Base) db(ctx context.Context) *gorm.DB { return b.DB.WithContext(ctx) }

// inTx chạy fn trong transaction; fn trả lỗi thì rollback toàn bộ.
func (b Base) inTx(ctx context.Context, fn func(tx *gorm.DB) error) error {
	return b.DB.WithContext(ctx).Transaction(fn)
}

// scanOne chạy truy vấn một dòng; trả false khi không có dòng nào.
func scanOne(db *gorm.DB, dest any, query string, args ...any) (bool, error) {
	res := db.Raw(query, args...).Scan(dest)
	return res.RowsAffected > 0, res.Error
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func isForeignKeyViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23503"
}

// likePattern bọc từ khóa thành %từ khóa% cho ILIKE, thoát ký tự đặc biệt.
func likePattern(q string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return "%" + r.Replace(strings.TrimSpace(q)) + "%"
}

// Page là tham số phân trang (page bắt đầu từ 1).
type Page struct {
	Page int
	Size int
}

func NewPage(page, size int) Page {
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}
	return Page{Page: page, Size: size}
}

func (p Page) Offset() int { return (p.Page - 1) * p.Size }

type PageMeta struct {
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
	Total    int64 `json:"total"`
}

// PageResult là phản hồi danh sách có phân trang: {"data": [...], "meta": {...}}.
type PageResult[T any] struct {
	Data []T      `json:"data"`
	Meta PageMeta `json:"meta"`
}

func newPageResult[T any](items []T, p Page, total int64) PageResult[T] {
	if items == nil {
		items = []T{}
	}
	return PageResult[T]{Data: items, Meta: PageMeta{Page: p.Page, PageSize: p.Size, Total: total}}
}

// tempPassword tạo mật khẩu tạm 10 ký tự, bỏ các ký tự dễ nhầm (0/O, 1/l/I).
func tempPassword() (string, error) {
	const alphabet = "abcdefghijkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	b := make([]byte, 10)
	for i := range b {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			return "", err
		}
		b[i] = alphabet[n.Int64()]
	}
	return string(b), nil
}

func trimPtr(s *string) *string {
	if s == nil {
		return nil
	}
	v := strings.TrimSpace(*s)
	if v == "" {
		return nil
	}
	return &v
}

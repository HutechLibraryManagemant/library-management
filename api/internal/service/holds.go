package service

import (
	"time"

	"gorm.io/gorm"

	"github.com/HutechLibraryManagemant/library-management/api/internal/domain"
)

// Quy tắc đặt giữ (YC14):
//   - Độc giả đặt giữ một đầu sách khi không còn cuốn nào sẵn sàng → lượt "waiting".
//   - Khi một cuốn của đầu sách đó rảnh (trả về, nhập mới, hết hạn giữ), lượt chờ
//     lâu nhất thành "ready": cuốn chuyển "reserved" và được giữ hold_days ngày.
//   - Chỉ người được giữ mượn được cuốn "reserved"; mượn xong lượt thành "fulfilled".
//   - Quá hạn giữ thì lượt thành "expired" và cuốn chuyển cho người chờ kế tiếp.

// assignHold giao cuốn copyID vừa rảnh cho lượt chờ lâu nhất của đầu sách,
// hoặc trả cuốn về "available" nếu không ai chờ. Trả tên người được giữ (nếu có).
func assignHold(tx *gorm.DB, copyID, bookID int64, today domain.Date, holdDays int, now time.Time) (*string, error) {
	var waiting struct {
		ID         int64
		ReaderName string
	}
	found, err := scanOne(tx, &waiting, `
		SELECT rs.id, u.full_name AS reader_name FROM reservations rs
		JOIN readers r ON r.id = rs.reader_id JOIN users u ON u.id = r.user_id
		WHERE rs.book_id = ? AND rs.status = 'waiting'
		ORDER BY rs.created_at, rs.id LIMIT 1 FOR UPDATE OF rs`, bookID)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, tx.Exec("UPDATE book_copies SET status = 'available' WHERE id = ?", copyID).Error
	}
	if err := tx.Exec(`UPDATE reservations SET status = 'ready', copy_id = ?, ready_at = ?, expires_at = ?
		WHERE id = ?`, copyID, now, today.AddDays(holdDays), waiting.ID).Error; err != nil {
		return nil, err
	}
	if err := tx.Exec("UPDATE book_copies SET status = 'reserved' WHERE id = ?", copyID).Error; err != nil {
		return nil, err
	}
	return &waiting.ReaderName, nil
}

// expireHolds chuyển các lượt giữ đã quá hạn sang "expired" và giao cuốn cho người kế tiếp.
// Gọi ở đầu các nghiệp vụ mượn, trả, đặt giữ để trạng thái luôn đúng mà không cần tác vụ nền.
func expireHolds(tx *gorm.DB, today domain.Date, holdDays int, now time.Time) error {
	var expired []struct {
		ID     int64
		CopyID *int64
		BookID int64
	}
	if err := tx.Raw(`SELECT id, copy_id, book_id FROM reservations
		WHERE status = 'ready' AND expires_at < ? ORDER BY id FOR UPDATE`, today).Scan(&expired).Error; err != nil {
		return err
	}
	for _, e := range expired {
		if err := tx.Exec("UPDATE reservations SET status = 'expired' WHERE id = ?", e.ID).Error; err != nil {
			return err
		}
		if e.CopyID != nil {
			if _, err := assignHold(tx, *e.CopyID, e.BookID, today, holdDays, now); err != nil {
				return err
			}
		}
	}
	return nil
}

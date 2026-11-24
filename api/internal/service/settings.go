package service

import (
	"context"
	"fmt"
	"strconv"

	"gorm.io/gorm"

	"github.com/HutechLibraryManagemant/library-management/api/internal/domain"
)

// Settings là giá trị hiện hành của QĐ1–QĐ4, QĐ9 và YC14 (bảng settings).
type Settings struct {
	ReaderMinAge    int
	ReaderMaxAge    int
	CardValidMonths int
	MaxBookAgeYears int
	MaxLoans        int
	LoanDays        int
	MaxRenewals     int
	RenewDays       int
	FinePerDay      int
	HoldDays        int
	MaxReservations int
	BorrowFee       int // QĐ9: phí mượn mỗi cuốn, 0 = không thu
}

// settingMin là giá trị nhỏ nhất được phép của từng khóa.
var settingMin = map[string]int{
	"reader_min_age": 1, "reader_max_age": 1, "card_valid_months": 1, "max_book_age_years": 1,
	"max_loans": 1, "loan_days": 1, "max_renewals": 0, "renew_days": 1, "fine_per_day": 0,
	"hold_days": 1, "max_reservations": 0, "borrow_fee": 0,
}

func loadSettings(db *gorm.DB) (Settings, error) {
	var rows []struct{ Key, Value string }
	if err := db.Raw("SELECT key, value FROM settings").Scan(&rows).Error; err != nil {
		return Settings{}, err
	}
	m := make(map[string]int, len(rows))
	for _, r := range rows {
		v, err := strconv.Atoi(r.Value)
		if err != nil {
			return Settings{}, fmt.Errorf("tham số %s không phải số: %w", r.Key, err)
		}
		m[r.Key] = v
	}
	for key := range settingMin {
		if _, ok := m[key]; !ok {
			return Settings{}, fmt.Errorf("thiếu tham số %s trong bảng settings", key)
		}
	}
	return Settings{
		ReaderMinAge: m["reader_min_age"], ReaderMaxAge: m["reader_max_age"],
		CardValidMonths: m["card_valid_months"], MaxBookAgeYears: m["max_book_age_years"],
		MaxLoans: m["max_loans"], LoanDays: m["loan_days"], MaxRenewals: m["max_renewals"],
		RenewDays: m["renew_days"], FinePerDay: m["fine_per_day"], HoldDays: m["hold_days"],
		MaxReservations: m["max_reservations"], BorrowFee: m["borrow_fee"],
	}, nil
}

type SettingService struct{ Base }

type SettingItem struct {
	Key         string `json:"key"`
	Value       int    `json:"value"`
	Description string `json:"description"`
}

func (s *SettingService) List(ctx context.Context) ([]SettingItem, error) {
	var rows []struct{ Key, Value, Description string }
	if err := s.db(ctx).Raw("SELECT key, value, COALESCE(description, '') AS description FROM settings ORDER BY key").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	items := make([]SettingItem, 0, len(rows))
	for _, r := range rows {
		v, _ := strconv.Atoi(r.Value)
		items = append(items, SettingItem{Key: r.Key, Value: v, Description: r.Description})
	}
	return items, nil
}

// Update đổi giá trị các tham số (QĐ6). Chỉ nhận khóa đã có, số nguyên không âm.
func (s *SettingService) Update(ctx context.Context, values map[string]int) error {
	if len(values) == 0 {
		return domain.BadRequest("Không có tham số nào để cập nhật")
	}
	for key, v := range values {
		min, ok := settingMin[key]
		if !ok {
			return domain.BadRequest("Không có tham số " + key)
		}
		if v < min {
			return domain.Rule("SETTING_INVALID", fmt.Sprintf("Tham số %s phải từ %d trở lên", key, min))
		}
	}
	return s.inTx(ctx, func(tx *gorm.DB) error {
		for key, v := range values {
			if err := tx.Exec("UPDATE settings SET value = ? WHERE key = ?", strconv.Itoa(v), key).Error; err != nil {
				return err
			}
		}
		cur, err := loadSettings(tx)
		if err != nil {
			return err
		}
		if cur.ReaderMinAge >= cur.ReaderMaxAge {
			return domain.Rule("SETTING_INVALID", "Tuổi tối thiểu phải nhỏ hơn tuổi tối đa")
		}
		return nil
	})
}

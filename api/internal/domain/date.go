package domain

import (
	"database/sql/driver"
	"fmt"
	"math"
	"strings"
	"time"
)

// Date là một ngày lịch (cột DATE), lưu bằng 00:00 UTC để không lệch múi giờ
// khi ghi/đọc CSDL; JSON dạng "2006-01-02".
type Date struct{ time.Time }

func NewDate(t time.Time) Date {
	y, m, d := t.Date()
	return Date{time.Date(y, m, d, 0, 0, 0, 0, time.UTC)}
}

// Today trả ngày hôm nay theo giờ địa phương (time.Local).
func Today(now time.Time) Date { return NewDate(now.In(time.Local)) }

func ParseDate(s string) (Date, error) {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return Date{}, err
	}
	return Date{t}, nil
}

func (d Date) String() string       { return d.Format("2006-01-02") }
func (d Date) VN() string           { return d.Format("02/01/2006") }
func (d Date) AddDays(n int) Date   { return Date{d.AddDate(0, 0, n)} }
func (d Date) AddMonths(n int) Date { return Date{d.AddDate(0, n, 0)} }
func (d Date) Before(o Date) bool   { return d.Time.Before(o.Time) }
func (d Date) After(o Date) bool    { return d.Time.After(o.Time) }

// DaysBetween trả số ngày từ from đến to (âm nếu to trước from).
func DaysBetween(from, to Date) int {
	return int(math.Round(to.Sub(from.Time).Hours() / 24))
}

// AgeOn trả số tuổi tròn của người sinh ngày d tính đến ngày on.
func (d Date) AgeOn(on Date) int {
	age := on.Year() - d.Year()
	if on.Month() < d.Month() || (on.Month() == d.Month() && on.Day() < d.Day()) {
		age-- // chưa tới sinh nhật năm nay
	}
	return age
}

func (d Date) MarshalJSON() ([]byte, error) {
	if d.IsZero() {
		return []byte("null"), nil
	}
	return []byte(`"` + d.String() + `"`), nil
}

func (d *Date) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)
	if s == "" || s == "null" {
		*d = Date{}
		return nil
	}
	parsed, err := ParseDate(s)
	if err != nil {
		return fmt.Errorf("ngày phải có dạng YYYY-MM-DD: %w", err)
	}
	*d = parsed
	return nil
}

func (d *Date) Scan(v any) error {
	switch t := v.(type) {
	case time.Time:
		*d = NewDate(t)
		return nil
	case nil:
		*d = Date{}
		return nil
	}
	return fmt.Errorf("không đọc được ngày từ %T", v)
}

func (d Date) Value() (driver.Value, error) {
	if d.IsZero() {
		return nil, nil
	}
	return d.Time, nil
}

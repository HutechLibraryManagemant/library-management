// Package database mở kết nối GORM và chạy migration SQL.
package database

import (
	"errors"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/HutechLibraryManagemant/library-management/api/migrations"
)

func Open(url string) (*gorm.DB, error) {
	// Không log lỗi SQL ở đây: lỗi nghiệp vụ (trùng email, ISBN…) được đổi thành
	// thông báo cho người dùng, lỗi bất ngờ được httpx.Abort ghi log.
	return gorm.Open(postgres.Open(url), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
}

// Migrate chạy mọi file migrations/*.up.sql chưa chạy.
func Migrate(url string) error {
	src, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return err
	}
	m, err := migrate.NewWithSourceInstance("iofs", src, url)
	if err != nil {
		return err
	}
	defer m.Close()
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}
	return nil
}

// Package migrations nhúng các file SQL để server tự chạy migrate khi khởi động.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS

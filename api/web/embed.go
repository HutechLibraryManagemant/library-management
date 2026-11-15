// Package web nhúng bản build của giao diện (web/apps/web-antd/dist copy vào api/web/dist khi `make build`)
// để chạy giao diện và API trong cùng một file, cùng origin.
package web

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"

	"github.com/gin-gonic/gin"
)

//go:embed all:dist
var dist embed.FS

// Handler phục vụ file tĩnh của SPA; đường dẫn không phải file trả index.html
// để Vue Router xử lý. Trả nil khi chưa build web (lúc dev dùng Vite).
func Handler() gin.HandlerFunc {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		return nil
	}
	index, err := fs.ReadFile(sub, "index.html")
	if err != nil {
		return nil
	}
	files := http.FileServer(http.FS(sub))
	return func(c *gin.Context) {
		name := strings.TrimPrefix(path.Clean(c.Request.URL.Path), "/")
		if info, err := fs.Stat(sub, name); err == nil && !info.IsDir() && name != "index.html" {
			files.ServeHTTP(c.Writer, c.Request)
			return
		}
		c.Data(http.StatusOK, "text/html; charset=utf-8", index)
	}
}

package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/HutechLibraryManagemant/library-management/api/internal/service"
)

// SearchBooks: GET /books, /admin/books — ?q=&category_id=&page=&page_size=
func (h *Handler) SearchBooks(c *gin.Context) {
	f := service.BookFilter{Q: c.Query("q"), CategoryID: int64(queryInt(c, "category_id")), Newest: c.Query("sort") == "new"}
	res, err := h.Catalog.SearchBooks(c.Request.Context(), f, page(c))
	reply(c, res, err)
}

// LibraryInfo: số liệu và quy định mượn cho trang giới thiệu, không cần đăng nhập.
func (h *Handler) LibraryInfo(c *gin.Context) {
	res, err := h.Catalog.LibraryInfo(c.Request.Context())
	reply(c, res, err)
}

func (h *Handler) GetBook(c *gin.Context) {
	id, ok := idParam(c, "id")
	if !ok {
		return
	}
	res, err := h.Catalog.GetBook(c.Request.Context(), id)
	reply(c, res, err)
}

func (h *Handler) CreateBook(c *gin.Context) {
	var in service.BookInput
	if !bind(c, &in) {
		return
	}
	res, err := h.Catalog.SaveBook(c.Request.Context(), 0, in)
	reply(c, res, err, http.StatusCreated)
}

func (h *Handler) UpdateBook(c *gin.Context) {
	id, ok := idParam(c, "id")
	var in service.BookInput
	if !ok || !bind(c, &in) {
		return
	}
	res, err := h.Catalog.SaveBook(c.Request.Context(), id, in)
	reply(c, res, err)
}

func (h *Handler) DeleteBook(c *gin.Context) {
	id, ok := idParam(c, "id")
	if !ok {
		return
	}
	reply(c, nil, h.Catalog.DeleteBook(c.Request.Context(), id), http.StatusNoContent)
}

func (h *Handler) ListCopies(c *gin.Context) {
	id, ok := idParam(c, "id")
	if !ok {
		return
	}
	res, err := h.Catalog.ListCopies(c.Request.Context(), id)
	reply(c, res, err)
}

type addCopiesRequest struct {
	Count int `json:"count" binding:"required,min=1,max=50"`
}

// AddCopies: POST /admin/books/:id/copies — tiếp nhận thêm cuốn sách.
func (h *Handler) AddCopies(c *gin.Context) {
	id, ok := idParam(c, "id")
	var req addCopiesRequest
	if !ok || !bind(c, &req) {
		return
	}
	res, err := h.Catalog.AddCopies(c.Request.Context(), id, req.Count)
	reply(c, res, err, http.StatusCreated)
}

// ListNamed / CreateNamed / UpdateNamed phục vụ 3 danh mục: categories, authors, publishers.
func (h *Handler) ListNamed(table string) gin.HandlerFunc {
	return func(c *gin.Context) {
		res, err := h.Catalog.ListNamed(c.Request.Context(), table)
		reply(c, res, err)
	}
}

func (h *Handler) CreateNamed(table string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in service.NamedInput
		if !bind(c, &in) {
			return
		}
		res, err := h.Catalog.SaveNamed(c.Request.Context(), table, 0, in)
		reply(c, res, err, http.StatusCreated)
	}
}

func (h *Handler) UpdateNamed(table string) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := idParam(c, "id")
		var in service.NamedInput
		if !ok || !bind(c, &in) {
			return
		}
		res, err := h.Catalog.SaveNamed(c.Request.Context(), table, id, in)
		reply(c, res, err)
	}
}

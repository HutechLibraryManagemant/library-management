package domain

import "net/http"

// AppError là lỗi trả về cho client dạng {"error": {"code", "message"}}.
type AppError struct {
	Status  int
	Code    string
	Message string
}

func (e *AppError) Error() string { return e.Code + ": " + e.Message }

var (
	ErrInternal        = &AppError{http.StatusInternalServerError, "INTERNAL", "Lỗi hệ thống, vui lòng thử lại"}
	ErrBadRequest      = &AppError{http.StatusBadRequest, "BAD_REQUEST", "Dữ liệu gửi lên không hợp lệ"}
	ErrUnauthenticated = &AppError{http.StatusUnauthorized, "UNAUTHENTICATED", "Vui lòng đăng nhập"}
	ErrInvalidLogin    = &AppError{http.StatusUnauthorized, "INVALID_CREDENTIALS", "Email hoặc mật khẩu không đúng"}
	ErrNotFound        = &AppError{http.StatusNotFound, "NOT_FOUND", "Không tìm thấy"}
	ErrNotImplemented  = &AppError{http.StatusNotImplemented, "NOT_IMPLEMENTED", "Chức năng chưa làm"}
)

// Forbidden báo thiếu một mã quyền cụ thể.
func Forbidden(code string) *AppError {
	return &AppError{http.StatusForbidden, "FORBIDDEN", "Thiếu quyền " + code}
}

// BadRequest báo dữ liệu gửi lên sai định dạng hoặc thiếu.
func BadRequest(msg string) *AppError {
	return &AppError{http.StatusBadRequest, "BAD_REQUEST", msg}
}

// NotFound báo không tìm thấy đối tượng với thông điệp cụ thể.
func NotFound(code, msg string) *AppError {
	return &AppError{http.StatusNotFound, code, msg}
}

// Conflict báo trùng dữ liệu (email, ISBN, mã vạch, mã vai trò…).
func Conflict(code, msg string) *AppError {
	return &AppError{http.StatusConflict, code, msg}
}

// Rule báo vi phạm quy định nghiệp vụ (QĐ1–QĐ7, YC14).
func Rule(code, msg string) *AppError {
	return &AppError{http.StatusUnprocessableEntity, code, msg}
}

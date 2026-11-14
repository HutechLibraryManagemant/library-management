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

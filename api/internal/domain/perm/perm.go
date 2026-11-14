// Package perm là nguồn duy nhất của mã quyền. Khi thêm mã mới phải thêm
// migration seed vào bảng permissions và gán cho vai trò admin.
package perm

const (
	SelfRead      = "self:read"
	SelfRenew     = "self:renew"
	SelfReserve   = "self:reserve"
	AdminAccess   = "admin:access"
	BookManage    = "book:manage"
	CatalogManage = "catalog:manage"
	ReaderRead    = "reader:read"
	ReaderCreate  = "reader:create"
	CardManage    = "card:manage"
	LoanCreate    = "loan:create"
	LoanReturn    = "loan:return"
	FineCollect   = "fine:collect"
	ReportView    = "report:view"
	SettingRead   = "setting:read"
	SettingUpdate = "setting:update"
	UserManage    = "user:manage"
	RoleManage    = "role:manage"
)

// All liệt kê mọi mã quyền, khớp với seed trong migrations (000002, 000004).
var All = []string{
	SelfRead, SelfRenew, SelfReserve, AdminAccess, BookManage, CatalogManage,
	ReaderRead, ReaderCreate, CardManage, LoanCreate, LoanReturn, FineCollect,
	ReportView, SettingRead, SettingUpdate, UserManage, RoleManage,
}

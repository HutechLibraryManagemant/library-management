# Quản lý Thư viện

Đồ án môn Công nghệ phần mềm: hệ thống quản lý thư viện với backend Go (Gin + GORM + PostgreSQL) và frontend Vue 3 + shadcn-vue. Khu độc giả (`/`) và khu quản trị (`/admin`) dùng chung một source Vue. Phân quyền theo RBAC (tài khoản → vai trò → quyền): Go chặn từng API bằng mã quyền, Vue dùng cùng mã quyền để ẩn/hiện route và menu.

- Thiết kế chi tiết: [docs/DESIGN.md](docs/DESIGN.md) — yêu cầu, use case, kiến trúc, phân quyền RBAC, API, ERD, sơ đồ màn hình, xử lý mượn/trả, test case, kế hoạch sprint.
- Trạng thái: đang ở giai đoạn thiết kế, chưa có mã nguồn.

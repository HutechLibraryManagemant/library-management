# Quản lý Thư viện

Đồ án môn Công nghệ phần mềm: hệ thống quản lý thư viện với backend Go (Gin + GORM + PostgreSQL) và frontend Vue 3 + shadcn-vue. Khu độc giả (`/`) và khu quản trị (`/admin`) dùng chung một source Vue. Phân quyền theo RBAC (tài khoản → vai trò → quyền): Go chặn từng API bằng mã quyền, Vue dùng cùng mã quyền để ẩn/hiện route và menu.

Thiết kế chi tiết: [docs/DESIGN.md](docs/DESIGN.md) — yêu cầu, use case, kiến trúc, phân quyền RBAC, API, ERD, sơ đồ màn hình, xử lý mượn/trả, test case, kế hoạch sprint.

## Trạng thái

Đã xong khung Sprint 1:

- Migration 18 bảng, seed 3 vai trò, 16 quyền và tham số quy định; server tự migrate khi khởi động.
- Đăng nhập/đăng xuất bằng JWT trong cookie `httpOnly`; `GET /api/v1/auth/me` trả vai trò và mã quyền.
- `AuthJWT` nạp quyền từ CSDL (có cache), `RequirePermission` gắn trên từng route trong `/me` và `/admin`.
- Vue: hai layout, route guard và sidebar lọc theo quyền, trang đăng nhập, Dashboard hiện quyền của tài khoản.

Các API nghiệp vụ đã khai báo route + quyền nhưng còn trả `501 NOT_IMPLEMENTED`; các màn hình tương ứng là trang giữ chỗ ghi sprint sẽ làm.

## Chạy trên máy

Cần Go 1.25+, Node 22+, Docker.

```bash
cp .env.example .env
```

```bash
make setup
```

```bash
make db
```

Mở hai terminal:

```bash
make api
```

```bash
make web
```

Vào http://localhost:5173 và đăng nhập bằng `ADMIN_EMAIL` / `ADMIN_PASSWORD` trong `.env` (mặc định `admin@thuvien.local` / `Admin@123456`). Tài khoản admin chỉ được tạo ở lần chạy đầu, khi CSDL chưa có admin.

Các lệnh khác: `make test` (test Go + Vue), `make build` (một file `api/bin/server` chứa cả giao diện), `make docker` (chạy toàn bộ bằng Docker Compose ở http://localhost:8080).

## Cấu trúc

```text
api/                     Go
├── cmd/server/          điểm chạy: migrate, tạo admin, mở HTTP
├── internal/
│   ├── domain/perm/     danh sách mã quyền (khớp seed SQL)
│   ├── middleware/      AuthJWT, RequirePermission
│   ├── router/          bảng route + mã quyền
│   ├── service/         quy định nghiệp vụ, nạp quyền
│   └── …                config, database, auth, repository, handler
├── migrations/          000001_init, 000002_rbac, 000003_seed_settings
└── web/                 nhúng web/dist khi build
web/                     Vue 3 + Vite + shadcn-vue
├── src/router/          user/admin/public routes, guard theo quyền
├── src/layouts/         UserLayout, AdminLayout (sidebar), AuthLayout
├── src/stores/auth.ts   user, roles, permissions, can()
└── src/pages/           trang đăng nhập, Dashboard, trang giữ chỗ
docs/DESIGN.md           tài liệu thiết kế
```

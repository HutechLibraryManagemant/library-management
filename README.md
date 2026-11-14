# Quản lý Thư viện

Đồ án môn Công nghệ phần mềm: hệ thống quản lý thư viện với backend Go (Gin + GORM + PostgreSQL) và frontend Vue 3 + shadcn-vue. Khu độc giả (`/`) và khu quản trị (`/admin`) dùng chung một source Vue. Phân quyền theo RBAC (tài khoản → vai trò → quyền): Go chặn từng API bằng mã quyền, Vue dùng cùng mã quyền để ẩn/hiện route và menu.

Thiết kế chi tiết: [docs/DESIGN.md](docs/DESIGN.md) — yêu cầu, use case, kiến trúc, phân quyền RBAC, API, ERD, sơ đồ màn hình, xử lý mượn/trả, test case, kế hoạch sprint.

## Trạng thái

Đã làm đủ 15 yêu cầu chức năng trong thiết kế (YC01–YC15):

| Khu | Chức năng |
| --- | --- |
| Độc giả | Tra cứu sách (tên, tác giả, thể loại, ISBN), chi tiết sách, đặt giữ sách đang hết, xem thẻ, sách đang mượn, lịch sử, tiền phạt, gia hạn online, đổi mật khẩu |
| Thủ thư | Danh mục (thể loại, tác giả, NXB), đầu sách và tiếp nhận cuốn sách (mã vạch tự sinh), lập/gia hạn/khóa thẻ, cho mượn, nhận trả (trễ, hư, mất), thu tiền phạt, theo dõi đặt giữ, báo cáo |
| Quản trị viên | Quy định QĐ1–QĐ8, tài khoản nhân viên (mật khẩu tạm, khóa, đặt lại), vai trò và quyền (RBAC) |

Mọi quy định nghiệp vụ được kiểm ở server trong transaction; giao diện chỉ báo sớm. Tài khoản mới (độc giả, nhân viên) nhận mật khẩu tạm và phải đổi ở lần đăng nhập đầu.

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

Các lệnh khác: `make test` (test Go, gồm test tích hợp trên database `library_test` do `make db` tạo, và test Vue), `make build` (một file `api/bin/server` chứa cả giao diện), `make docker` (chạy toàn bộ bằng Docker Compose ở http://localhost:8080).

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
├── migrations/          000001_init, 000002_rbac, 000003_seed_settings, 000004_reservations
└── web/                 nhúng web/dist khi build
web/                     Vue 3 + Vite + shadcn-vue
├── src/router/          user/admin/public routes, guard theo quyền
├── src/layouts/         UserLayout, AdminLayout (sidebar), AuthLayout
├── src/stores/auth.ts   user, roles, permissions, can()
└── src/pages/           user/ (tra cứu, tài khoản), admin/ (13 màn hình quản trị), auth/
docs/DESIGN.md           tài liệu thiết kế
```

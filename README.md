# Quản lý Thư viện

Đồ án môn Công nghệ phần mềm: hệ thống quản lý thư viện với backend Go (Gin + GORM + PostgreSQL) và frontend Vben Admin 5 (Vue 3 + Ant Design Vue). Khu độc giả (`/`) và khu quản trị (`/admin`) dùng chung một app Vben. Phân quyền theo RBAC (tài khoản → vai trò → quyền): Go chặn từng API bằng mã quyền, giao diện dùng cùng mã quyền để lọc route và menu. Quy ước viết giao diện: [CLAUDE.md](CLAUDE.md).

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

Cần Go 1.25+, Node 22.18+, pnpm 11+ (`corepack enable`), Docker.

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

Các lệnh khác: `make test` (test Go, gồm test tích hợp trên database `library_test` do `make db` tạo, và test giao diện), `make build` (một file `api/bin/server` chứa cả giao diện), `make docker` (chạy toàn bộ bằng Docker Compose ở http://localhost:8080).

## Triển khai lên server

Server chỉ cần Docker và Docker Compose. Giao diện và API chạy chung một container, cùng một cổng; PostgreSQL chạy ở container riêng, không mở cổng ra ngoài.

1. Chép mã nguồn lên server (không kèm `node_modules`, `.git`, `.env`), ví dụ vào `/opt/library`.
2. Tạo file `/opt/library/.env` (quyền 600) với các biến ghi ở đầu [docker-compose.prod.yml](docker-compose.prod.yml): `POSTGRES_PASSWORD`, `JWT_SECRET`, `ADMIN_EMAIL`, `ADMIN_PASSWORD`, `APP_PORT`. Mật khẩu và khóa sinh bằng `openssl rand -hex 32`.
3. Build và chạy:

```bash
cd /opt/library && docker compose -f docker-compose.prod.yml up -d --build
```

Cập nhật bản mới: chép lại mã nguồn rồi chạy lại lệnh trên; dữ liệu nằm trong volume `db-data` nên không mất. Xem log: `docker compose -f docker-compose.prod.yml logs -f app`.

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
└── web/                 nhúng bản build giao diện khi build
web/                     monorepo Vben Admin 5 (pnpm), lõi Vben ở packages/ và internal/
└── apps/web-antd/src/    code của dự án
    ├── router/          route lõi, khu độc giả, trang quản trị (meta.authority = mã quyền), guard
    ├── layouts/         basic (khung quản trị Vben), reader (khu độc giả), auth (đăng nhập)
    ├── store/auth.ts    đăng nhập bằng cookie, nạp mã quyền, can()
    ├── api/             gọi API Go
    └── views/           reader/ (tra cứu, chi tiết sách, tài khoản), admin/ (13 màn hình), _core/ (đăng nhập, 403, 404)
docs/DESIGN.md           tài liệu thiết kế
```

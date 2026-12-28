# Quản lý Thư viện

Đồ án môn Công nghệ phần mềm: hệ thống quản lý thư viện với backend Go (Gin + GORM + PostgreSQL) và frontend Vben Admin 5 (Vue 3 + Ant Design Vue). Khu độc giả (`/`) và khu quản trị (`/admin`) dùng chung một app Vben. Phân quyền theo RBAC (tài khoản → vai trò → quyền): Go chặn từng API bằng mã quyền, giao diện dùng cùng mã quyền để lọc route và menu. Quy ước viết giao diện: [CLAUDE.md](CLAUDE.md).

Thiết kế chi tiết: [docs/DESIGN.md](docs/DESIGN.md) — yêu cầu, use case, kiến trúc, phân quyền RBAC, API, ERD, sơ đồ màn hình, xử lý mượn/trả, test case, kế hoạch sprint.

## Trạng thái

Đã làm đủ 17 yêu cầu chức năng trong thiết kế (YC01–YC17):

| Khu | Chức năng |
| --- | --- |
| Độc giả | Tự đăng ký trên web (thẻ cấp ngay), tra cứu sách (tên, tác giả, thể loại, ISBN), chi tiết sách, đặt giữ sách đang hết, xem thẻ, sách đang mượn, lịch sử, tiền phạt, gia hạn online, đổi mật khẩu |
| Thủ thư | Danh mục (thể loại, tác giả, NXB), đầu sách và tiếp nhận cuốn sách (mã vạch tự sinh), lập/gia hạn/khóa thẻ, cho mượn (thu phí mượn qua mã QR VNPay), nhận trả (trễ, hư, mất), thu tiền phạt, theo dõi đặt giữ, báo cáo |
| Quản trị viên | Quy định QĐ1–QĐ9, tài khoản nhân viên (mật khẩu tạm, khóa, đặt lại), vai trò và quyền (RBAC) |

Mọi quy định nghiệp vụ được kiểm ở server trong transaction; giao diện chỉ báo sớm. Tài khoản do thư viện tạo (lập thẻ tại quầy, nhân viên) nhận mật khẩu tạm và phải đổi ở lần đăng nhập đầu; độc giả tự đăng ký thì tự đặt mật khẩu.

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

### Thu phí mượn qua VNPay

Mỗi cuốn mượn thu phí `borrow_fee` (mặc định 5.000 đ, sửa ở trang Quy định; đặt 0 để tắt). Khi có phí, lập phiếu mượn sẽ ra mã QR, độc giả quét và trả trên trang VNPay; VNPay báo thành công thì màn hình quầy tự hiện phiếu mượn.

**Demo không cần tài khoản VNPay:** đặt `VNPAY_MOCK=true` (`.env.example` và `docker-compose.prod.yml` đã bật sẵn). Mã QR mở trang VNPay giả lập của chính hệ thống, bấm Thanh toán hoặc Hủy giao dịch để thử; không có tiền thật. Muốn quét bằng điện thoại thì `PUBLIC_URL` phải là địa chỉ điện thoại mở được. Khi đã điền mã VNPay thì cổng giả lập tự tắt.

**Dùng cổng sandbox của VNPay:**

1. Đăng ký tài khoản test tại https://sandbox.vnpayment.vn/devreg/. VNPay gửi email có mã website (`vnp_TmnCode`) và chuỗi bí mật (`vnp_HashSecret`).
2. Điền vào `.env`: `VNPAY_TMN_CODE`, `VNPAY_HASH_SECRET`, và `PUBLIC_URL` là địa chỉ mở web (máy cá nhân: `http://localhost:5173`).
3. Trên server, khai báo IPN URL `<PUBLIC_URL>/api/v1/payments/vnpay/ipn` ở trang quản lý merchant sandbox. Chạy trên máy cá nhân thì VNPay không gọi IPN tới được; khi đó kết quả được nhận lúc VNPay chuyển trình duyệt về `/api/v1/payments/vnpay/return`, nên bấm "Mở trang thanh toán" ngay trên máy đó thay vì quét QR bằng điện thoại.

Thẻ test của sandbox: ngân hàng NCB, số thẻ `9704198526191432198`, tên `NGUYEN VAN A`, ngày phát hành `07/15`, OTP `123456`.

Các lệnh khác: `make test` (test Go, gồm test tích hợp trên database `library_test` do `make db` tạo, và test giao diện), `make build` (một file `api/bin/server` chứa cả giao diện), `make docker` (chạy toàn bộ bằng Docker Compose ở http://localhost:8080).

## Triển khai lên server

Server chỉ cần Docker và Docker Compose. Giao diện và API chạy chung một container, cùng một cổng; PostgreSQL chạy ở container riêng, không mở cổng ra ngoài.

1. Chép mã nguồn lên server (không kèm `node_modules`, `.git`, `.env`), ví dụ vào `/opt/library`.
2. Tạo file `/opt/library/.env` (quyền 600) với các biến ghi ở đầu [docker-compose.prod.yml](docker-compose.prod.yml): `POSTGRES_PASSWORD`, `JWT_SECRET`, `ADMIN_EMAIL`, `ADMIN_PASSWORD`, `APP_PORT`. Mật khẩu và khóa sinh bằng `openssl rand -hex 32`.
3. Build và chạy:

```bash
cd /opt/library && docker compose -f docker-compose.prod.yml up -d --build
```

Đổ dữ liệu mẫu (thể loại, ~30 đầu sách, độc giả, phiếu mượn, đặt giữ) qua API, chỉ chạy khi thư viện chưa có sách; mật khẩu tạm của tài khoản mẫu ghi vào `demo-accounts.txt` (quyền 600). Đã đổi mật khẩu admin thì thêm `--ask-password`:

```bash
cd /opt/library && python3 scripts/seed-demo.py --ask-password
```

Cập nhật bản mới: chép lại mã nguồn rồi chạy lại lệnh build; dữ liệu nằm trong volume `db-data` nên không mất. Xem log: `docker compose -f docker-compose.prod.yml logs -f app`.

### CI/CD

Workflow [.github/workflows/ci-cd.yml](.github/workflows/ci-cd.yml) chạy trên self-hosted runner `library-server` đặt ngay trên máy deploy:

- **Pull request vào `develop`/`main` và push lên hai nhánh này:** test API Go (test tích hợp dùng PostgreSQL tạm trong container) và test giao diện (`vue-tsc`, `vitest`).
- **Push lên `main`:** test qua thì chép mã sang `/opt/library` (giữ nguyên `.env`, `demo-accounts.txt`), chạy `docker compose -f docker-compose.prod.yml up -d --build --wait`, gọi `/api/v1/health` để kiểm tra.

Runner chạy bằng user `github-runner` (thuộc nhóm `docker`, sở hữu `/opt/library`), cài tại `/home/github-runner/actions-runner`, bật bằng systemd:

```bash
systemctl status actions.runner.HutechLibraryManagemant-library-management.library-server
```

Cài lại runner trên máy khác: tạo user, tải runner từ [actions/runner](https://github.com/actions/runner/releases), lấy token ở *Settings → Actions → Runners → New self-hosted runner* rồi chạy `./config.sh --url https://github.com/HutechLibraryManagemant/library-management --token <token> --name library-server --labels library-server` và `sudo ./svc.sh install github-runner && sudo ./svc.sh start`.

### Quy trình làm việc với Git

- **Nhánh:** `main` là bản chạy trên server, chỉ nhận pull request phát hành từ `develop`. `develop` là nhánh tích hợp. Mỗi work item Jira làm trên một nhánh riêng tách từ `develop`, đặt tên `SCRUM-<số>-<mô-tả-không-dấu>`, ví dụ `SCRUM-48-chuan-hoa-repository`.
- **Commit:** theo Conventional Commits, có mã work item: `<loại>(<phạm vi>): SCRUM-<số> <mô tả>`, ví dụ `feat(muon-tra): SCRUM-22 kiểm tra hạn thẻ khi cho mượn`. Loại: `feat`, `fix`, `docs`, `test`, `refactor`, `ci`, `chore`.
- **Pull request vào `develop`:** tiêu đề bắt đầu bằng mã work item, điền mẫu pull request, có ít nhất một người review (CODEOWNERS tự mời), CI xanh rồi mới **Squash and merge**; nhánh tự xóa sau khi merge.
- **Phát hành:** mở pull request từ `develop` vào `main`, merge xong CI/CD tự deploy; gắn tag `vX.Y.Z` trên `main` và tạo GitHub Release có ghi chú tự động.
- **Jira:** kho đã nối với Jira bằng ứng dụng GitHub for Atlassian, nên nhánh, commit, pull request có mã `SCRUM-<số>` hiện ở mục Development của work item.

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

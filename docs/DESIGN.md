# Thiết kế phần mềm Quản lý Thư viện

Cập nhật: 2026-11-14

Hệ thống gồm một REST API viết bằng Go và một SPA Vue 3 + shadcn-vue dùng chung cho độc giả lẫn thủ thư. Độc giả dùng khu `/`, nhân viên dùng khu `/admin`. Phân quyền theo RBAC: tài khoản có vai trò, vai trò có quyền, và backend Go kiểm tra mã quyền ở mọi API. Phạm vi bám đề CNPM Bài 4 BT2 (lập thẻ, mượn, trả, quản lý sách) và Bài 6 (sơ đồ màn hình).

## Mục lục

1. [Phạm vi và tác nhân](#1-phạm-vi-và-tác-nhân)
2. [Yêu cầu](#2-yêu-cầu)
3. [Sơ đồ use case](#3-sơ-đồ-use-case)
4. [Kiến trúc tổng thể](#4-kiến-trúc-tổng-thể)
5. [Phân quyền RBAC](#5-phân-quyền-rbac)
6. [Một source Vue cho admin và user](#6-một-source-vue-cho-admin-và-user)
7. [Backend Go](#7-backend-go)
8. [Thiết kế dữ liệu](#8-thiết-kế-dữ-liệu)
9. [Sơ đồ màn hình và đặc tả](#9-sơ-đồ-màn-hình-và-đặc-tả)
10. [Thiết kế xử lý: mượn và trả sách](#10-thiết-kế-xử-lý-mượn-và-trả-sách)
11. [Kiểm thử](#11-kiểm-thử)
12. [Kế hoạch thực hiện](#12-kế-hoạch-thực-hiện)
13. [Câu hỏi mở](#13-câu-hỏi-mở)

## 1. Phạm vi và tác nhân

Hệ thống phục vụ một thư viện trường với 4 tác nhân; khách chưa đăng nhập chỉ tra cứu được sách. Ba tác nhân đăng nhập ứng với 3 vai trò mặc định; quản trị viên tạo thêm được vai trò mới (mục 5).

| Tác nhân | Vai trò mặc định | Khu giao diện | Làm được gì |
| --- | --- | --- | --- |
| Khách | — | `/` | Tra cứu sách, xem chi tiết và số cuốn còn |
| Độc giả | `reader` | `/`, `/me` | Như khách + xem thẻ, sách đang mượn, lịch sử, tiền phạt; gia hạn mượn online |
| Thủ thư | `librarian` | `/admin` | Tiếp nhận sách, lập/gia hạn thẻ, cho mượn, nhận trả, thu phạt, báo cáo, xem quy định |
| Quản trị viên | `admin` | `/admin` | Như thủ thư + sửa quy định, quản lý tài khoản nhân viên, quản lý vai trò và quyền |

Giả định (đổi được nếu đề nhóm khác):

- Một thư viện, một chi nhánh; không quản lý vị trí kệ sách.
- Mượn và trả làm tại quầy: thủ thư quét số thẻ và mã vạch cuốn sách; độc giả không tự mượn online.
- Lập thẻ đồng thời tạo tài khoản đăng nhập cho độc giả (email + mật khẩu tạm, buộc đổi ở lần đăng nhập đầu) và gán vai trò `reader`.
- CSDL dùng PostgreSQL. Đề CNPM gợi ý MySQL/SQLite nên vẫn đổi được: chỉ thay driver GORM và script migration.
- Ngoài phạm vi: thanh toán online, email nhắc hạn trả (độc giả xem lượt đặt giữ đã về ở trang Tài khoản của tôi), phân quyền theo dữ liệu (ví dụ theo chi nhánh).

## 2. Yêu cầu

Hệ thống có 15 yêu cầu chức năng, 12 ở mức "Phải có"; mọi con số trong quy định lưu ở bảng `settings` để quản trị viên sửa mà không đổi code.

### 2.1. Yêu cầu chức năng

| Mã | Yêu cầu | Tác nhân | Quy định | Ưu tiên |
| --- | --- | --- | --- | --- |
| YC01 | Đăng nhập, đăng xuất, đổi mật khẩu | Mọi tài khoản | — | Phải có |
| YC02 | Lập thẻ độc giả (tạo độc giả + thẻ + tài khoản vai trò `reader`) | Thủ thư | QĐ1 | Phải có |
| YC03 | Gia hạn thẻ, khóa/mở thẻ | Thủ thư | QĐ1 | Phải có |
| YC04 | Tiếp nhận sách: đầu sách, cuốn sách, thể loại, tác giả, NXB | Thủ thư | QĐ2 | Phải có |
| YC05 | Tra cứu sách theo tên, tác giả, thể loại, ISBN | Khách, độc giả, thủ thư | — | Phải có |
| YC06 | Cho mượn sách | Thủ thư | QĐ3 | Phải có |
| YC07 | Nhận trả sách, ghi nhận hư/mất, sinh phiếu phạt | Thủ thư | QĐ4 | Phải có |
| YC08 | Lập phiếu thu tiền phạt | Thủ thư | QĐ5 | Phải có |
| YC09 | Xem thẻ, sách đang mượn, lịch sử, tiền phạt của tôi | Độc giả | — | Phải có |
| YC10 | Thay đổi quy định | Quản trị viên | QĐ6 | Phải có |
| YC11 | Quản lý tài khoản nhân viên (tạo, khóa, đặt lại mật khẩu) | Quản trị viên | — | Phải có |
| YC12 | Gia hạn mượn online | Độc giả | QĐ3 | Nên có |
| YC13 | Báo cáo: lượt mượn theo thể loại, sách trả trễ, độc giả còn nợ | Thủ thư | — | Nên có |
| YC14 | Đặt giữ sách đang được mượn | Độc giả | QĐ8 | Có thể có (đã làm) |
| YC15 | Quản lý vai trò và quyền (RBAC): tạo/sửa/xóa vai trò, chọn quyền cho vai trò, gán vai trò cho tài khoản | Quản trị viên | QĐ7 | Phải có |

### 2.2. Quy định nghiệp vụ

| Mã | Quy định | Mặc định | Khóa trong `settings` |
| --- | --- | --- | --- |
| QĐ1 | Độc giả từ 18 đến 55 tuổi; thẻ có giá trị 6 tháng kể từ ngày lập hoặc gia hạn | 18 · 55 · 6 tháng | `reader_min_age`, `reader_max_age`, `card_valid_months` |
| QĐ2 | Chỉ nhận sách xuất bản trong vòng 8 năm | 8 năm | `max_book_age_years` |
| QĐ3 | Chỉ cho mượn khi thẻ còn hạn và không bị khóa, không có sách quá hạn chưa trả, tổng sách đang mượn không quá 5, cuốn sách đang sẵn sàng. Hạn trả 14 ngày; gia hạn tối đa 1 lần, mỗi lần 7 ngày, chỉ khi chưa quá hạn | 5 cuốn · 14 ngày · 1 lần · 7 ngày | `max_loans`, `loan_days`, `max_renewals`, `renew_days` |
| QĐ4 | Trả trễ phạt theo ngày mỗi cuốn; mất sách phạt bằng giá sách; hư sách do thủ thư nhập mức phạt | 1.000 đ/ngày | `fine_per_day` |
| QĐ5 | Số tiền thu không vượt quá số tiền độc giả đang nợ | — | — |
| QĐ6 | Quản trị viên được thay đổi các giá trị của QĐ1–QĐ4 và QĐ8 | — | — |
| QĐ7 | Quyền của tài khoản = hợp các quyền của mọi vai trò được gán. Vai trò hệ thống (`admin`, `librarian`, `reader`) không xóa được; vai trò `admin` luôn giữ đủ mọi quyền; luôn còn ít nhất 1 tài khoản đang hoạt động có vai trò `admin` | — | — |
| QĐ8 | Chỉ đặt giữ được đầu sách không còn cuốn sẵn sàng, chưa đang mượn và chưa đặt; mỗi độc giả tối đa 3 lượt đặt đang mở. Cuốn trả về được giữ cho người chờ lâu nhất trong 3 ngày; quá hạn thì chuyển cho người kế tiếp. Sách đang có người chờ thì không gia hạn được | 3 lượt · 3 ngày | `max_reservations`, `hold_days` |

### 2.3. Yêu cầu phi chức năng

- **Bảo mật:** mật khẩu băm bcrypt; JWT nằm trong cookie `httpOnly`, `SameSite=Lax`, hết hạn sau 8 giờ, chỉ chứa user id. Backend kiểm tra mã quyền ở mọi API `/me/*` và `/admin/*`; quyền nạp từ CSDL nên thu hồi quyền có hiệu lực ngay ở request kế tiếp, không chờ token hết hạn.
- **Toàn vẹn:** mượn và trả chạy trong một transaction, khóa dòng cuốn sách (`SELECT … FOR UPDATE`) để hai quầy không cho mượn cùng một cuốn.
- **Giao diện:** tiếng Việt; khu quản trị tối ưu cho desktop, khu độc giả dùng được trên điện thoại; có chế độ tối của shadcn-vue.
- **Bảo trì:** chia lớp handler → service → repository; quy định nằm ở service nên test được bằng `go test` mà không cần giao diện. Code chỉ kiểm mã quyền, không kiểm tên vai trò, nên thêm vai trò mới không phải sửa code.

## 3. Sơ đồ use case

Độc giả tự phục vụ ở khu `/`; mọi nghiệp vụ mượn trả do thủ thư làm ở `/admin`.

```mermaid
flowchart LR
    Guest["Khách"]
    Reader["Độc giả"]
    Librarian["Thủ thư"]
    Admin["Quản trị viên"]

    subgraph UserArea["Khu độc giả ( / )"]
        UC1(["Tra cứu sách"])
        UC2(["Xem thẻ thư viện"])
        UC3(["Xem sách đang mượn, lịch sử"])
        UC4(["Gia hạn mượn online"])
        UC5(["Xem tiền phạt"])
        UC15(["Đặt giữ sách đang hết"])
    end

    subgraph AdminArea["Khu quản trị ( /admin )"]
        UC6(["Lập, gia hạn thẻ độc giả"])
        UC7(["Tiếp nhận sách"])
        UC8(["Cho mượn sách"])
        UC9(["Nhận trả sách"])
        UC10(["Lập phiếu thu tiền phạt"])
        UC11(["Lập báo cáo"])
        UC12(["Thay đổi quy định"])
        UC13(["Quản lý tài khoản nhân viên"])
        UC14(["Quản lý vai trò và quyền"])
    end

    Reader -. kế thừa .-> Guest
    Admin -. kế thừa .-> Librarian
    Guest --- UC1
    Reader --- UC2 & UC3 & UC4 & UC5 & UC15
    Librarian --- UC6 & UC7 & UC8 & UC9 & UC10 & UC11
    Admin --- UC12 & UC13 & UC14
```

Mọi use case trừ "Tra cứu sách" đều «include» Đăng nhập. Độc giả làm được việc của khách; quản trị viên làm được việc của thủ thư. Sơ đồ vẽ theo 3 vai trò mặc định; vai trò quản trị viên tạo thêm sẽ làm được tập con use case tương ứng với quyền được chọn.

## 4. Kiến trúc tổng thể

Kiến trúc client–server 3 lớp (CNPM Bài 4): trình duyệt chạy SPA, Go xử lý nghiệp vụ, PostgreSQL lưu dữ liệu. Hai khu giao diện chung một source Vue; quyền được chặn ở middleware Go.

```mermaid
flowchart TB
    subgraph Browser["Trình duyệt · 1 SPA Vue 3 + shadcn-vue (web/)"]
        UA["Khu độc giả<br/>/ · /books/:id · /me/*<br/>UserLayout"]
        AA["Khu quản trị<br/>/admin/* (lazy-load)<br/>AdminLayout · meta.permission"]
        Core["Lõi dùng chung<br/>router guard · Pinia auth + can() · API client · components/ui · types"]
        UA --- Core
        AA --- Core
    end

    subgraph Api["Go API server · Gin (api/)"]
        MW["Middleware<br/>AuthJWT nạp quyền · RequirePermission"] --> H["Handler<br/>bind + validate DTO"]
        H --> S["Service<br/>kiểm tra QĐ1–QĐ7 · transaction"]
        S --> R["Repository<br/>GORM, không chứa nghiệp vụ"]
    end

    DB[("PostgreSQL<br/>19 bảng · migrations .sql")]

    Core -- "HTTPS · JSON /api/v1 · cookie JWT httpOnly" --> MW
    R -- "GORM · SELECT … FOR UPDATE" --> DB
```

Khi triển khai, Go nhúng thư mục `web/dist` bằng `embed` và phục vụ SPA cùng origin với API, nên cookie hoạt động mà không cần cấu hình CORS. Khi phát triển, Vite proxy `/api` sang `localhost:8080`.

| Tầng | Công nghệ | Dùng để |
| --- | --- | --- |
| Giao diện | Vue 3 + TypeScript + Vite | SPA, tách chunk theo route |
| UI kit | shadcn-vue + Tailwind CSS | Component copy vào `components/ui`, sửa được |
| Bảng dữ liệu | TanStack Table (`@tanstack/vue-table`) | DataTable của shadcn-vue: lọc, sắp xếp, phân trang |
| Form | vee-validate + zod | Form của shadcn-vue, validate phía client |
| State | Pinia | Lưu người dùng đăng nhập, vai trò và tập quyền |
| Router | Vue Router 4 | Hai layout, `meta.permission`, route guard |
| HTTP client | axios (`withCredentials`) | Gọi API, bắt 401/403 |
| API | Go + Gin | Router, middleware, bind và validate JSON |
| ORM | GORM + driver Postgres | Truy vấn, transaction, khóa dòng |
| Migration | golang-migrate | File `.sql` up/down — cũng là script CSDL để nộp; seed vai trò và quyền |
| Xác thực | golang-jwt v5 + bcrypt | Ký token, băm mật khẩu |
| CSDL | PostgreSQL | Partial unique index cho ràng buộc mượn |
| Chạy local | Docker Compose | Postgres + API bằng một lệnh |

## 5. Phân quyền RBAC

Quyền gắn vào vai trò chứ không gắn thẳng vào tài khoản: tài khoản → vai trò → quyền, đều là quan hệ nhiều-nhiều. Cả Go lẫn Vue chỉ hỏi "tài khoản này có mã quyền `loan:create` không", không bao giờ hỏi "có phải `librarian` không". Nhờ vậy quản trị viên tạo được vai trò mới, ví dụ thu ngân, mà không phải sửa code.

```mermaid
flowchart LR
    U["Tài khoản<br/>users"] -- "n–n · user_roles" --> R["Vai trò<br/>roles"]
    R -- "n–n · role_permissions" --> P["Quyền<br/>permissions"]
    P -. "chặn API" .-> API["Go · RequirePermission(code)"]
    P -. "ẩn/hiện giao diện" .-> UI["Vue · can(code), meta.permission"]
```

### 5.1. Danh mục quyền và vai trò mặc định

Mã quyền viết theo dạng `tài-nguyên:hành-động`, khai báo một lần trong `api/internal/domain/perm/perm.go` và được migration seed vào bảng `permissions`. Giao diện không tạo hay xóa quyền, chỉ chọn quyền cho vai trò.

| Module | Mã quyền | Cho phép | `reader` | `librarian` | `admin` |
| --- | --- | --- | --- | --- | --- |
| Cá nhân | `self:read` | Xem thẻ, sách đang mượn, lịch sử, tiền phạt của chính mình | ✓ | | |
| Cá nhân | `self:renew` | Gia hạn mượn online | ✓ | | |
| Cá nhân | `self:reserve` | Đặt giữ sách đang hết, hủy đặt giữ | ✓ | | |
| Khu quản trị | `admin:access` | Vào khu `/admin`, xem Dashboard | | ✓ | ✓ |
| Sách | `book:manage` | Thêm, sửa, xóa đầu sách và cuốn sách | | ✓ | ✓ |
| Sách | `catalog:manage` | Quản lý thể loại, tác giả, NXB | | ✓ | ✓ |
| Độc giả | `reader:read` | Xem danh sách và hồ sơ độc giả | | ✓ | ✓ |
| Độc giả | `reader:create` | Lập thẻ độc giả | | ✓ | ✓ |
| Độc giả | `card:manage` | Gia hạn, khóa/mở thẻ | | ✓ | ✓ |
| Mượn trả | `loan:create` | Cho mượn sách | | ✓ | ✓ |
| Mượn trả | `loan:return` | Nhận trả sách, lập phiếu phạt | | ✓ | ✓ |
| Phạt | `fine:collect` | Lập phiếu thu tiền phạt | | ✓ | ✓ |
| Báo cáo | `report:view` | Xem báo cáo | | ✓ | ✓ |
| Quy định | `setting:read` | Xem quy định | | ✓ | ✓ |
| Quy định | `setting:update` | Sửa quy định | | | ✓ |
| Hệ thống | `user:manage` | Tạo, khóa, đặt lại mật khẩu tài khoản nhân viên | | | ✓ |
| Hệ thống | `role:manage` | Tạo/sửa/xóa vai trò, chọn quyền, gán vai trò cho tài khoản | | | ✓ |

Đọc danh sách thể loại/tác giả/NXB chỉ cần `admin:access` (form đầu sách dùng); thêm, sửa cần `catalog:manage`.

Ví dụ vai trò tự tạo: `cashier` (thu ngân) chỉ có `admin:access`, `reader:read`, `fine:collect` — vào được khu quản trị nhưng sidebar chỉ hiện mục Thu tiền phạt.

### 5.2. Quy tắc

- **Quyền hiệu lực** của tài khoản = hợp quyền của mọi vai trò được gán (QĐ7). Một người vừa là thủ thư vừa là độc giả thì gán cả hai vai trò.
- **Vai trò hệ thống** (`is_system = true`): `admin`, `librarian`, `reader` không xóa được. Quyền của `librarian` và `reader` sửa được; quyền của `admin` bị khóa, luôn đủ mọi quyền — tránh tự khóa mình ra ngoài.
- **Admin cuối cùng:** không cho gỡ vai trò `admin` hoặc khóa tài khoản nếu đó là tài khoản `admin` đang hoạt động cuối cùng → `LAST_ADMIN`.
- **Không tạo/sửa tài khoản quyền cao hơn mình:** tạo nhân viên (kể cả với vai trò mặc định `librarian`), đổi tên, khóa/mở, đặt lại mật khẩu, gán vai trò chỉ làm được khi mọi quyền của tài khoản đó (và của các vai trò sẽ gán) mình cũng có → `STAFF_OUTRANKS`. Tạo tài khoản và đặt lại mật khẩu đều trả mật khẩu tạm cho người thao tác, nên thiếu quy tắc này thì người chỉ có `user:manage` chiếm được tài khoản admin hoặc tự tạo tài khoản thủ thư để dùng.
- **Không cấp quyền mình không có:** tạo/sửa vai trò chỉ được chọn quyền mình đang có, và không sửa được vai trò đang có quyền mình không có → `ROLE_OUTRANKS`. Nhờ vậy `role:manage` không tự nâng mình thành admin (thêm quyền vào một vai trò rồi gán cho mình).
- **Xóa vai trò** chỉ khi không còn tài khoản nào giữ vai trò đó → `ROLE_IN_USE`.
- **Quyền mới:** migration nào thêm mã quyền cũng đồng thời gán quyền đó cho `admin`.
- **RBAC không thay kiểm tra sở hữu:** các API `/me/*` luôn lọc theo user id lấy từ token; có `self:read` cũng chỉ đọc được dữ liệu của chính mình.

### 5.3. Nạp và kiểm tra quyền

1. Đăng nhập: server ký JWT chỉ chứa `sub` = user id và `exp`, đặt vào cookie.
2. Mỗi request: middleware `AuthJWT` đọc cookie, rồi gọi `PermissionService.ForUser(userID)` để lấy tập mã quyền. Kết quả được cache trong bộ nhớ theo user id; cache bị xóa khi sửa quyền của vai trò, gán/gỡ vai trò hay khóa tài khoản. Tài khoản bị khóa → 401.
3. Route cần quyền gắn `RequirePermission("loan:create")`; thiếu quyền → 403 `FORBIDDEN`.
4. `GET /auth/me` trả `user`, `roles`, `permissions` để Vue dựng menu và chặn route.

```sql
-- tập quyền hiệu lực của một tài khoản
SELECT DISTINCT p.code
FROM user_roles ur
JOIN role_permissions rp ON rp.role_id = ur.role_id
JOIN permissions p ON p.id = rp.permission_id
WHERE ur.user_id = $1;
```

## 6. Một source Vue cho admin và user

Một project Vite, một `package.json`, một lần build. Hai khu chỉ khác nhau ở layout và `meta.permission` của route; component, API client và kiểu dữ liệu dùng chung. Trang quản trị được lazy-load nên độc giả không tải code `/admin`, nhưng đó chỉ là tối ưu: quyền thật do backend kiểm tra.

```text
web/
├── components.json            # cấu hình shadcn-vue
├── vite.config.ts             # alias @, proxy /api → :8080
└── src/
    ├── main.ts
    ├── App.vue                # chỉ có <RouterView />
    ├── router/
    │   ├── index.ts           # createRouter + route guard
    │   ├── public.routes.ts   # /login, /403, 404
    │   ├── user.routes.ts     # khu độc giả: /, /books, /me/*
    │   └── admin.routes.ts    # khu quản trị: /admin/* (lazy)
    ├── layouts/
    │   ├── UserLayout.vue     # header + ô tìm sách + footer
    │   ├── AdminLayout.vue    # Sidebar (lọc theo quyền) + topbar + breadcrumb
    │   └── AuthLayout.vue     # khung trang đăng nhập
    ├── pages/
    │   ├── auth/LoginPage.vue
    │   ├── user/              # HomePage, BookDetailPage, MyCardPage, MyLoansPage, MyFinesPage
    │   └── admin/             # DashboardPage, books/, readers/, loans/, payments/, reports/, settings/, staff/, roles/
    ├── components/
    │   ├── ui/                # sinh bằng `npx shadcn-vue@latest add …`
    │   └── shared/            # DataTable, BookCard, StatusBadge, ConfirmDialog, PageHeader, Can
    ├── stores/auth.ts         # Pinia: user, roles, permissions, fetchMe(), can()
    ├── composables/usePermission.ts   # can(code) cho template
    ├── api/                   # http.ts (axios) + books.ts, readers.ts, loans.ts, roles.ts, …
    ├── types/                 # Permission, Book, Reader, Loan… khớp DTO của Go
    └── lib/utils.ts           # cn() của shadcn
```

Store giữ tập quyền lấy từ `/auth/me`:

```ts
// src/stores/auth.ts
export const useAuthStore = defineStore('auth', {
  state: () => ({ user: null as User | null, permissions: new Set<Permission>(), loaded: false }),
  actions: {
    async fetchMe() {
      try {
        const { data } = await http.get<MeResponse>('/auth/me') // { user, roles, permissions }
        this.user = data.user
        this.permissions = new Set(data.permissions)
      } catch {
        this.user = null
        this.permissions = new Set()
      }
      this.loaded = true
    },
    can(code: Permission) {
      return this.permissions.has(code)
    },
  },
})
```

Mỗi route khai báo đúng một mã quyền; route cha `/admin` cần `admin:access`, route con cần thêm quyền riêng:

```ts
// src/router/admin.routes.ts
import type { RouteRecordRaw } from 'vue-router'

export const adminRoutes: RouteRecordRaw[] = [{
  path: '/admin',
  component: () => import('@/layouts/AdminLayout.vue'),
  meta: { permission: 'admin:access' },
  children: [
    { path: '', name: 'admin.dashboard', component: () => import('@/pages/admin/DashboardPage.vue') },
    { path: 'readers/new', name: 'admin.readers.new', meta: { permission: 'reader:create' },
      component: () => import('@/pages/admin/readers/CreateCardPage.vue') },
    { path: 'loans/borrow', name: 'admin.borrow', meta: { permission: 'loan:create' },
      component: () => import('@/pages/admin/loans/BorrowPage.vue') },
    { path: 'loans/return', name: 'admin.return', meta: { permission: 'loan:return' },
      component: () => import('@/pages/admin/loans/ReturnPage.vue') },
    { path: 'settings', name: 'admin.settings', meta: { permission: 'setting:read' },
      component: () => import('@/pages/admin/settings/SettingsPage.vue') },
    { path: 'roles', name: 'admin.roles', meta: { permission: 'role:manage' },
      component: () => import('@/pages/admin/roles/RolesPage.vue') },
  ],
}]
```

Route guard kiểm tra đăng nhập rồi kiểm tra quyền ở mọi cấp route khớp:

```ts
// src/types/router.d.ts
import 'vue-router'
import type { Permission } from './auth' // 'self:read' | 'admin:access' | 'loan:create' | … khớp perm.go

declare module 'vue-router' {
  interface RouteMeta { permission?: Permission; requiresAuth?: boolean }
}

// src/router/index.ts
router.beforeEach(async (to) => {
  const auth = useAuthStore()
  if (!auth.loaded) await auth.fetchMe() // GET /api/v1/auth/me; 401 → user = null

  const needsLogin = to.matched.some(r => r.meta.requiresAuth || r.meta.permission)
  if (needsLogin && !auth.user) return { name: 'login', query: { redirect: to.fullPath } }

  const allowed = to.matched.every(r => !r.meta.permission || auth.can(r.meta.permission))
  if (!allowed) return { name: 'forbidden' }
})
```

Quy tắc dùng chung giữa hai khu:

- **Sau đăng nhập:** đi tới `redirect` nếu có; nếu không, có `admin:access` → `/admin`, còn lại → `/`.
- **Sidebar quản trị:** một mảng mục menu, mỗi mục có `permission`, lọc bằng `auth.can`. Tài khoản `cashier` ở ví dụ trên chỉ thấy Dashboard và Thu tiền phạt.
- **Nút và trường trong trang:** `v-if="can('setting:update')"` cho nút Lưu ở trang Quy định — thủ thư xem được quy định nhưng không có nút Lưu. Component `<Can code="…">` bọc phần giao diện cần quyền.
- **`api/http.ts`:** axios với `baseURL: '/api/v1'`, `withCredentials: true`. Gặp 401 thì xóa user và về `/login`; 403 thì gọi lại `fetchMe()` (quyền có thể vừa bị thu hồi) rồi về `/403`; 422 hiện toast Sonner với `error.message` từ server.
- **Component shadcn-vue cần thêm:** Button, Input, Form, Select, Combobox, Checkbox, Table, Dialog, AlertDialog, Badge, Card, Tabs, Sidebar, Sonner, Calendar, Popover, Pagination, DropdownMenu.

## 7. Backend Go

API chia nhóm theo trạng thái đăng nhập (công khai, đã đăng nhập), còn từng route trong `/me` và `/admin` gắn mã quyền riêng. Repo là monorepo gồm `api/` (Go), `web/` (Vue) và `docker-compose.yml`.

```text
api/
├── cmd/server/main.go        # đọc config, kết nối DB, dựng router, chạy HTTP
├── internal/
│   ├── config/               # biến môi trường: DATABASE_URL, JWT_SECRET, PORT
│   ├── domain/               # struct thực thể, lỗi nghiệp vụ (ErrCardExpired…)
│   │   └── perm/perm.go      # danh sách mã quyền — nguồn duy nhất cho code và seed
│   ├── repository/           # truy vấn GORM theo từng nhóm bảng
│   ├── service/              # QĐ1–QĐ7: card.go, book.go, loan.go, fine.go, setting.go, role.go, permission.go (cache)
│   ├── handler/              # Gin handler: bind DTO → gọi service → JSON
│   ├── middleware/           # AuthJWT (nạp quyền), RequirePermission, ErrorHandler
│   └── router/router.go      # khai báo route + quyền
├── migrations/               # 000001_init, 000002_rbac (roles, permissions + seed), 000003_seed
├── web/                      # dist của Vue copy vào khi build, nhúng bằng embed
└── Makefile                  # make dev | migrate | test | build
```

Handler không gọi GORM trực tiếp và không chứa quy định; mọi kiểm tra QĐ nằm trong `service` để một chỗ duy nhất quyết định.

```go
// internal/domain/perm/perm.go
package perm

const (
	SelfRead      = "self:read"
	SelfRenew     = "self:renew"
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
```

```go
// internal/middleware/rbac.go
func RequirePermission(code string) gin.HandlerFunc {
	return func(c *gin.Context) {
		u := auth.CurrentUser(c) // AuthJWT đã nạp user id + tập quyền
		if !u.Can(code) {
			c.AbortWithStatusJSON(http.StatusForbidden, apiErr("FORBIDDEN", "Thiếu quyền "+code))
			return
		}
		c.Next()
	}
}
```

```go
// internal/router/router.go
p := mw.RequirePermission

v1 := r.Group("/api/v1")
v1.POST("/auth/login", h.Auth.Login)
v1.GET("/books", h.Book.Search) // công khai
v1.GET("/books/:id", h.Book.Detail)
v1.GET("/categories", h.Category.List)

authed := v1.Group("", mw.AuthJWT(cfg.JWTSecret, permSvc)) // đọc cookie, nạp quyền (có cache)
authed.GET("/auth/me", h.Auth.Me)
authed.POST("/auth/logout", h.Auth.Logout)
authed.PUT("/auth/password", h.Auth.ChangePassword)

me := authed.Group("/me")
me.GET("/card", p(perm.SelfRead), h.Me.Card)
me.GET("/loans", p(perm.SelfRead), h.Me.Loans)
me.POST("/loans/:itemId/renew", p(perm.SelfRenew), h.Me.Renew)
me.GET("/fines", p(perm.SelfRead), h.Me.Fines)

adm := authed.Group("/admin")
adm.GET("/dashboard", p(perm.AdminAccess), h.Dashboard.Stats)
adm.POST("/readers", p(perm.ReaderCreate), h.Reader.CreateWithCard)
adm.POST("/loans", p(perm.LoanCreate), h.Loan.Borrow)
adm.POST("/returns", p(perm.LoanReturn), h.Loan.Return)
adm.GET("/settings", p(perm.SettingRead), h.Setting.Get)
adm.PUT("/settings", p(perm.SettingUpdate), h.Setting.Update)
adm.GET("/roles", p(perm.RoleManage), h.Role.List)
adm.PUT("/roles/:id", p(perm.RoleManage), h.Role.Update)
adm.PUT("/staff/:id/roles", p(perm.RoleManage), h.Staff.AssignRoles)
// … books, copies, categories, payments, reports: xem bảng dưới
```

Danh sách API (tiền tố `/api/v1`):

| Method | Đường dẫn | Quyền cần | Mục đích | YC |
| --- | --- | --- | --- | --- |
| POST | `/auth/login` | Công khai | Kiểm tra email/mật khẩu, set cookie JWT | YC01 |
| POST | `/auth/logout` | Đã đăng nhập | Xóa cookie | YC01 |
| GET | `/auth/me` | Đã đăng nhập | Người dùng + vai trò + danh sách mã quyền | YC01 |
| PUT | `/auth/password` | Đã đăng nhập | Đổi mật khẩu | YC01 |
| GET | `/books?q=&category_id=&page=` | Công khai | Tra cứu, kèm số cuốn sẵn sàng | YC05 |
| GET | `/books/:id` | Công khai | Chi tiết đầu sách | YC05 |
| GET | `/me/card` | `self:read` | Thẻ hiện tại | YC09 |
| GET | `/me/loans?status=active` (hoặc `history`) | `self:read` | Đang mượn / lịch sử | YC09 |
| POST | `/me/loans/:itemId/renew` | `self:renew` | Gia hạn một cuốn | YC12 |
| GET | `/me/fines` | `self:read` | Phiếu phạt, đã trả, còn nợ | YC09 |
| GET, POST | `/me/reservations` | `self:reserve` | Lượt đặt giữ của tôi / đặt giữ một đầu sách | YC14 |
| DELETE | `/me/reservations/:id` | `self:reserve` | Hủy đặt giữ | YC14 |
| GET | `/admin/dashboard` | `admin:access` | Số liệu Dashboard | — |
| GET, POST, PUT, DELETE | `/admin/books`, `/admin/books/:id/copies` | `book:manage` | Tiếp nhận, sửa đầu sách và cuốn sách | YC04 |
| GET | `/admin/categories`, `/admin/authors`, `/admin/publishers` | `admin:access` | Đọc danh mục | YC04 |
| POST, PUT | `/admin/categories`, `/admin/authors`, `/admin/publishers` | `catalog:manage` | Thêm, sửa danh mục | YC04 |
| GET | `/admin/readers`, `/admin/readers/:id` | `reader:read` | Danh sách, hồ sơ độc giả | YC02 |
| POST | `/admin/readers` | `reader:create` | Lập thẻ | YC02 |
| POST | `/admin/readers/:id/card/renew` | `card:manage` | Gia hạn thẻ | YC03 |
| PATCH | `/admin/cards/:id` | `card:manage` | Khóa / mở thẻ | YC03 |
| GET | `/admin/loans/check?card_no=`, `/admin/loans/copy?barcode=` | `loan:create` | Kiểm thẻ và cuốn sách trước khi cho mượn | YC06 |
| POST | `/admin/loans` | `loan:create` | Cho mượn | YC06 |
| GET | `/admin/returns/lookup?barcode=` | `loan:return` | Lượt mượn đang mở + phạt trễ dự tính | YC07 |
| POST | `/admin/returns` | `loan:return` | Nhận trả | YC07 |
| GET | `/admin/reservations?status=` | `loan:create` | Danh sách đặt giữ cho thủ thư | YC14 |
| GET | `/admin/payments/debt?card_no=` | `fine:collect` | Nợ, phiếu phạt, phiếu thu của độc giả | YC08 |
| GET, POST | `/admin/payments` | `fine:collect` | Phiếu thu tiền phạt | YC08 |
| GET | `/admin/reports/:type` | `report:view` | `loans-by-category`, `overdue`, `debtors` | YC13 |
| GET | `/admin/settings` | `setting:read` | Xem quy định | YC10 |
| PUT | `/admin/settings` | `setting:update` | Sửa quy định | YC10 |
| GET, POST, PATCH | `/admin/staff` | `user:manage` | Tài khoản nhân viên | YC11 |
| PUT | `/admin/staff/:id/roles` | `role:manage` | Gán vai trò cho tài khoản | YC15 |
| GET | `/admin/permissions` | `role:manage` | Danh mục quyền, nhóm theo module | YC15 |
| GET, POST | `/admin/roles` | `role:manage` | Danh sách / tạo vai trò | YC15 |
| PUT, DELETE | `/admin/roles/:id` | `role:manage` | Sửa tên + tập quyền / xóa vai trò | YC15 |

Quy ước phản hồi: 400 dữ liệu sai định dạng, 401 chưa đăng nhập hoặc tài khoản bị khóa, 403 thiếu quyền, 404 không tìm thấy, 409 trùng (ISBN, mã vạch, email, mã vai trò), 422 vi phạm quy định.

```json
{ "data": [], "meta": { "page": 1, "page_size": 20, "total": 0 } }

{ "error": { "code": "CARD_EXPIRED", "message": "Thẻ đã hết hạn, vui lòng gia hạn" } }

{ "error": { "code": "FORBIDDEN", "message": "Thiếu quyền loan:create" } }
```

## 8. Thiết kế dữ liệu

Cơ sở dữ liệu có 19 bảng, chia theo 3 loại thực thể của bài PTTKHT: cơ bản (sách, vai trò, quyền), đối tượng ngoài (người, tổ chức) và nghiệp vụ (phiếu, luôn có thời gian). Mọi lượt mượn đi qua `loan_items`, nối cuốn sách với phiếu mượn của độc giả; mọi quyết định quyền đi qua `user_roles` → `role_permissions`.

```mermaid
erDiagram
    categories ||--o{ books : "phân loại"
    publishers ||--o{ books : "xuất bản"
    books ||--o{ book_authors : "có"
    authors ||--o{ book_authors : "viết"
    books ||--o{ book_copies : "có"
    book_copies ||--o{ loan_items : "được mượn trong"
    loans ||--|{ loan_items : "gồm"
    loan_items ||--o{ fines : "phát sinh"
    readers ||--o{ loans : "mượn"
    readers ||--o{ library_cards : "sở hữu"
    readers ||--o{ payments : "nộp"
    readers ||--o{ reservations : "đặt giữ"
    books ||--o{ reservations : "được đặt"
    users ||--o| readers : "là"
    users ||--o{ loans : "lập phiếu"
    users ||--o{ user_roles : "được gán"
    roles ||--o{ user_roles : "gồm"
    roles ||--o{ role_permissions : "có"
    permissions ||--o{ role_permissions : "thuộc"

    categories {
        bigint id PK
        varchar(100) name UK
    }
    publishers {
        bigint id PK
        varchar(150) name
        varchar(255) address
    }
    authors {
        bigint id PK
        varchar(150) name
    }
    books {
        bigint id PK
        varchar(17) isbn UK
        varchar(255) title
        bigint category_id FK
        bigint publisher_id FK
        smallint publish_year
        integer pages
        integer price
        text description
        varchar(500) cover_url
    }
    book_authors {
        bigint book_id PK, FK
        bigint author_id PK, FK
    }
    book_copies {
        bigint id PK
        bigint book_id FK
        varchar(20) barcode UK
        varchar(20) status
        date received_at
    }
    users {
        bigint id PK
        varchar(255) email UK
        varchar(100) password_hash
        varchar(100) full_name
        boolean is_active
        boolean must_change_password
        timestamptz created_at
    }
    roles {
        bigint id PK
        varchar(50) code UK
        varchar(100) name
        varchar(255) description
        boolean is_system
    }
    permissions {
        bigint id PK
        varchar(50) code UK
        varchar(100) name
        varchar(50) module
    }
    user_roles {
        bigint user_id PK, FK
        bigint role_id PK, FK
    }
    role_permissions {
        bigint role_id PK, FK
        bigint permission_id PK, FK
    }
    readers {
        bigint id PK
        bigint user_id FK, UK
        date date_of_birth
        varchar(10) gender
        varchar(15) phone
        varchar(255) address
    }
    library_cards {
        bigint id PK
        varchar(20) card_no UK
        bigint reader_id FK
        bigint issued_by FK
        date issued_at
        date expires_at
        varchar(20) status
    }
    loans {
        bigint id PK
        bigint reader_id FK
        bigint librarian_id FK
        timestamptz borrowed_at
    }
    loan_items {
        bigint id PK
        bigint loan_id FK
        bigint copy_id FK
        date due_date
        smallint renew_count
        timestamptz returned_at
        bigint received_by FK
        varchar(20) return_condition
    }
    fines {
        bigint id PK
        bigint loan_item_id FK
        varchar(20) reason
        integer amount
        bigint created_by FK
        timestamptz created_at
    }
    payments {
        bigint id PK
        bigint reader_id FK
        integer amount
        bigint collected_by FK
        timestamptz created_at
    }
    reservations {
        bigint id PK
        bigint reader_id FK
        bigint book_id FK
        bigint copy_id FK
        varchar(20) status
        timestamptz created_at
        timestamptz ready_at
        date expires_at
    }
    settings {
        varchar(50) key PK
        varchar(100) value
        varchar(255) description
    }
```

`users` (nhân viên) còn là người lập ở `library_cards.issued_by`, `loan_items.received_by`, `fines.created_by`, `payments.collected_by` — không vẽ quan hệ để sơ đồ gọn. `settings` không có khóa ngoại; service đọc khi kiểm tra QĐ.

| Bảng | Nghĩa | Loại | Ràng buộc chính |
| --- | --- | --- | --- |
| `categories` | Thể loại | Cơ bản | name UNIQUE |
| `publishers` | Nhà xuất bản | Đối tượng ngoài | — |
| `authors` | Tác giả | Đối tượng ngoài | — |
| `books` | Đầu sách | Cơ bản | isbn UNIQUE; publish_year theo QĐ2 (kiểm ở service) |
| `book_authors` | Sách – tác giả | Liên kết | Khóa chính kép, giải quan hệ n–n |
| `book_copies` | Cuốn sách | Cơ bản | barcode UNIQUE; status ∈ available, borrowed, reserved, damaged, lost |
| `users` | Tài khoản | Đối tượng ngoài | email UNIQUE; không còn cột role — vai trò nằm ở `user_roles` |
| `roles` | Vai trò | Cơ bản | code UNIQUE; `is_system` chặn xóa (QĐ7) |
| `permissions` | Quyền | Cơ bản | code UNIQUE; chỉ migration thêm/xóa |
| `user_roles` | Tài khoản – vai trò | Liên kết | Khóa chính kép; luôn còn ≥ 1 admin đang hoạt động (QĐ7, kiểm ở service) |
| `role_permissions` | Vai trò – quyền | Liên kết | Khóa chính kép; vai trò `admin` không sửa được |
| `readers` | Độc giả | Đối tượng ngoài | user_id UNIQUE (1–1 với users); tuổi theo QĐ1 |
| `library_cards` | Thẻ thư viện | Nghiệp vụ | card_no UNIQUE; mỗi độc giả tối đa 1 thẻ `active` |
| `loans` | Phiếu mượn | Nghiệp vụ | — |
| `loan_items` | Chi tiết mượn | Nghiệp vụ | Mỗi cuốn chỉ có một lượt mượn đang mở |
| `fines` | Phiếu phạt | Nghiệp vụ | reason ∈ late, damaged, lost; amount > 0 |
| `payments` | Phiếu thu phạt | Nghiệp vụ | amount > 0 và ≤ số nợ (QĐ5, kiểm ở service) |
| `reservations` | Đặt giữ | Nghiệp vụ | status ∈ waiting, ready, fulfilled, cancelled, expired; mỗi độc giả một lượt mở cho một đầu sách; mỗi cuốn chỉ giữ cho một lượt |
| `settings` | Tham số quy định | Tham số | Service đọc mỗi lần kiểm QĐ; cần `setting:update` để sửa |

Nợ phạt của độc giả = tổng `fines.amount` (nối qua `loan_items` → `loans`) trừ tổng `payments.amount`, tính khi cần chứ không lưu cột số dư để tránh lệch. Hai ràng buộc quan trọng nhất được đảm bảo ngay trong CSDL, không chỉ ở code:

```sql
-- mỗi độc giả chỉ có một thẻ đang hiệu lực
CREATE UNIQUE INDEX uq_active_card ON library_cards (reader_id) WHERE status = 'active';

-- một cuốn sách không thể có hai lượt mượn chưa trả
CREATE UNIQUE INDEX uq_open_loan_item ON loan_items (copy_id) WHERE returned_at IS NULL;
```

## 9. Sơ đồ màn hình và đặc tả

Khu độc giả có 3 màn hình, khu quản trị có 13, dùng chung màn hình Đăng nhập và Đổi mật khẩu (tài khoản dùng mật khẩu tạm bị chuyển tới trang này cho tới khi đổi); sau đăng nhập hệ thống rẽ nhánh theo quyền `admin:access`. Mỗi mục menu quản trị chỉ hiện khi tài khoản có quyền của mục đó. Ba màn hình viền đậm là màn hình chính của đề Bài 4, được đặc tả ở các bảng bên dưới.

```mermaid
flowchart LR
    subgraph UserArea["Khu độc giả · UserLayout"]
        Home["Trang chủ · Tra cứu<br/>(ai cũng xem được)"]
        Detail["Chi tiết sách"]
        Me["Tài khoản của tôi<br/>Thẻ · Đang mượn · Lịch sử · Tiền phạt"]
        Home -- chọn sách --> Detail
    end

    Login["Đăng nhập<br/>(AuthLayout)"]
    Role{"Có admin:access?"}
    Home --> Login --> Role
    Role -- không --> Me
    Role -- có --> Dash

    subgraph AdminArea["Khu quản trị · AdminLayout · menu lọc theo quyền"]
        Dash["Dashboard"]
        Dash --> Books["Quản lý sách"]
        Dash --> Readers["Độc giả · Lập thẻ"]
        Dash --> Borrow["Cho mượn sách"]
        Dash --> Return["Nhận trả sách"]
        Dash --> Pay["Thu tiền phạt"]
        Dash --> Holds["Đặt giữ"]
        Dash --> Catalog["Danh mục"]
        Dash --> Reports["Báo cáo"]
        Dash --> Settings["Quy định"]
        Dash --> Staff["Nhân viên"]
        Dash --> Roles["Vai trò & quyền"]
    end

    classDef main stroke-width:3px
    class Readers,Borrow,Return main
```

| Màn hình | Route | Quyền cần | Component shadcn-vue chính |
| --- | --- | --- | --- |
| Trang chủ · Tra cứu | `/`, `/books?q=` | Công khai | Input tìm kiếm, Select thể loại, Card sách, Pagination |
| Chi tiết sách | `/books/:id` | Công khai | Card, Badge "còn n cuốn" |
| Tài khoản của tôi | `/me/card`, `/me/loans`, `/me/fines` | `self:read` | Tabs, Table, Badge quá hạn, Button Gia hạn (`self:renew`) |
| Đăng nhập | `/login` | Công khai | Form, Input, Button |
| Dashboard | `/admin` | `admin:access` | Card số liệu: đang mượn, quá hạn, tổng nợ phạt |
| Quản lý sách | `/admin/books`, `/admin/books/:id` | `book:manage` | DataTable, Dialog form đầu sách, form thêm cuốn |
| Độc giả · Lập thẻ | `/admin/readers`, `/admin/readers/new` | `reader:read`, `reader:create` | DataTable, Form, Calendar |
| Cho mượn sách | `/admin/loans/borrow` | `loan:create` | Combobox, Table, AlertDialog |
| Nhận trả sách | `/admin/loans/return` | `loan:return` | Input mã vạch, Table, Select tình trạng |
| Thu tiền phạt | `/admin/payments` | `fine:collect` | Combobox độc giả, Input số tiền |
| Báo cáo | `/admin/reports` | `report:view` | Tabs, Table, chọn khoảng ngày |
| Quy định | `/admin/settings` | `setting:read` (nút Lưu cần `setting:update`) | Form số |
| Nhân viên | `/admin/staff` | `user:manage` (cột Vai trò cần `role:manage`) | DataTable, Dialog, Checkbox chọn vai trò |
| Vai trò & quyền | `/admin/roles` | `role:manage` | Danh sách vai trò, ma trận Checkbox theo module, AlertDialog |

### 9.1. Màn hình Lập thẻ độc giả (`/admin/readers/new`)

| Thành phần | Kiểu | Ràng buộc / xử lý |
| --- | --- | --- |
| Họ tên | Input | Bắt buộc, tối đa 100 ký tự |
| Email | Input | Bắt buộc, đúng định dạng, chưa tồn tại (409 nếu trùng) |
| Ngày sinh | Calendar trong Popover | Tuổi trong khoảng QĐ1 |
| Giới tính | Select | Nam / Nữ / Khác |
| Số điện thoại, địa chỉ | Input | Không bắt buộc |
| Ngày lập, ngày hết hạn | Chỉ đọc | Hôm nay; hôm nay + `card_valid_months` |
| Nút Lập thẻ | Button | POST `/admin/readers` → tạo tài khoản vai trò `reader`; Dialog hiện số thẻ + mật khẩu tạm, nút In thẻ |
| Nút Hủy | Button | Về danh sách độc giả |

### 9.2. Màn hình Cho mượn sách (`/admin/loans/borrow`)

| Thành phần | Kiểu | Ràng buộc / xử lý |
| --- | --- | --- |
| Số thẻ | Combobox (gõ số thẻ hoặc tên) | Chọn xong hiện họ tên, hạn thẻ, số sách đang mượn, số cuốn quá hạn, nợ phạt; tô đỏ mục không đạt QĐ3 |
| Mã vạch cuốn sách | Input + Enter (dùng được máy quét) | Thêm dòng vào giỏ; báo lỗi nếu cuốn không `available` hoặc đã có trong giỏ |
| Giỏ mượn | Table | Tên sách, mã vạch, hạn trả, nút Xóa dòng; số dòng + sách đang mượn ≤ `max_loans` |
| Nút Lập phiếu mượn | Button | Bật khi thẻ hợp lệ và giỏ có ít nhất 1 dòng; POST `/admin/loans`; thành công → hiện phiếu, nút In |

Kiểm tra ở màn hình chỉ để báo sớm; server kiểm tra lại toàn bộ QĐ3 trong transaction.

### 9.3. Màn hình Nhận trả sách (`/admin/loans/return`)

| Thành phần | Kiểu | Ràng buộc / xử lý |
| --- | --- | --- |
| Mã vạch | Input + Enter | Tìm lượt mượn đang mở của cuốn; hiện độc giả, ngày mượn, hạn trả, số ngày trễ, phạt dự tính |
| Danh sách trả | Table | Mỗi dòng có Select tình trạng: bình thường / hư / mất; chọn hư thì hiện ô nhập tiền phạt, chọn mất thì phạt = giá sách |
| Tổng phạt | Chỉ đọc | Cộng phạt trễ và phạt hư/mất của các dòng |
| Nút Xác nhận trả | Button | POST `/admin/returns`; thành công → toast, có phạt và có `fine:collect` thì gợi ý sang Thu tiền phạt |

### 9.4. Đặt giữ (YC14)

| Màn hình | Thành phần chính |
| --- | --- |
| Chi tiết sách (độc giả) | Sách đang hết → nút "Đặt giữ sách này"; đã đặt thì hiện thứ tự chờ hoặc "Sách đã về, đang giữ cho bạn" |
| Tài khoản của tôi → tab Đặt giữ | Danh sách lượt đặt: trạng thái, thứ tự chờ, hạn đến lấy; nút Hủy |
| Đặt giữ (quản trị, `/admin/reservations`) | Lọc theo trạng thái; lượt "Sách đã về" ghi mã vạch cuốn cần để riêng và hạn giữ |
| Nhận trả sách | Cuốn vừa trả có người chờ → báo "Để riêng cho …" |
| Cho mượn sách | Cuốn đang giữ chỉ thêm được vào giỏ của đúng người đặt |

### 9.5. Màn hình Vai trò & quyền (`/admin/roles`)

| Thành phần | Kiểu | Ràng buộc / xử lý |
| --- | --- | --- |
| Danh sách vai trò | Danh sách bên trái | Tên, mã, số tài khoản đang giữ, Badge "hệ thống" |
| Nút Thêm vai trò | Button → Dialog | Mã (chữ thường, số, `_`), tên, mô tả; 409 nếu trùng mã |
| Ma trận quyền | Checkbox nhóm theo module | Tick/bỏ tick quyền của vai trò đang chọn; vai trò `admin` hiện toàn bộ ô bị khóa |
| Nút Lưu | Button | PUT `/admin/roles/:id` với tên + danh sách mã quyền; server xóa cache quyền |
| Nút Xóa vai trò | AlertDialog | Ẩn với vai trò hệ thống; vai trò còn người giữ → `ROLE_IN_USE` |

## 10. Thiết kế xử lý: mượn và trả sách

Mượn và trả đều chạy trọn trong một transaction: hoặc ghi đủ phiếu, chi tiết và trạng thái cuốn sách, hoặc không ghi gì và trả mã lỗi 422.

```mermaid
sequenceDiagram
    actor TT as Thủ thư
    participant UI as BorrowPage (Vue)
    participant API as Gin router
    participant SV as LoanService
    participant DB as PostgreSQL

    TT->>UI: quét số thẻ + mã vạch
    UI->>API: POST /api/v1/admin/loans
    API->>API: AuthJWT nạp quyền, RequirePermission(loan:create)
    API->>SV: Borrow(cardNo, barcodes)
    SV->>DB: BEGIN, đọc settings và thẻ
    SV->>DB: SELECT … FROM book_copies FOR UPDATE
    SV->>SV: kiểm tra QĐ3
    alt vi phạm QĐ3
        SV->>DB: ROLLBACK
        SV-->>API: ErrCardExpired, ErrLoanLimit, …
        API-->>UI: 422 + mã lỗi
        UI-->>TT: toast lỗi
    else hợp lệ
        SV->>DB: INSERT loans, loan_items + UPDATE book_copies
        SV->>DB: COMMIT
        SV-->>API: phiếu mượn
        API-->>UI: 201 + phiếu mượn
        UI-->>TT: hiện phiếu, nút In
    end
```

**Cho mượn** — `LoanService.Borrow(cardNo, barcodes, librarianID)`:

1. Đọc `max_loans`, `loan_days` từ `settings`.
2. Tìm thẻ theo `card_no`: không có → `CARD_NOT_FOUND`; `status` khác `active` → `CARD_LOCKED`; `expires_at` trước hôm nay → `CARD_EXPIRED`.
3. Độc giả có cuốn chưa trả mà `due_date` trước hôm nay → `HAS_OVERDUE`.
4. Số cuốn đang mượn + số mã vạch mới > `max_loans` → `LOAN_LIMIT_EXCEEDED`.
5. Khóa các cuốn: `SELECT … FROM book_copies WHERE barcode IN (…) FOR UPDATE`; cuốn nào không `available` → `COPY_NOT_AVAILABLE` kèm mã vạch.
6. Tạo `loans`; mỗi cuốn một `loan_items` với `due_date` = hôm nay + `loan_days`; đổi `book_copies.status` thành `borrowed`.
7. COMMIT và trả 201 kèm phiếu. Lỗi ở bước 2–5 → ROLLBACK.

**Nhận trả** — `LoanService.Return(items, librarianID)`, mỗi item gồm mã vạch, tình trạng, tiền phạt hư (nếu có):

1. Tìm `loan_items` đang mở của từng mã vạch, khóa `FOR UPDATE`; không có → `NO_OPEN_LOAN`.
2. Trễ hạn thì tạo `fines` lý do `late` theo công thức bên dưới.
3. Tình trạng `damaged` → `fines` lý do `damaged` với số tiền thủ thư nhập, cuốn chuyển `damaged`; `lost` → `fines` bằng `books.price`, cuốn chuyển `lost`; bình thường → cuốn về `available`.
4. Ghi `returned_at`, `received_by`, `return_condition`; COMMIT.

```math
\text{tiền phạt trễ} = \max(0,\ \text{ngày trả} - \text{hạn trả}) \times \text{fine\_per\_day}
```

**Gia hạn online** — chỉ khi `renew_count` < `max_renewals` và chưa quá hạn: `due_date` cộng `renew_days`, `renew_count` cộng 1; ngược lại trả `RENEW_NOT_ALLOWED`.

**Thu phạt** — nợ hiện tại = tổng phạt − tổng đã thu; số tiền thu lớn hơn nợ → `PAYMENT_EXCEEDS_DEBT` (QĐ5).

**Đặt giữ (YC14, QĐ8)** — không cần tác vụ nền: mọi nghiệp vụ mượn, trả, đặt giữ đều gọi `expireHolds` trước.

1. Đặt giữ: kiểm thẻ còn hạn, đầu sách không còn cuốn `available`, độc giả chưa mượn và chưa đặt đầu sách này, chưa vượt `max_reservations` → tạo lượt `waiting`.
2. Một cuốn rảnh (trả bình thường, nhập mới, lượt giữ hết hạn hoặc bị hủy) → `assignHold`: lượt `waiting` lâu nhất thành `ready`, cuốn chuyển `reserved`, giữ đến hôm nay + `hold_days`; không ai chờ thì cuốn về `available`.
3. Cho mượn cuốn `reserved`: chỉ người được giữ mượn được (`COPY_RESERVED`); mượn xong lượt thành `fulfilled`.
4. `expireHolds`: lượt `ready` quá `expires_at` → `expired`, cuốn chuyển cho người kế tiếp.

**Sửa quyền của vai trò** — `RoleService.Update(roleID, name, codes)`: vai trò `admin` → `SYSTEM_ROLE_LOCKED`; mã quyền không có trong `permissions` → 400; thay toàn bộ `role_permissions` của vai trò trong một transaction rồi xóa cache quyền. **Gán vai trò** — `StaffService.AssignRoles(userID, roleIDs)`: nếu thao tác làm số tài khoản `admin` đang hoạt động về 0 → `LAST_ADMIN`.

## 11. Kiểm thử

Trọng tâm kiểm thử là `LoanService` và phân quyền, vì đó là nơi sai sẽ làm hỏng dữ liệu hoặc lộ chức năng quản trị.

- **Service (Go):** test dạng bảng (table-driven) chạy trên Postgres thật — database `library_test` trong Docker Compose, migrate trước khi chạy, mỗi case chạy trong transaction rồi rollback.
- **API:** `httptest` gọi router thật, kiểm tra 401/403 cho từng route với tài khoản thiếu đúng một quyền.
- **Ma trận quyền:** một test duyệt mọi route trong router, bảo đảm route nào trong `/me` và `/admin` cũng có `RequirePermission` — tránh quên gắn quyền khi thêm API.
- **Frontend:** Vitest cho route guard, `auth.can` và lọc sidebar; các màn hình kiểm thủ công theo bảng dưới.
- **Thiết kế case:** hộp đen theo phân lớp tương đương và giá trị biên (CNPM Bài 8), dùng giá trị QĐ mặc định.

| Mã | Chức năng | Điều kiện đầu vào | Kết quả mong đợi |
| --- | --- | --- | --- |
| TC01 | Cho mượn | Thẻ hết hạn hôm qua | 422 `CARD_EXPIRED`, không tạo phiếu |
| TC02 | Cho mượn | Thẻ hết hạn đúng hôm nay (biên) | Cho mượn thành công |
| TC03 | Cho mượn | Đang mượn 4, mượn thêm 1 | Thành công, tổng 5 cuốn |
| TC04 | Cho mượn | Đang mượn 4, mượn thêm 2 | 422 `LOAN_LIMIT_EXCEEDED` |
| TC05 | Cho mượn | Có 1 cuốn quá hạn chưa trả | 422 `HAS_OVERDUE` |
| TC06 | Cho mượn | Mã vạch của cuốn đang `borrowed` | 422 `COPY_NOT_AVAILABLE` |
| TC07 | Cho mượn | Hai request cùng lúc cho mượn một cuốn | Chỉ một phiếu được tạo |
| TC08 | Nhận trả | Trả đúng hạn, tình trạng bình thường | Không có phiếu phạt, cuốn về `available` |
| TC09 | Nhận trả | Trễ 3 ngày | Phiếu phạt `late` 3.000 đ |
| TC10 | Nhận trả | Báo mất | Phiếu phạt `lost` = giá sách, cuốn chuyển `lost` |
| TC11 | Lập thẻ | Ngày sinh cho ra 17 tuổi | 422 `READER_AGE_INVALID` |
| TC12 | Thu phạt | Nợ 5.000 đ, thu 6.000 đ | 422 `PAYMENT_EXCEEDS_DEBT` |
| TC13 | Gia hạn | `renew_count` đã bằng 1 | 422 `RENEW_NOT_ALLOWED` |
| TC14 | RBAC | Tài khoản `reader` gọi POST `/admin/loans` | 403 `FORBIDDEN` |
| TC15 | RBAC | Tài khoản `librarian` gọi PUT `/admin/settings` | 403; GET `/admin/settings` vẫn 200 |
| TC16 | RBAC | `librarian` mở `/admin/roles` trên giao diện | Chuyển sang `/403`, menu Vai trò & quyền không hiện |
| TC17 | RBAC | Vai trò mới `cashier` (`admin:access`, `reader:read`, `fine:collect`) gọi POST `/admin/payments` rồi POST `/admin/loans` | 201, rồi 403 |
| TC18 | RBAC | Admin bỏ `loan:create` khỏi `librarian` khi thủ thư đang đăng nhập | Request cho mượn kế tiếp của thủ thư bị 403 ngay, không cần đăng nhập lại |
| TC19 | RBAC | Xóa vai trò `librarian`, hoặc sửa quyền vai trò `admin` | 422 `SYSTEM_ROLE_LOCKED` |
| TC20 | RBAC | Gỡ vai trò `admin` khỏi tài khoản admin đang hoạt động cuối cùng | 422 `LAST_ADMIN` |
| TC21 | RBAC | Độc giả A gọi `/me/loans` | Chỉ thấy phiếu của A, không thấy của độc giả khác |
| TC22 | Đặt giữ | B đặt giữ sách A đang mượn, A trả | Cuốn chuyển `reserved` giữ cho B; C mượn bị `COPY_RESERVED`; B mượn được |
| TC23 | Đặt giữ | B không đến lấy quá 3 ngày | Lượt của B `expired`, cuốn giữ cho người chờ kế tiếp |
| TC24 | RBAC | Vai trò chỉ có `user:manage` đặt lại mật khẩu tài khoản admin, hoặc tạo nhân viên thủ thư | 422 `STAFF_OUTRANKS` |
| TC25 | RBAC | Vai trò chỉ có `role:manage` tự gán vai trò `admin`, hoặc thêm `loan:create` vào vai trò của mình | 422 `STAFF_OUTRANKS` / `ROLE_OUTRANKS` |

Các test case trên được viết thành test tích hợp trong `api/internal/service/integration_test.go`, chạy trên database `library_test` (`make test`).

## 12. Kế hoạch thực hiện

Chia 4 sprint, mỗi sprint 2 tuần theo Scrum; sprint nào cũng kết thúc bằng một bản chạy được để demo.

| Sprint | Mục tiêu | Kết quả bàn giao |
| --- | --- | --- |
| 1 | Nền tảng | Repo, Docker Compose, migration 18 bảng + seed vai trò/quyền, đăng nhập JWT, `AuthJWT` + `RequirePermission`, 2 layout Vue + route guard theo quyền, CRUD thể loại/tác giả/NXB |
| 2 | Sách và độc giả | Tiếp nhận đầu sách + cuốn sách, tra cứu ở khu độc giả, lập/gia hạn/khóa thẻ |
| 3 | Mượn, trả, phạt | Cho mượn, nhận trả, phiếu phạt, phiếu thu, trang Tài khoản của tôi, test TC01–TC13 |
| 4 | Hoàn thiện | Quy định, nhân viên, màn hình Vai trò & quyền, báo cáo, gia hạn online, đặt giữ (YC14, bảng `reservations`), test TC14–TC21, đóng gói 1 file chạy + báo cáo đồ án |

Hồ sơ nộp lấy thẳng từ tài liệu này: đặc tả yêu cầu, sơ đồ use case, ERD + script SQL trong `migrations/`, ma trận phân quyền, sơ đồ màn hình + đặc tả, bảng test case, mã nguồn.

## 13. Câu hỏi mở

- Nhóm mấy người và hạn nộp ngày nào? Quyết định giữ 4 sprint hay gộp lại.
- Giảng viên có bắt buộc MySQL/SQL Server không? Đề CNPM gợi ý MySQL/SQLite, bài PTTKHT dùng SQL Server.
- Độc giả có được tự đăng ký tài khoản online không, hay chỉ thủ thư lập thẻ tại quầy?
- Có cần ghi nhật ký thay đổi phân quyền (ai gán quyền gì cho ai, lúc nào) không? Nếu có, thêm bảng `audit_logs`.
- Giá trị quy định (tuổi, số sách, số ngày, mức phạt) có phải theo một đề cụ thể của giảng viên không?

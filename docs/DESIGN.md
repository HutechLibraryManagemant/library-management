# Thiết kế phần mềm Quản lý Thư viện

Cập nhật: 2026-11-14

Hệ thống gồm một REST API viết bằng Go và một SPA Vue 3 + shadcn-vue dùng chung cho độc giả lẫn thủ thư. Độc giả dùng khu `/`, thủ thư và quản trị viên dùng khu `/admin`; backend Go chặn quyền ở mọi API. Phạm vi bám đề CNPM Bài 4 BT2 (lập thẻ, mượn, trả, quản lý sách) và Bài 6 (sơ đồ màn hình).

## Mục lục

1. [Phạm vi và tác nhân](#1-phạm-vi-và-tác-nhân)
2. [Yêu cầu](#2-yêu-cầu)
3. [Sơ đồ use case](#3-sơ-đồ-use-case)
4. [Kiến trúc tổng thể](#4-kiến-trúc-tổng-thể)
5. [Một source Vue cho admin và user](#5-một-source-vue-cho-admin-và-user)
6. [Backend Go](#6-backend-go)
7. [Thiết kế dữ liệu](#7-thiết-kế-dữ-liệu)
8. [Sơ đồ màn hình và đặc tả](#8-sơ-đồ-màn-hình-và-đặc-tả)
9. [Thiết kế xử lý: mượn và trả sách](#9-thiết-kế-xử-lý-mượn-và-trả-sách)
10. [Kiểm thử](#10-kiểm-thử)
11. [Kế hoạch thực hiện](#11-kế-hoạch-thực-hiện)
12. [Câu hỏi mở](#12-câu-hỏi-mở)

## 1. Phạm vi và tác nhân

Hệ thống phục vụ một thư viện trường với 4 tác nhân; khách chưa đăng nhập chỉ tra cứu được sách.

| Tác nhân | Role | Khu giao diện | Làm được gì |
| --- | --- | --- | --- |
| Khách | — | `/` | Tra cứu sách, xem chi tiết và số cuốn còn |
| Độc giả | `reader` | `/`, `/me` | Như khách + xem thẻ, sách đang mượn, lịch sử, tiền phạt; gia hạn mượn online |
| Thủ thư | `librarian` | `/admin` | Tiếp nhận sách, lập/gia hạn thẻ, cho mượn, nhận trả, thu phạt, báo cáo |
| Quản trị viên | `admin` | `/admin` | Như thủ thư + thay đổi quy định, quản lý tài khoản thủ thư |

Giả định (đổi được nếu đề nhóm khác):

- Một thư viện, một chi nhánh; không quản lý vị trí kệ sách.
- Mượn và trả làm tại quầy: thủ thư quét số thẻ và mã vạch cuốn sách; độc giả không tự mượn online.
- Lập thẻ đồng thời tạo tài khoản đăng nhập cho độc giả (email + mật khẩu tạm, buộc đổi ở lần đăng nhập đầu).
- CSDL dùng PostgreSQL. Đề CNPM gợi ý MySQL/SQLite nên vẫn đổi được: chỉ thay driver GORM và script migration.
- Ngoài phạm vi: thanh toán online, email nhắc hạn trả, đặt giữ sách (để ở mức "Có thể có").

## 2. Yêu cầu

Hệ thống có 14 yêu cầu chức năng, 11 ở mức "Phải có"; mọi con số trong quy định lưu ở bảng `settings` để quản trị viên sửa mà không đổi code.

### 2.1. Yêu cầu chức năng

| Mã | Yêu cầu | Tác nhân | Quy định | Ưu tiên |
| --- | --- | --- | --- | --- |
| YC01 | Đăng nhập, đăng xuất, đổi mật khẩu | Mọi tài khoản | — | Phải có |
| YC02 | Lập thẻ độc giả (tạo độc giả + thẻ + tài khoản) | Thủ thư | QĐ1 | Phải có |
| YC03 | Gia hạn thẻ, khóa/mở thẻ | Thủ thư | QĐ1 | Phải có |
| YC04 | Tiếp nhận sách: đầu sách, cuốn sách, thể loại, tác giả, NXB | Thủ thư | QĐ2 | Phải có |
| YC05 | Tra cứu sách theo tên, tác giả, thể loại, ISBN | Khách, độc giả, thủ thư | — | Phải có |
| YC06 | Cho mượn sách | Thủ thư | QĐ3 | Phải có |
| YC07 | Nhận trả sách, ghi nhận hư/mất, sinh phiếu phạt | Thủ thư | QĐ4 | Phải có |
| YC08 | Lập phiếu thu tiền phạt | Thủ thư | QĐ5 | Phải có |
| YC09 | Xem thẻ, sách đang mượn, lịch sử, tiền phạt của tôi | Độc giả | — | Phải có |
| YC10 | Thay đổi quy định | Quản trị viên | QĐ6 | Phải có |
| YC11 | Quản lý tài khoản thủ thư | Quản trị viên | — | Phải có |
| YC12 | Gia hạn mượn online | Độc giả | QĐ3 | Nên có |
| YC13 | Báo cáo: lượt mượn theo thể loại, sách trả trễ, độc giả còn nợ | Thủ thư | — | Nên có |
| YC14 | Đặt giữ sách đang được mượn | Độc giả | — | Có thể có |

### 2.2. Quy định nghiệp vụ

| Mã | Quy định | Mặc định | Khóa trong `settings` |
| --- | --- | --- | --- |
| QĐ1 | Độc giả từ 18 đến 55 tuổi; thẻ có giá trị 6 tháng kể từ ngày lập hoặc gia hạn | 18 · 55 · 6 tháng | `reader_min_age`, `reader_max_age`, `card_valid_months` |
| QĐ2 | Chỉ nhận sách xuất bản trong vòng 8 năm | 8 năm | `max_book_age_years` |
| QĐ3 | Chỉ cho mượn khi thẻ còn hạn và không bị khóa, không có sách quá hạn chưa trả, tổng sách đang mượn không quá 5, cuốn sách đang sẵn sàng. Hạn trả 14 ngày; gia hạn tối đa 1 lần, mỗi lần 7 ngày, chỉ khi chưa quá hạn | 5 cuốn · 14 ngày · 1 lần · 7 ngày | `max_loans`, `loan_days`, `max_renewals`, `renew_days` |
| QĐ4 | Trả trễ phạt theo ngày mỗi cuốn; mất sách phạt bằng giá sách; hư sách do thủ thư nhập mức phạt | 1.000 đ/ngày | `fine_per_day` |
| QĐ5 | Số tiền thu không vượt quá số tiền độc giả đang nợ | — | — |
| QĐ6 | Quản trị viên được thay đổi các giá trị của QĐ1–QĐ4 | — | — |

### 2.3. Yêu cầu phi chức năng

- **Bảo mật:** mật khẩu băm bcrypt; JWT nằm trong cookie `httpOnly`, `SameSite=Lax`, hết hạn sau 8 giờ; backend kiểm tra role ở mọi API `/me/*` và `/admin/*`.
- **Toàn vẹn:** mượn và trả chạy trong một transaction, khóa dòng cuốn sách (`SELECT … FOR UPDATE`) để hai quầy không cho mượn cùng một cuốn.
- **Giao diện:** tiếng Việt; khu quản trị tối ưu cho desktop, khu độc giả dùng được trên điện thoại; có chế độ tối của shadcn-vue.
- **Bảo trì:** chia lớp handler → service → repository; quy định nằm ở service nên test được bằng `go test` mà không cần giao diện.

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
    end

    subgraph AdminArea["Khu quản trị ( /admin )"]
        UC6(["Lập, gia hạn thẻ độc giả"])
        UC7(["Tiếp nhận sách"])
        UC8(["Cho mượn sách"])
        UC9(["Nhận trả sách"])
        UC10(["Lập phiếu thu tiền phạt"])
        UC11(["Lập báo cáo"])
        UC12(["Thay đổi quy định"])
        UC13(["Quản lý tài khoản thủ thư"])
    end

    Reader -. kế thừa .-> Guest
    Admin -. kế thừa .-> Librarian
    Guest --- UC1
    Reader --- UC2 & UC3 & UC4 & UC5
    Librarian --- UC6 & UC7 & UC8 & UC9 & UC10 & UC11
    Admin --- UC12 & UC13
```

Mọi use case trừ "Tra cứu sách" đều «include» Đăng nhập. Độc giả làm được việc của khách; quản trị viên làm được việc của thủ thư. Hai khu của sơ đồ trùng với hai khu giao diện Vue: bên trái nằm dưới `/` và `/me`, bên phải nằm dưới `/admin`.

## 4. Kiến trúc tổng thể

Kiến trúc client–server 3 lớp (CNPM Bài 4): trình duyệt chạy SPA, Go xử lý nghiệp vụ, PostgreSQL lưu dữ liệu. Hai khu giao diện chung một source Vue; quyền được chặn ở middleware Go.

```mermaid
flowchart TB
    subgraph Browser["Trình duyệt · 1 SPA Vue 3 + shadcn-vue (web/)"]
        UA["Khu độc giả<br/>/ · /books/:id · /me/*<br/>UserLayout"]
        AA["Khu quản trị<br/>/admin/* (lazy-load)<br/>AdminLayout · meta.roles"]
        Core["Lõi dùng chung<br/>router guard · Pinia auth · API client · components/ui · types"]
        UA --- Core
        AA --- Core
    end

    subgraph Api["Go API server · Gin (api/)"]
        MW["Middleware<br/>AuthJWT · RequireRole"] --> H["Handler<br/>bind + validate DTO"]
        H --> S["Service<br/>kiểm tra QĐ1–QĐ6 · transaction"]
        S --> R["Repository<br/>GORM, không chứa nghiệp vụ"]
    end

    DB[("PostgreSQL<br/>14 bảng · migrations .sql")]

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
| State | Pinia | Lưu người dùng đăng nhập và role |
| Router | Vue Router 4 | Hai layout, `meta.roles`, route guard |
| HTTP client | axios (`withCredentials`) | Gọi API, bắt 401/403 |
| API | Go + Gin | Router, middleware, bind và validate JSON |
| ORM | GORM + driver Postgres | Truy vấn, transaction, khóa dòng |
| Migration | golang-migrate | File `.sql` up/down — cũng là script CSDL để nộp |
| Xác thực | golang-jwt v5 + bcrypt | Ký token, băm mật khẩu |
| CSDL | PostgreSQL | Partial unique index cho ràng buộc mượn |
| Chạy local | Docker Compose | Postgres + API bằng một lệnh |

## 5. Một source Vue cho admin và user

Một project Vite, một `package.json`, một lần build. Hai khu chỉ khác nhau ở layout và `meta.roles` của route; component, API client và kiểu dữ liệu dùng chung. Trang quản trị được lazy-load nên độc giả không tải code `/admin`, nhưng đó chỉ là tối ưu: quyền thật do backend kiểm tra.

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
    │   ├── AdminLayout.vue    # Sidebar + topbar + breadcrumb
    │   └── AuthLayout.vue     # khung trang đăng nhập
    ├── pages/
    │   ├── auth/LoginPage.vue
    │   ├── user/              # HomePage, BookDetailPage, MyCardPage, MyLoansPage, MyFinesPage
    │   └── admin/             # DashboardPage, books/, readers/, loans/, payments/, reports/, settings/, staff/
    ├── components/
    │   ├── ui/                # sinh bằng `npx shadcn-vue@latest add …`
    │   └── shared/            # DataTable, BookCard, StatusBadge, ConfirmDialog, PageHeader
    ├── stores/auth.ts         # Pinia: user, loaded, fetchMe(), login(), logout()
    ├── composables/usePermission.ts   # can(...roles) để ẩn/hiện nút, menu
    ├── api/                   # http.ts (axios) + books.ts, readers.ts, loans.ts, …
    ├── types/                 # Role, Book, Reader, Loan… khớp DTO của Go
    └── lib/utils.ts           # cn() của shadcn
```

Route quản trị khai báo role ở cấp cha; trang chỉ dành cho admin khai báo thêm ở cấp con:

```ts
// src/router/admin.routes.ts
import type { RouteRecordRaw } from 'vue-router'

export const adminRoutes: RouteRecordRaw[] = [{
  path: '/admin',
  component: () => import('@/layouts/AdminLayout.vue'),
  meta: { roles: ['librarian', 'admin'] },
  children: [
    { path: '', name: 'admin.dashboard', component: () => import('@/pages/admin/DashboardPage.vue') },
    { path: 'readers/new', name: 'admin.readers.new', component: () => import('@/pages/admin/readers/CreateCardPage.vue') },
    { path: 'loans/borrow', name: 'admin.borrow', component: () => import('@/pages/admin/loans/BorrowPage.vue') },
    { path: 'loans/return', name: 'admin.return', component: () => import('@/pages/admin/loans/ReturnPage.vue') },
    { path: 'settings', name: 'admin.settings', meta: { roles: ['admin'] },
      component: () => import('@/pages/admin/settings/SettingsPage.vue') },
  ],
}]
```

Route guard kiểm tra đăng nhập rồi kiểm tra role ở mọi cấp route khớp:

```ts
// src/types/router.d.ts
import 'vue-router'
import type { Role } from './auth' // 'reader' | 'librarian' | 'admin'

declare module 'vue-router' {
  interface RouteMeta { roles?: Role[]; requiresAuth?: boolean }
}

// src/router/index.ts
router.beforeEach(async (to) => {
  const auth = useAuthStore()
  if (!auth.loaded) await auth.fetchMe() // GET /api/v1/auth/me; 401 → user = null

  const needsLogin = to.matched.some(r => r.meta.requiresAuth || r.meta.roles)
  if (needsLogin && !auth.user) return { name: 'login', query: { redirect: to.fullPath } }

  const allowed = to.matched.every(r => !r.meta.roles || r.meta.roles.includes(auth.user!.role))
  if (!allowed) return { name: 'forbidden' }
})
```

Quy tắc dùng chung giữa hai khu:

- **Sau đăng nhập:** đi tới `redirect` nếu có; nếu không, `reader` → `/`, `librarian`/`admin` → `/admin`.
- **Ẩn/hiện giao diện:** `const { can } = usePermission()` rồi `v-if="can('admin')"` cho menu Quy định, Nhân viên. Sidebar quản trị là một mảng mục menu có `roles`, lọc theo role hiện tại.
- **`api/http.ts`:** axios với `baseURL: '/api/v1'`, `withCredentials: true`. Gặp 401 thì xóa user và về `/login`; 403 về `/403`; 422 hiện toast Sonner với `error.message` từ server.
- **Component shadcn-vue cần thêm:** Button, Input, Form, Select, Combobox, Table, Dialog, AlertDialog, Badge, Card, Tabs, Sidebar, Sonner, Calendar, Popover, Pagination, DropdownMenu.

## 6. Backend Go

API chia 4 nhóm route theo mức quyền: công khai, đã đăng nhập, `/me` cho độc giả, `/admin` cho nhân viên (trong đó một số route chỉ admin). Repo là monorepo gồm `api/` (Go), `web/` (Vue) và `docker-compose.yml`.

```text
api/
├── cmd/server/main.go        # đọc config, kết nối DB, dựng router, chạy HTTP
├── internal/
│   ├── config/               # biến môi trường: DATABASE_URL, JWT_SECRET, PORT
│   ├── domain/               # struct thực thể, Role, lỗi nghiệp vụ (ErrCardExpired…)
│   ├── repository/           # truy vấn GORM theo từng nhóm bảng
│   ├── service/              # quy định QĐ1–QĐ6: card.go, book.go, loan.go, fine.go, setting.go
│   ├── handler/              # Gin handler: bind DTO → gọi service → JSON
│   ├── middleware/           # AuthJWT, RequireRole, ErrorHandler
│   └── router/router.go      # khai báo nhóm route
├── migrations/               # 000001_init.up.sql/.down.sql, 000002_seed.up.sql
├── web/                      # dist của Vue copy vào khi build, nhúng bằng embed
└── Makefile                  # make dev | migrate | test | build
```

Handler không gọi GORM trực tiếp và không chứa quy định; mọi kiểm tra QĐ nằm trong `service` để một chỗ duy nhất quyết định.

```go
// internal/router/router.go
v1 := r.Group("/api/v1")
v1.POST("/auth/login", h.Auth.Login)
v1.GET("/books", h.Book.Search) // công khai
v1.GET("/books/:id", h.Book.Detail)
v1.GET("/categories", h.Category.List)

authed := v1.Group("", mw.AuthJWT(cfg.JWTSecret)) // đọc cookie, gắn user vào context
authed.GET("/auth/me", h.Auth.Me)
authed.POST("/auth/logout", h.Auth.Logout)
authed.PUT("/auth/password", h.Auth.ChangePassword)

me := authed.Group("/me", mw.RequireRole(domain.RoleReader))
me.GET("/card", h.Me.Card)
me.GET("/loans", h.Me.Loans)
me.POST("/loans/:itemId/renew", h.Me.Renew)
me.GET("/fines", h.Me.Fines)

staff := authed.Group("/admin", mw.RequireRole(domain.RoleLibrarian, domain.RoleAdmin))
staff.POST("/readers", h.Reader.CreateWithCard)
staff.POST("/loans", h.Loan.Borrow)
staff.POST("/returns", h.Loan.Return)
staff.GET("/settings", h.Setting.Get)
// … books, copies, categories, payments, reports

adminOnly := staff.Group("", mw.RequireRole(domain.RoleAdmin))
adminOnly.PUT("/settings", h.Setting.Update)
adminOnly.POST("/staff", h.Staff.Create)
```

Danh sách API (tiền tố `/api/v1`; "nhân viên" = `librarian` hoặc `admin`):

| Method | Đường dẫn | Quyền | Mục đích | YC |
| --- | --- | --- | --- | --- |
| POST | `/auth/login` | Công khai | Kiểm tra email/mật khẩu, set cookie JWT | YC01 |
| POST | `/auth/logout` | Đã đăng nhập | Xóa cookie | YC01 |
| GET | `/auth/me` | Đã đăng nhập | Thông tin người dùng + role | YC01 |
| PUT | `/auth/password` | Đã đăng nhập | Đổi mật khẩu | YC01 |
| GET | `/books?q=&category_id=&page=` | Công khai | Tra cứu, kèm số cuốn sẵn sàng | YC05 |
| GET | `/books/:id` | Công khai | Chi tiết đầu sách | YC05 |
| GET | `/me/card` | reader | Thẻ hiện tại | YC09 |
| GET | `/me/loans?status=active` (hoặc `history`) | reader | Đang mượn / lịch sử | YC09 |
| POST | `/me/loans/:itemId/renew` | reader | Gia hạn một cuốn | YC12 |
| GET | `/me/fines` | reader | Phiếu phạt, đã trả, còn nợ | YC09 |
| GET, POST, PUT, DELETE | `/admin/books`, `/admin/books/:id/copies` | Nhân viên | Tiếp nhận, sửa đầu sách và cuốn sách | YC04 |
| GET, POST, PUT | `/admin/categories`, `/admin/authors`, `/admin/publishers` | Nhân viên | Danh mục | YC04 |
| GET, POST | `/admin/readers` | Nhân viên | Danh sách độc giả, lập thẻ | YC02 |
| POST | `/admin/readers/:id/card/renew` | Nhân viên | Gia hạn thẻ | YC03 |
| PATCH | `/admin/cards/:id` | Nhân viên | Khóa / mở thẻ | YC03 |
| POST | `/admin/loans` | Nhân viên | Cho mượn | YC06 |
| POST | `/admin/returns` | Nhân viên | Nhận trả | YC07 |
| GET, POST | `/admin/payments` | Nhân viên | Phiếu thu tiền phạt | YC08 |
| GET | `/admin/reports/:type` | Nhân viên | `loans-by-category`, `overdue`, `debtors` | YC13 |
| GET / PUT | `/admin/settings` | Nhân viên / admin | Xem / đổi quy định | YC10 |
| GET, POST, PATCH | `/admin/staff` | admin | Tài khoản thủ thư | YC11 |

Quy ước phản hồi: 400 dữ liệu sai định dạng, 401 chưa đăng nhập, 403 sai role, 404 không tìm thấy, 409 trùng (ISBN, mã vạch, email), 422 vi phạm quy định.

```json
{ "data": [], "meta": { "page": 1, "page_size": 20, "total": 0 } }

{ "error": { "code": "CARD_EXPIRED", "message": "Thẻ đã hết hạn, vui lòng gia hạn" } }
```

## 7. Thiết kế dữ liệu

Cơ sở dữ liệu có 14 bảng, chia theo 3 loại thực thể của bài PTTKHT: cơ bản (sách), đối tượng ngoài (người, tổ chức) và nghiệp vụ (phiếu, luôn có thời gian). Mọi lượt mượn đi qua `loan_items`, nối cuốn sách với phiếu mượn của độc giả.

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
    users ||--o| readers : "là"
    users ||--o{ loans : "lập phiếu"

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
        varchar(20) role
        boolean is_active
        boolean must_change_password
        timestamptz created_at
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
| `book_copies` | Cuốn sách | Cơ bản | barcode UNIQUE; status ∈ available, borrowed, damaged, lost |
| `users` | Tài khoản | Đối tượng ngoài | email UNIQUE; role ∈ reader, librarian, admin |
| `readers` | Độc giả | Đối tượng ngoài | user_id UNIQUE (1–1 với users); tuổi theo QĐ1 |
| `library_cards` | Thẻ thư viện | Nghiệp vụ | card_no UNIQUE; mỗi độc giả tối đa 1 thẻ `active` |
| `loans` | Phiếu mượn | Nghiệp vụ | — |
| `loan_items` | Chi tiết mượn | Nghiệp vụ | Mỗi cuốn chỉ có một lượt mượn đang mở |
| `fines` | Phiếu phạt | Nghiệp vụ | reason ∈ late, damaged, lost; amount > 0 |
| `payments` | Phiếu thu phạt | Nghiệp vụ | amount > 0 và ≤ số nợ (QĐ5, kiểm ở service) |
| `settings` | Tham số quy định | Tham số | Service đọc mỗi lần kiểm QĐ; chỉ admin sửa |

Nợ phạt của độc giả = tổng `fines.amount` (nối qua `loan_items` → `loans`) trừ tổng `payments.amount`, tính khi cần chứ không lưu cột số dư để tránh lệch. Hai ràng buộc quan trọng nhất được đảm bảo ngay trong CSDL, không chỉ ở code:

```sql
-- mỗi độc giả chỉ có một thẻ đang hiệu lực
CREATE UNIQUE INDEX uq_active_card ON library_cards (reader_id) WHERE status = 'active';

-- một cuốn sách không thể có hai lượt mượn chưa trả
CREATE UNIQUE INDEX uq_open_loan_item ON loan_items (copy_id) WHERE returned_at IS NULL;
```

## 8. Sơ đồ màn hình và đặc tả

Khu độc giả có 3 màn hình, khu quản trị có 9, dùng chung màn hình Đăng nhập; sau đăng nhập hệ thống rẽ nhánh theo role. Ba màn hình in đậm viền là màn hình chính của đề Bài 4, được đặc tả ở các bảng bên dưới.

```mermaid
flowchart LR
    subgraph UserArea["Khu độc giả · UserLayout"]
        Home["Trang chủ · Tra cứu<br/>(ai cũng xem được)"]
        Detail["Chi tiết sách"]
        Me["Tài khoản của tôi<br/>Thẻ · Đang mượn · Lịch sử · Tiền phạt"]
        Home -- chọn sách --> Detail
    end

    Login["Đăng nhập<br/>(AuthLayout)"]
    Role{"Vai trò?"}
    Home --> Login --> Role
    Role -- độc giả --> Me
    Role -- nhân viên --> Dash

    subgraph AdminArea["Khu quản trị · AdminLayout"]
        Dash["Dashboard"]
        Dash --> Books["Quản lý sách"]
        Dash --> Readers["Độc giả · Lập thẻ"]
        Dash --> Borrow["Cho mượn sách"]
        Dash --> Return["Nhận trả sách"]
        Dash --> Pay["Thu tiền phạt"]
        Dash --> Reports["Báo cáo"]
        Dash --> Settings["Quy định (admin)"]
        Dash --> Staff["Nhân viên (admin)"]
    end

    classDef main stroke-width:3px
    class Readers,Borrow,Return main
```

| Màn hình | Route | Quyền | Component shadcn-vue chính |
| --- | --- | --- | --- |
| Trang chủ · Tra cứu | `/`, `/books?q=` | Công khai | Input tìm kiếm, Select thể loại, Card sách, Pagination |
| Chi tiết sách | `/books/:id` | Công khai | Card, Badge "còn n cuốn" |
| Tài khoản của tôi | `/me/card`, `/me/loans`, `/me/fines` | reader | Tabs, Table, Badge quá hạn, Button Gia hạn |
| Đăng nhập | `/login` | Công khai | Form, Input, Button |
| Dashboard | `/admin` | Nhân viên | Card số liệu: đang mượn, quá hạn, tổng nợ phạt |
| Quản lý sách | `/admin/books`, `/admin/books/:id` | Nhân viên | DataTable, Dialog form đầu sách, form thêm cuốn |
| Độc giả · Lập thẻ | `/admin/readers`, `/admin/readers/new` | Nhân viên | DataTable, Form, Calendar |
| Cho mượn sách | `/admin/loans/borrow` | Nhân viên | Combobox, Table, AlertDialog |
| Nhận trả sách | `/admin/loans/return` | Nhân viên | Input mã vạch, Table, Select tình trạng |
| Thu tiền phạt | `/admin/payments` | Nhân viên | Combobox độc giả, Input số tiền |
| Báo cáo | `/admin/reports` | Nhân viên | Tabs, Table, chọn khoảng ngày |
| Quy định | `/admin/settings` | admin | Form số |
| Nhân viên | `/admin/staff` | admin | DataTable, Dialog |

### 8.1. Màn hình Lập thẻ độc giả (`/admin/readers/new`)

| Thành phần | Kiểu | Ràng buộc / xử lý |
| --- | --- | --- |
| Họ tên | Input | Bắt buộc, tối đa 100 ký tự |
| Email | Input | Bắt buộc, đúng định dạng, chưa tồn tại (409 nếu trùng) |
| Ngày sinh | Calendar trong Popover | Tuổi trong khoảng QĐ1 |
| Giới tính | Select | Nam / Nữ / Khác |
| Số điện thoại, địa chỉ | Input | Không bắt buộc |
| Ngày lập, ngày hết hạn | Chỉ đọc | Hôm nay; hôm nay + `card_valid_months` |
| Nút Lập thẻ | Button | POST `/admin/readers` → Dialog hiện số thẻ + mật khẩu tạm, nút In thẻ |
| Nút Hủy | Button | Về danh sách độc giả |

### 8.2. Màn hình Cho mượn sách (`/admin/loans/borrow`)

| Thành phần | Kiểu | Ràng buộc / xử lý |
| --- | --- | --- |
| Số thẻ | Combobox (gõ số thẻ hoặc tên) | Chọn xong hiện họ tên, hạn thẻ, số sách đang mượn, số cuốn quá hạn, nợ phạt; tô đỏ mục không đạt QĐ3 |
| Mã vạch cuốn sách | Input + Enter (dùng được máy quét) | Thêm dòng vào giỏ; báo lỗi nếu cuốn không `available` hoặc đã có trong giỏ |
| Giỏ mượn | Table | Tên sách, mã vạch, hạn trả, nút Xóa dòng; số dòng + sách đang mượn ≤ `max_loans` |
| Nút Lập phiếu mượn | Button | Bật khi thẻ hợp lệ và giỏ có ít nhất 1 dòng; POST `/admin/loans`; thành công → hiện phiếu, nút In |

Kiểm tra ở màn hình chỉ để báo sớm; server kiểm tra lại toàn bộ QĐ3 trong transaction.

### 8.3. Màn hình Nhận trả sách (`/admin/loans/return`)

| Thành phần | Kiểu | Ràng buộc / xử lý |
| --- | --- | --- |
| Mã vạch | Input + Enter | Tìm lượt mượn đang mở của cuốn; hiện độc giả, ngày mượn, hạn trả, số ngày trễ, phạt dự tính |
| Danh sách trả | Table | Mỗi dòng có Select tình trạng: bình thường / hư / mất; chọn hư thì hiện ô nhập tiền phạt, chọn mất thì phạt = giá sách |
| Tổng phạt | Chỉ đọc | Cộng phạt trễ và phạt hư/mất của các dòng |
| Nút Xác nhận trả | Button | POST `/admin/returns`; thành công → toast, có phạt thì gợi ý sang Thu tiền phạt |

## 9. Thiết kế xử lý: mượn và trả sách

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
    API->>API: AuthJWT + RequireRole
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

## 10. Kiểm thử

Trọng tâm kiểm thử là `LoanService` và phân quyền, vì đó là nơi sai sẽ làm hỏng dữ liệu hoặc lộ chức năng quản trị.

- **Service (Go):** test dạng bảng (table-driven) chạy trên Postgres thật — database `library_test` trong Docker Compose, migrate trước khi chạy, mỗi case chạy trong transaction rồi rollback.
- **API:** `httptest` gọi router thật, kiểm tra mã 401/403 cho từng nhóm route.
- **Frontend:** Vitest cho route guard và `usePermission`; các màn hình kiểm thủ công theo bảng dưới.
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
| TC14 | Phân quyền | `reader` gọi POST `/admin/loans` | 403 |
| TC15 | Phân quyền | `librarian` gọi PUT `/admin/settings` | 403 |
| TC16 | Phân quyền | `librarian` mở `/admin/settings` trên giao diện | Chuyển sang `/403`, menu Quy định không hiện |

## 11. Kế hoạch thực hiện

Chia 4 sprint, mỗi sprint 2 tuần theo Scrum; sprint nào cũng kết thúc bằng một bản chạy được để demo.

| Sprint | Mục tiêu | Kết quả bàn giao |
| --- | --- | --- |
| 1 | Nền tảng | Repo, Docker Compose, migration 14 bảng + seed, đăng nhập JWT, 2 layout Vue + route guard, CRUD thể loại/tác giả/NXB |
| 2 | Sách và độc giả | Tiếp nhận đầu sách + cuốn sách, tra cứu ở khu độc giả, lập/gia hạn/khóa thẻ |
| 3 | Mượn, trả, phạt | Cho mượn, nhận trả, phiếu phạt, phiếu thu, trang Tài khoản của tôi, test TC01–TC12 |
| 4 | Hoàn thiện | Quy định, nhân viên, báo cáo, gia hạn online, test phân quyền, đóng gói 1 file chạy + báo cáo đồ án |

Hồ sơ nộp lấy thẳng từ tài liệu này: đặc tả yêu cầu, sơ đồ use case, ERD + script SQL trong `migrations/`, sơ đồ màn hình + đặc tả, bảng test case, mã nguồn.

## 12. Câu hỏi mở

- Nhóm mấy người và hạn nộp ngày nào? Quyết định giữ 4 sprint hay gộp lại.
- Giảng viên có bắt buộc MySQL/SQL Server không? Đề CNPM gợi ý MySQL/SQLite, bài PTTKHT dùng SQL Server.
- Độc giả có được tự đăng ký tài khoản online không, hay chỉ thủ thư lập thẻ tại quầy?
- Có làm đặt giữ sách (YC14) không? Nếu có, cần thêm bảng `reservations` và luồng báo khi sách được trả.
- Giá trị quy định (tuổi, số sách, số ngày, mức phạt) có phải theo một đề cụ thể của giảng viên không?

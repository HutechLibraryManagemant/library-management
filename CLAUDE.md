# Quy ước dự án

Thiết kế và nghiệp vụ: [docs/DESIGN.md](docs/DESIGN.md). Cách chạy: [README.md](README.md).

## Giao diện (web/): Vben Admin 5 + Ant Design Vue

`web/` là monorepo pnpm của Vben Admin 5.7, chỉ giữ app [`apps/web-antd`](web/apps/web-antd). Code của dự án nằm trong `web/apps/web-antd/src`; `packages/`, `internal/` là lõi Vben.

```bash
cd web && pnpm install && pnpm dev
```

```bash
cd web/apps/web-antd && pnpm exec vue-tsc --noEmit
```

### Bắt buộc dùng component có sẵn, theo thứ tự

1. **Component của Vben** nếu Vben có:

   | Cần | Dùng |
   | --- | --- |
   | Khung trang (tiêu đề, mô tả, nút góc phải) | `Page` (`@vben/common-ui`), slot `extra` |
   | Form | `useVbenForm` (`#/adapter/form`), schema + `rules` (`z` từ `#/adapter/form`) |
   | Bảng danh sách có tìm kiếm / phân trang server | `useVbenVxeGrid` (`#/adapter/vxe-table`), `proxyConfig.ajax.query` trả `{ items, total }` |
   | Hộp thoại, ngăn kéo | `useVbenModal`, `useVbenDrawer` (`@vben/common-ui`) |
   | Lời chào, lối tắt ở trang tổng quan | `WorkbenchHeader`, `WorkbenchQuickNav` |
   | Trang lỗi 403/404 | `Fallback` |
   | Menu tài khoản | `UserDropdown` (`@vben/layouts`) |

2. **Ant Design Vue** (`import { … } from 'ant-design-vue'`) cho phần Vben không có: `Card`, `Descriptions`, `Statistic`, `Tag`, `Alert`, `Empty`, `Popconfirm`, `Tabs`, `InputSearch`, `Select`, `InputNumber`, `DatePicker`, `Table` (bảng nhỏ phía client hoặc sửa ngay trong ô), `message`, `Modal.confirm`…
3. **Chỉ tự viết khi cả hai không có:** bìa sách [`book-cover.vue`](web/apps/web-antd/src/components/book-cover.vue), logo [`brand-mark.vue`](web/apps/web-antd/src/components/brand-mark.vue), [`layouts/reader.vue`](web/apps/web-antd/src/layouts/reader.vue) (khu độc giả), [`layouts/auth.vue`](web/apps/web-antd/src/layouts/auth.vue) (cột trái trang đăng nhập).

Không dùng thẻ form gốc (`<button>`, `<input>`, `<select>`, `<textarea>`).

Trang mẫu nên đọc trước khi viết trang mới: [`views/admin/readers.vue`](web/apps/web-antd/src/views/admin/readers.vue) (bảng VbenVxeGrid có tìm kiếm, Popconfirm), [`views/admin/borrow.vue`](web/apps/web-antd/src/views/admin/borrow.vue) (nghiệp vụ ở quầy: Card, InputSearch, Descriptions, Table), [`views/admin/dashboard.vue`](web/apps/web-antd/src/views/admin/dashboard.vue).

### Quy ước khác

- **Màn hình hẹp (dưới 1024px):** kiểm bằng `useCompact()`. Bảng phải có bản thẻ đi kèm: [`card-list.vue`](web/apps/web-antd/src/components/card-list.vue) (tìm kiếm, phân trang ở server) hoặc [`cards.vue`](web/apps/web-antd/src/components/cards.vue) (dữ liệu có sẵn). Nút chính đặt trong [`action-bar.vue`](web/apps/web-antd/src/components/action-bar.vue), nút Thêm trong [`top-action.vue`](web/apps/web-antd/src/components/top-action.vue). Đừng đổi `tabbar.enable` hay `transition.enable` theo cỡ màn hình: Vben sẽ dựng lại trang và mất dữ liệu đang nhập.
- **Icon:** import component từ `@lucide/vue` (đóng gói vào bản build). Không dùng chuỗi iconify `'lucide:…'` vì chuỗi này tải icon qua mạng lúc chạy.
- **Màu:** token của Vben (`bg-primary`, `text-muted-foreground`, `hsl(var(--destructive))`…) và `--cloth-*`, `--foil`, `--paper` trong [`styles/library.css`](web/apps/web-antd/src/styles/library.css). Không ghi mã màu trong component. Màu chính, màu đỏ son đặt ở [`preferences.ts`](web/apps/web-antd/src/preferences.ts).
- **Font:** Be Vietnam Pro cho giao diện; `font-serif` (Literata) cho tên sách và tiêu đề ở khu độc giả.
- **Class Tailwind trên component antd:** có tác dụng (vd. `<Card class="mt-6">`), vì [`utils/antd-layer.ts`](web/apps/web-antd/src/utils/antd-layer.ts) đưa style của antd vào `@layer ant`, thấp hơn utilities. Đừng gỡ hàm này khỏi `bootstrap.ts`; nếu gỡ, mọi margin/border đặt bằng class trên component antd sẽ bị antd reset về 0.
- **Link:** Ant Design tô màu xanh mọi thẻ `<a>`. `RouterLink` cần màu khác thì đặt class màu, nên kèm `!` cho chắc (vd. `!text-foreground`).
- **Chữ:** tiếng Việt viết thẳng trong component. Chữ của khung Vben lấy từ `packages/locales/src/langs/vi-VN`.
- **Quyền:** trang quản trị khai báo ở [`router/routes/modules/admin.ts`](web/apps/web-antd/src/router/routes/modules/admin.ts), `meta.authority` = mã quyền (khớp `api/internal/domain/perm`). Trong component kiểm bằng `useAuthStore().can('mã')`.
- **API:** thêm hàm vào [`api/library.ts`](web/apps/web-antd/src/api/library.ts). Lỗi API tự hiện `message.error`, trừ lời gọi truyền `silent` (trang tự hiện lỗi tại chỗ bằng `errorMessage(err)`).
- **Đăng nhập:** phiên nằm trong cookie httpOnly; `accessToken` của Vben chỉ là dấu "đã đăng nhập". Xem [`store/auth.ts`](web/apps/web-antd/src/store/auth.ts), [`router/guard.ts`](web/apps/web-antd/src/router/guard.ts).

### Chỗ đã sửa trong lõi Vben (giữ lại khi nâng cấp Vben)

- `packages/effects/access/src/accessible.ts`: tìm khung quản trị theo tên route `Root` (đặt ở `/admin`) thay vì path `/`, vì `/` là khu độc giả.
- `packages/@core/composables/src/use-simple-locale/messages.ts`: thêm `vi-VN` cho nút form, modal.
- `packages/effects/plugins/src/vxe-table/init.ts`: thêm ngôn ngữ `vi-VN` cho vxe-table.
- `packages/locales/src/langs/vi-VN/`: bản dịch tiếng Việt của khung Vben (file mới).

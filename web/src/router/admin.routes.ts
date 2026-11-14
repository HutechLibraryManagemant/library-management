import {
  BookDownIcon,
  BookmarkIcon,
  BookOpenIcon,
  BookUpIcon,
  ChartColumnIcon,
  IdCardIcon,
  LayoutDashboardIcon,
  ListTreeIcon,
  SettingsIcon,
  ShieldCheckIcon,
  UserCogIcon,
  UsersIcon,
  WalletIcon,
} from '@lucide/vue'
import type { RouteRecordRaw } from 'vue-router'

// Khu quản trị: cấp cha cần admin:access, mỗi trang con cần thêm quyền riêng.
// Mỗi route con có title + icon cũng là một mục trên sidebar (lọc theo quyền).
export const adminRoutes: RouteRecordRaw[] = [
  {
    path: '/admin',
    component: () => import('@/layouts/AdminLayout.vue'),
    meta: { permission: 'admin:access' },
    children: [
      { path: '', name: 'admin.dashboard', component: () => import('@/pages/admin/DashboardPage.vue'),
        meta: { title: 'Dashboard', icon: LayoutDashboardIcon } },
      { path: 'loans/borrow', name: 'admin.borrow', component: () => import('@/pages/admin/BorrowPage.vue'),
        meta: { title: 'Cho mượn sách', icon: BookUpIcon, permission: 'loan:create' } },
      { path: 'loans/return', name: 'admin.return', component: () => import('@/pages/admin/ReturnPage.vue'),
        meta: { title: 'Nhận trả sách', icon: BookDownIcon, permission: 'loan:return' } },
      { path: 'reservations', name: 'admin.reservations', component: () => import('@/pages/admin/ReservationsPage.vue'),
        meta: { title: 'Đặt giữ', icon: BookmarkIcon, permission: 'loan:create' } },
      { path: 'payments', name: 'admin.payments', component: () => import('@/pages/admin/PaymentsPage.vue'),
        meta: { title: 'Thu tiền phạt', icon: WalletIcon, permission: 'fine:collect' } },
      { path: 'readers', name: 'admin.readers', component: () => import('@/pages/admin/ReadersPage.vue'),
        meta: { title: 'Độc giả', icon: UsersIcon, permission: 'reader:read' } },
      { path: 'readers/new', name: 'admin.readers.new', component: () => import('@/pages/admin/CreateCardPage.vue'),
        meta: { title: 'Lập thẻ độc giả', icon: IdCardIcon, permission: 'reader:create' } },
      { path: 'books', name: 'admin.books', component: () => import('@/pages/admin/BooksPage.vue'),
        meta: { title: 'Quản lý sách', icon: BookOpenIcon, permission: 'book:manage' } },
      { path: 'catalog', name: 'admin.catalog', component: () => import('@/pages/admin/CatalogPage.vue'),
        meta: { title: 'Danh mục', icon: ListTreeIcon, permission: 'catalog:manage' } },
      { path: 'reports', name: 'admin.reports', component: () => import('@/pages/admin/ReportsPage.vue'),
        meta: { title: 'Báo cáo', icon: ChartColumnIcon, permission: 'report:view' } },
      { path: 'settings', name: 'admin.settings', component: () => import('@/pages/admin/SettingsPage.vue'),
        meta: { title: 'Quy định', icon: SettingsIcon, permission: 'setting:read' } },
      { path: 'staff', name: 'admin.staff', component: () => import('@/pages/admin/StaffPage.vue'),
        meta: { title: 'Nhân viên', icon: UserCogIcon, permission: 'user:manage' } },
      { path: 'roles', name: 'admin.roles', component: () => import('@/pages/admin/RolesPage.vue'),
        meta: { title: 'Vai trò & quyền', icon: ShieldCheckIcon, permission: 'role:manage' } },
    ],
  },
]

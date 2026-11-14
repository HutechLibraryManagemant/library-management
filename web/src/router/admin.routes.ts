import {
  BookDownIcon,
  BookOpenIcon,
  BookUpIcon,
  ChartColumnIcon,
  IdCardIcon,
  LayoutDashboardIcon,
  SettingsIcon,
  ShieldCheckIcon,
  UserCogIcon,
  UsersIcon,
  WalletIcon,
} from '@lucide/vue'
import type { RouteRecordRaw } from 'vue-router'

const Placeholder = () => import('@/pages/PlaceholderPage.vue')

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
      { path: 'books', name: 'admin.books', component: Placeholder,
        meta: { title: 'Quản lý sách', icon: BookOpenIcon, permission: 'book:manage', sprint: 2 } },
      { path: 'readers', name: 'admin.readers', component: Placeholder,
        meta: { title: 'Độc giả', icon: UsersIcon, permission: 'reader:read', sprint: 2 } },
      { path: 'readers/new', name: 'admin.readers.new', component: Placeholder,
        meta: { title: 'Lập thẻ độc giả', icon: IdCardIcon, permission: 'reader:create', sprint: 2 } },
      { path: 'loans/borrow', name: 'admin.borrow', component: Placeholder,
        meta: { title: 'Cho mượn sách', icon: BookUpIcon, permission: 'loan:create', sprint: 3 } },
      { path: 'loans/return', name: 'admin.return', component: Placeholder,
        meta: { title: 'Nhận trả sách', icon: BookDownIcon, permission: 'loan:return', sprint: 3 } },
      { path: 'payments', name: 'admin.payments', component: Placeholder,
        meta: { title: 'Thu tiền phạt', icon: WalletIcon, permission: 'fine:collect', sprint: 3 } },
      { path: 'reports', name: 'admin.reports', component: Placeholder,
        meta: { title: 'Báo cáo', icon: ChartColumnIcon, permission: 'report:view', sprint: 4 } },
      { path: 'settings', name: 'admin.settings', component: Placeholder,
        meta: { title: 'Quy định', icon: SettingsIcon, permission: 'setting:read', sprint: 4 } },
      { path: 'staff', name: 'admin.staff', component: Placeholder,
        meta: { title: 'Nhân viên', icon: UserCogIcon, permission: 'user:manage', sprint: 4 } },
      { path: 'roles', name: 'admin.roles', component: Placeholder,
        meta: { title: 'Vai trò & quyền', icon: ShieldCheckIcon, permission: 'role:manage', sprint: 4 } },
    ],
  },
]

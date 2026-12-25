import type { RouteRecordRaw } from 'vue-router';

import {
  ArrowLeftRight,
  BookDown,
  Bookmark,
  BookOpen,
  BookUp,
  ChartColumn,
  IdCard,
  LayoutDashboard,
  Library,
  ListTree,
  Settings,
  Settings2,
  ShieldCheck,
  UserCog,
  Users,
  Wallet,
} from '@lucide/vue';

/**
 * Trang quản trị. meta.authority = mã quyền (khớp api/internal/domain/perm); route nào tài khoản
 * không có quyền thì không được gắn vào router và không hiện trên menu. Nhóm cha mang hợp các
 * mã quyền của trang con để nhóm ẩn luôn khi không còn trang con nào.
 */
const routes: RouteRecordRaw[] = [
  {
    component: () => import('#/views/admin/dashboard.vue'),
    meta: { affixTab: true, authority: ['admin:access'], icon: LayoutDashboard, order: -1, title: 'Tổng quan' },
    name: 'AdminDashboard',
    path: '/admin/dashboard',
  },
  {
    // Chỉ điện thoại và máy tính bảng dùng (thay cho sidebar), nên không hiện trong sidebar
    component: () => import('#/views/admin/menu.vue'),
    meta: { authority: ['admin:access'], hideInMenu: true, hideInTab: true, title: 'Menu' },
    name: 'AdminMenu',
    path: '/admin/menu',
  },
  {
    children: [
      {
        component: () => import('#/views/admin/borrow.vue'),
        meta: { authority: ['loan:create'], icon: BookUp, title: 'Cho mượn sách' },
        name: 'AdminBorrow',
        path: '/admin/loans/borrow',
      },
      {
        component: () => import('#/views/admin/return.vue'),
        meta: { authority: ['loan:return'], icon: BookDown, title: 'Nhận trả sách' },
        name: 'AdminReturn',
        path: '/admin/loans/return',
      },
      {
        component: () => import('#/views/admin/reservations.vue'),
        meta: { authority: ['loan:create'], icon: Bookmark, title: 'Đặt giữ' },
        name: 'AdminReservations',
        path: '/admin/reservations',
      },
      {
        component: () => import('#/views/admin/payments.vue'),
        meta: { authority: ['fine:collect'], icon: Wallet, title: 'Thu tiền phạt' },
        name: 'AdminPayments',
        path: '/admin/payments',
      },
    ],
    meta: { authority: ['loan:create', 'loan:return', 'fine:collect'], icon: ArrowLeftRight, order: 1, title: 'Lưu thông' },
    name: 'AdminCirculation',
    path: '/admin/circulation',
  },
  {
    children: [
      {
        component: () => import('#/views/admin/readers.vue'),
        meta: { authority: ['reader:read'], icon: Users, title: 'Danh sách độc giả' },
        name: 'AdminReaders',
        path: '/admin/readers',
      },
      {
        component: () => import('#/views/admin/create-card.vue'),
        meta: { authority: ['reader:create'], icon: IdCard, title: 'Lập thẻ độc giả' },
        name: 'AdminCreateCard',
        path: '/admin/readers/new',
      },
    ],
    meta: { authority: ['reader:read', 'reader:create'], icon: Users, order: 2, title: 'Độc giả' },
    name: 'AdminReaderGroup',
    path: '/admin/reader-group',
  },
  {
    children: [
      {
        component: () => import('#/views/admin/books/index.vue'),
        meta: { authority: ['book:manage'], icon: BookOpen, title: 'Quản lý sách' },
        name: 'AdminBooks',
        path: '/admin/books',
      },
      {
        component: () => import('#/views/admin/catalog/index.vue'),
        meta: { authority: ['catalog:manage'], icon: ListTree, title: 'Danh mục' },
        name: 'AdminCatalog',
        path: '/admin/catalog',
      },
    ],
    meta: { authority: ['book:manage', 'catalog:manage'], icon: Library, order: 3, title: 'Kho sách' },
    name: 'AdminStock',
    path: '/admin/stock',
  },
  {
    children: [
      {
        component: () => import('#/views/admin/reports.vue'),
        meta: { authority: ['report:view'], icon: ChartColumn, title: 'Báo cáo' },
        name: 'AdminReports',
        path: '/admin/reports',
      },
      {
        component: () => import('#/views/admin/settings.vue'),
        meta: { authority: ['setting:read'], icon: Settings, title: 'Quy định' },
        name: 'AdminSettings',
        path: '/admin/settings',
      },
      {
        component: () => import('#/views/admin/staff.vue'),
        meta: { authority: ['user:manage'], icon: UserCog, title: 'Nhân viên' },
        name: 'AdminStaff',
        path: '/admin/staff',
      },
      {
        component: () => import('#/views/admin/roles.vue'),
        meta: { authority: ['role:manage'], icon: ShieldCheck, title: 'Vai trò & quyền' },
        name: 'AdminRoles',
        path: '/admin/roles',
      },
    ],
    meta: {
      authority: ['report:view', 'setting:read', 'user:manage', 'role:manage'],
      icon: Settings2,
      order: 4,
      title: 'Quản lý',
    },
    name: 'AdminManage',
    path: '/admin/manage',
  },
];

export default routes;

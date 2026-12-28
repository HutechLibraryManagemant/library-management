import type { RouteRecordRaw } from 'vue-router';

/**
 * Khu độc giả và trang đổi mật khẩu: không nằm trong khung quản trị.
 * meta.ignoreAccess = xem được khi chưa đăng nhập; meta.authority = mã quyền cần có (guard kiểm).
 */
export const staticRoutes: RouteRecordRaw[] = [
  {
    children: [
      {
        component: () => import('#/views/reader/home.vue'),
        meta: { ignoreAccess: true, title: 'Trang chủ' },
        name: 'Home',
        path: '',
      },
      {
        component: () => import('#/views/reader/search.vue'),
        meta: { ignoreAccess: true, title: 'Tra cứu sách' },
        name: 'Search',
        path: 'tra-cuu',
      },
      {
        component: () => import('#/views/reader/book-detail.vue'),
        meta: { ignoreAccess: true, title: 'Chi tiết sách' },
        name: 'BookDetail',
        path: 'books/:id',
      },
      {
        component: () => import('#/views/reader/payment-result.vue'),
        meta: { ignoreAccess: true, title: 'Kết quả thanh toán' },
        name: 'PaymentResult',
        path: 'thanh-toan/ket-qua',
      },
      {
        component: () => import('#/views/reader/payment-mock.vue'),
        meta: { ignoreAccess: true, title: 'VNPay giả lập' },
        name: 'PaymentMock',
        path: 'thanh-toan/vnpay-gia-lap',
      },
      {
        component: () => import('#/views/reader/my-account.vue'),
        meta: { authority: ['self:read'], title: 'Tài khoản của tôi' },
        name: 'MyAccount',
        path: 'me',
      },
    ],
    component: () => import('#/layouts/reader.vue'),
    meta: { hideInMenu: true, title: 'Thư viện' },
    name: 'Reader',
    path: '/',
  },
  {
    children: [
      {
        component: () => import('#/views/_core/authentication/change-password.vue'),
        meta: { title: 'Đổi mật khẩu' },
        name: 'ChangePassword',
        path: '',
      },
    ],
    component: () => import('#/layouts/auth.vue'),
    meta: { hideInMenu: true, title: 'Đổi mật khẩu' },
    name: 'ChangePasswordLayout',
    path: '/doi-mat-khau',
  },
];

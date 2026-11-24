import type { RouteRecordRaw } from 'vue-router';

import { LOGIN_PATH } from '@vben/constants';
import { preferences } from '@vben/preferences';

const BasicLayout = () => import('#/layouts/basic.vue');
const AuthPageLayout = () => import('#/layouts/auth.vue');

/** 404 cho mọi đường dẫn không khớp */
const fallbackNotFoundRoute: RouteRecordRaw = {
  component: () => import('#/views/_core/fallback/not-found.vue'),
  meta: { hideInBreadcrumb: true, hideInMenu: true, hideInTab: true, title: 'Không tìm thấy trang' },
  name: 'FallbackNotFound',
  path: '/:path(.*)*',
};

/** Route lõi: không qua kiểm tra quyền của guard */
const coreRoutes: RouteRecordRaw[] = [
  /**
   * Khung quản trị của Vben (sidebar, tab). Các trang quản trị (modules/admin.ts) được gắn vào
   * đây sau khi lọc theo quyền. Đặt ở /admin để khu độc giả dùng được "/".
   */
  {
    children: [],
    component: BasicLayout,
    meta: { hideInBreadcrumb: true, title: 'Quản trị' },
    name: 'Root',
    path: '/admin',
    redirect: preferences.app.defaultHomePath,
  },
  {
    children: [
      {
        component: () => import('#/views/_core/authentication/login.vue'),
        meta: { title: 'Đăng nhập' },
        name: 'Login',
        path: 'login',
      },
      {
        component: () => import('#/views/_core/authentication/register.vue'),
        meta: { title: 'Đăng ký' },
        name: 'Register',
        path: 'register',
      },
    ],
    component: AuthPageLayout,
    meta: { hideInTab: true, title: 'Đăng nhập' },
    name: 'Authentication',
    path: '/auth',
    redirect: LOGIN_PATH,
  },
  {
    component: () => import('#/views/_core/fallback/forbidden.vue'),
    meta: { hideInMenu: true, hideInTab: true, title: 'Không có quyền' },
    name: 'Forbidden',
    path: '/403',
  },
];

export { coreRoutes, fallbackNotFoundRoute };

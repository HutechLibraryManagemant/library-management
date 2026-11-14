import type { RouteRecordRaw } from 'vue-router'

export const publicRoutes: RouteRecordRaw[] = [
  {
    path: '/login',
    component: () => import('@/layouts/AuthLayout.vue'),
    children: [
      { path: '', name: 'login', component: () => import('@/pages/auth/LoginPage.vue'), meta: { title: 'Đăng nhập' } },
    ],
  },
  {
    path: '/doi-mat-khau',
    component: () => import('@/layouts/AuthLayout.vue'),
    children: [
      { path: '', name: 'change-password', component: () => import('@/pages/auth/ChangePasswordPage.vue'),
        meta: { title: 'Đổi mật khẩu', requiresAuth: true } },
    ],
  },
  { path: '/403', name: 'forbidden', component: () => import('@/pages/ForbiddenPage.vue'), meta: { title: 'Không có quyền' } },
  { path: '/:pathMatch(.*)*', name: 'not-found', component: () => import('@/pages/NotFoundPage.vue'), meta: { title: 'Không tìm thấy' } },
]

import type { RouteRecordRaw } from 'vue-router'

// Khu độc giả: trang công khai + "Tài khoản của tôi" (self:read)
export const userRoutes: RouteRecordRaw[] = [
  {
    path: '/',
    component: () => import('@/layouts/UserLayout.vue'),
    children: [
      { path: '', name: 'home', component: () => import('@/pages/user/HomePage.vue'), meta: { title: 'Tra cứu sách' } },
      { path: 'books/:id', name: 'book-detail', component: () => import('@/pages/user/BookDetailPage.vue'),
        meta: { title: 'Chi tiết sách' } },
      { path: 'me', name: 'me', component: () => import('@/pages/user/MyAccountPage.vue'),
        meta: { title: 'Tài khoản của tôi', permission: 'self:read' } },
    ],
  },
]

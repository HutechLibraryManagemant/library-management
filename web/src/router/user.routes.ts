import type { RouteRecordRaw } from 'vue-router'

const Placeholder = () => import('@/pages/PlaceholderPage.vue')

// Khu độc giả: trang công khai + "Tài khoản của tôi" (self:read)
export const userRoutes: RouteRecordRaw[] = [
  {
    path: '/',
    component: () => import('@/layouts/UserLayout.vue'),
    children: [
      { path: '', name: 'home', component: () => import('@/pages/user/HomePage.vue'), meta: { title: 'Tra cứu sách' } },
      { path: 'books/:id', name: 'book-detail', component: Placeholder, meta: { title: 'Chi tiết sách', sprint: 2 } },
      { path: 'me', name: 'me', component: Placeholder, meta: { title: 'Tài khoản của tôi', permission: 'self:read', sprint: 3 } },
    ],
  },
]

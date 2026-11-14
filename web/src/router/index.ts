import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { adminRoutes } from './admin.routes'
import { checkAccess } from './guard'
import { publicRoutes } from './public.routes'
import { userRoutes } from './user.routes'

const router = createRouter({
  history: createWebHistory(),
  routes: [...userRoutes, ...adminRoutes, ...publicRoutes],
})

// Chặn route theo quyền để giao diện mượt; quyền thật do API Go kiểm tra.
router.beforeEach(async (to) => {
  const auth = useAuthStore()
  if (!auth.loaded) await auth.fetchMe()

  const access = checkAccess(to.matched, auth.user !== null, auth.can)
  if (access === 'login') return { name: 'login', query: { redirect: to.fullPath } }
  if (access === 'forbidden') return { name: 'forbidden' }

  // Tài khoản mới (mật khẩu tạm) phải đổi mật khẩu trước khi dùng
  if (auth.user?.must_change_password && to.name !== 'change-password') return { name: 'change-password' }
})

export default router

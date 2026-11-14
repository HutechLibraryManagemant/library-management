import axios from 'axios'
import type { Router } from 'vue-router'
import { toast } from 'vue-sonner'
import { useAuthStore } from '@/stores/auth'

export const http = axios.create({ baseURL: '/api/v1', withCredentials: true })

/** Lấy message tiếng Việt từ {"error": {"code", "message"}} của API */
export function errorMessage(err: unknown): string {
  if (axios.isAxiosError(err)) {
    return err.response?.data?.error?.message ?? 'Không kết nối được máy chủ'
  }
  return 'Có lỗi xảy ra'
}

export function setupInterceptors(router: Router) {
  http.interceptors.response.use(undefined, async (err) => {
    const status = err.response?.status
    const url: string = err.config?.url ?? ''
    const auth = useAuthStore()

    if (status === 401 && !url.startsWith('/auth/')) {
      auth.clear()
      await router.push({ name: 'login', query: { redirect: router.currentRoute.value.fullPath } })
    } else if (status === 403) {
      await auth.fetchMe() // quyền có thể vừa bị thu hồi: dựng lại menu
      await router.push({ name: 'forbidden' })
    } else if (status === 422) {
      toast.error(errorMessage(err))
    }
    return Promise.reject(err)
  })
}

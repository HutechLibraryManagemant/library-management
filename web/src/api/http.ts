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

/** Mã lỗi nghiệp vụ, ví dụ CARD_EXPIRED */
export function errorCode(err: unknown): string | undefined {
  return axios.isAxiosError(err) ? err.response?.data?.error?.code : undefined
}

/** Hiện lỗi API bằng toast (bỏ qua 401/403 vì interceptor đã chuyển trang) */
export function notifyError(err: unknown) {
  const status = axios.isAxiosError(err) ? err.response?.status : undefined
  if (status !== 401 && status !== 403) toast.error(errorMessage(err))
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
    }
    return Promise.reject(err)
  })
}

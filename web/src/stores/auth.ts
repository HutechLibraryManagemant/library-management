import { defineStore } from 'pinia'
import { ref } from 'vue'
import { http } from '@/api/http'
import type { MeResponse, Permission, User } from '@/types/auth'

export const useAuthStore = defineStore('auth', () => {
  const user = ref<User | null>(null)
  const roles = ref<string[]>([])
  const permissions = ref(new Set<Permission>())
  const loaded = ref(false)

  function can(code: Permission) {
    return permissions.value.has(code)
  }

  function clear() {
    user.value = null
    roles.value = []
    permissions.value = new Set()
  }

  async function fetchMe() {
    try {
      const { data } = await http.get<MeResponse>('/auth/me')
      user.value = data.user
      roles.value = data.roles
      permissions.value = new Set(data.permissions)
    } catch {
      clear()
    }
    loaded.value = true
  }

  async function login(email: string, password: string) {
    await http.post('/auth/login', { email, password })
    await fetchMe()
  }

  async function logout() {
    await http.post('/auth/logout').catch(() => undefined)
    clear()
  }

  return { user, roles, permissions, loaded, can, clear, fetchMe, login, logout }
})

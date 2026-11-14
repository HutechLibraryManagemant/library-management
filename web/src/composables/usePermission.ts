import { useAuthStore } from '@/stores/auth'
import type { Permission } from '@/types/auth'

/** Dùng trong template: v-if="can('setting:update')" */
export function usePermission() {
  const auth = useAuthStore()
  return { can: (code: Permission) => auth.can(code) }
}

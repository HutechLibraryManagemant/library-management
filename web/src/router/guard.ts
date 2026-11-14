import type { RouteMeta } from 'vue-router'
import type { Permission } from '@/types/auth'

export type Access = 'allow' | 'login' | 'forbidden'

/**
 * Quyết định truy cập cho các route khớp (cha → con).
 * Cần đăng nhập nếu bất kỳ cấp nào có requiresAuth hoặc permission;
 * mọi cấp có permission đều phải được phép.
 */
export function checkAccess(
  matched: { meta: RouteMeta }[],
  loggedIn: boolean,
  can: (code: Permission) => boolean,
): Access {
  const needsLogin = matched.some(r => r.meta.requiresAuth || r.meta.permission)
  if (needsLogin && !loggedIn) return 'login'
  const allowed = matched.every(r => !r.meta.permission || can(r.meta.permission))
  return allowed ? 'allow' : 'forbidden'
}

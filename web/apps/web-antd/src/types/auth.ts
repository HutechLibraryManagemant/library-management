// Khớp api/internal/domain/perm/perm.go
export type Permission =
  | 'self:read'
  | 'self:renew'
  | 'self:reserve'
  | 'admin:access'
  | 'book:manage'
  | 'catalog:manage'
  | 'reader:read'
  | 'reader:create'
  | 'card:manage'
  | 'loan:create'
  | 'loan:return'
  | 'fine:collect'
  | 'report:view'
  | 'setting:read'
  | 'setting:update'
  | 'user:manage'
  | 'role:manage'

export interface User {
  id: number
  email: string
  full_name: string
  must_change_password: boolean
}

export interface MeResponse {
  user: User
  roles: string[]
  permissions: Permission[]
}

import { describe, expect, it } from 'vitest'
import type { Permission } from '@/types/auth'
import { checkAccess } from './guard'

const canOnly = (...codes: Permission[]) => (code: Permission) => codes.includes(code)

const adminArea = { meta: { permission: 'admin:access' as const } }
const settingsPage = { meta: { permission: 'setting:read' as const } }
const publicPage = { meta: {} }

describe('checkAccess', () => {
  it('trang công khai không cần đăng nhập', () => {
    expect(checkAccess([publicPage], false, canOnly())).toBe('allow')
  })

  it('trang cần quyền mà chưa đăng nhập thì về đăng nhập', () => {
    expect(checkAccess([adminArea, settingsPage], false, canOnly())).toBe('login')
  })

  it('độc giả vào khu quản trị bị chặn', () => {
    expect(checkAccess([adminArea], true, canOnly('self:read'))).toBe('forbidden')
  })

  it('có quyền cấp cha nhưng thiếu quyền cấp con vẫn bị chặn', () => {
    expect(checkAccess([adminArea, settingsPage], true, canOnly('admin:access'))).toBe('forbidden')
  })

  it('đủ quyền mọi cấp thì vào được', () => {
    expect(checkAccess([adminArea, settingsPage], true, canOnly('admin:access', 'setting:read'))).toBe('allow')
  })

  it('requiresAuth không kèm quyền chỉ cần đăng nhập', () => {
    expect(checkAccess([{ meta: { requiresAuth: true } }], true, canOnly())).toBe('allow')
  })
})

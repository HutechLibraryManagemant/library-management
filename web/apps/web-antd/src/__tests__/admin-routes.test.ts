import type { RouteRecordRaw } from 'vue-router';

import { describe, expect, it } from 'vitest';

import routes from '../router/routes/modules/admin';

/** Khớp api/internal/domain/perm/perm.go */
const PERMISSIONS = [
  'self:read',
  'self:renew',
  'self:reserve',
  'admin:access',
  'book:manage',
  'catalog:manage',
  'reader:read',
  'reader:create',
  'card:manage',
  'loan:create',
  'loan:return',
  'fine:collect',
  'report:view',
  'setting:read',
  'setting:update',
  'user:manage',
  'role:manage',
];

const authority = (r: RouteRecordRaw) => (r.meta?.authority ?? []) as string[];
const groups = routes.filter((r) => r.children?.length);
const pages = routes.flatMap((r) => (r.children?.length ? r.children : [r]));

describe('route khu quản trị', () => {
  it('mọi trang đều khai báo mã quyền có thật', () => {
    for (const page of pages) {
      expect(authority(page).length, String(page.name)).toBeGreaterThan(0);
      for (const code of authority(page)) expect(PERMISSIONS, String(page.name)).toContain(code);
    }
  });

  it('nhóm menu mang đúng hợp mã quyền của các trang con, để nhóm ẩn khi không còn trang nào', () => {
    for (const group of groups) {
      const fromChildren = new Set(group.children!.flatMap(authority));
      expect(new Set(authority(group)), String(group.name)).toEqual(fromChildren);
    }
  });

  it('mọi trang nằm dưới /admin, tên route không trùng', () => {
    for (const page of pages) expect(page.path.startsWith('/admin/'), page.path).toBe(true);
    const names = pages.map((p) => p.name);
    expect(new Set(names).size).toBe(names.length);
  });
});

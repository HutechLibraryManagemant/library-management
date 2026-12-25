import type { Permission } from '../types/auth';

import { describe, expect, it } from 'vitest';

import { adminMenuGroups, adminTabs } from '../router/nav';
import routes from '../router/routes/modules/admin';

const canOnly = (...codes: Permission[]) => (code: Permission) => codes.includes(code);
const canAll = () => true;
const names = (items: { name: string }[]) => items.map((i) => i.name);
const menuNames = (can: (code: Permission) => boolean) => adminMenuGroups(can).flatMap((g) => names(g.items));

describe('điều hướng khu quản trị trên màn hình hẹp', () => {
  it('đủ quyền: Tổng quan, Cho mượn, Nhận trả, Độc giả, Menu', () => {
    expect(adminTabs(canAll).map((t) => t.label)).toEqual(['Tổng quan', 'Cho mượn', 'Nhận trả', 'Độc giả', 'Menu']);
  });

  it('thu ngân chỉ thấy trang mình có quyền, trang thu tiền lên thanh', () => {
    const can = canOnly('admin:access', 'reader:read', 'fine:collect');
    expect(names(adminTabs(can))).toEqual(['AdminDashboard', 'AdminReaders', 'AdminPayments', 'AdminMenu']);
    expect(menuNames(can)).toEqual([]);
  });

  it('mọi trang quản trị đều vào được từ thanh hoặc trang Menu, không trang nào lặp', () => {
    const pages = routes.flatMap((r) => (r.children?.length ? r.children : [r])).map((p) => String(p.name));
    expect([...names(adminTabs(canAll)), ...menuNames(canAll)].toSorted()).toEqual(pages.toSorted());
  });
});

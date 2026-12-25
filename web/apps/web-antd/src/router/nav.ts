import type { Component } from 'vue';
import type { RouteRecordRaw } from 'vue-router';

import type { Permission } from '#/types/auth';

import { Menu } from '@lucide/vue';

import routes from './routes/modules/admin';

/** Một mục trên thanh điều hướng gọn (điện thoại, máy tính bảng) hoặc trang Menu */
export interface NavItem {
  icon: Component;
  label: string;
  /** tên route */
  name: string;
}

export interface NavGroup {
  items: NavItem[];
  title: string;
}

type Can = (code: Permission) => boolean;

const MENU: NavItem = { icon: Menu, label: 'Menu', name: 'AdminMenu' };

/** Trang được chọn lên thanh, việc hay làm ở quầy đứng trước; nhãn ngắn để vừa một dòng */
const TAB_LABELS = [
  ['AdminBorrow', 'Cho mượn'],
  ['AdminReturn', 'Nhận trả'],
  ['AdminReaders', 'Độc giả'],
  ['AdminPayments', 'Thu tiền'],
  ['AdminBooks', 'Kho sách'],
  ['AdminReports', 'Báo cáo'],
];

const allowed = (route: RouteRecordRaw, can: Can) =>
  ((route.meta?.authority ?? []) as Permission[]).some((code) => can(code));

const toItem = (route: RouteRecordRaw, label = String(route.meta?.title)): NavItem => ({
  icon: route.meta?.icon as Component,
  label,
  name: String(route.name),
});

/** Thanh điều hướng: Tổng quan, tối đa 3 trang tài khoản có quyền, rồi Menu */
export function adminTabs(can: Can): NavItem[] {
  const pages = routes.flatMap((r) => r.children ?? []);
  const picked = TAB_LABELS.flatMap(([name, label]) =>
    pages.filter((p) => p.name === name && allowed(p, can)).map((p) => toItem(p, label)),
  ).slice(0, 3);
  const dashboard = routes.filter((r) => r.name === 'AdminDashboard').map((r) => toItem(r));
  return [...dashboard, ...picked, MENU];
}

/** Trang Menu: các trang còn lại, giữ nhóm và thứ tự của sidebar */
export function adminMenuGroups(can: Can): NavGroup[] {
  const onTabs = new Set(adminTabs(can).map((t) => t.name));
  return routes
    .map((group) => ({
      items: (group.children ?? []).filter((p) => allowed(p, can) && !onTabs.has(String(p.name))).map((p) => toItem(p)),
      title: String(group.meta?.title),
    }))
    .filter((group) => group.items.length > 0);
}

import type { RouteRecordRaw } from 'vue-router';

import { mergeRouteModules, traverseTreeValues } from '@vben/utils';

import { coreRoutes, fallbackNotFoundRoute } from './core';
import { staticRoutes } from './static';

const dynamicRouteFiles = import.meta.glob('./modules/**/*.ts', { eager: true });

/** Trang quản trị, lọc theo quyền rồi gắn vào route Root (/admin) */
const accessRoutes: RouteRecordRaw[] = mergeRouteModules(dynamicRouteFiles);

/** Route nạp sẵn khi khởi động */
const routes: RouteRecordRaw[] = [...coreRoutes, ...staticRoutes, fallbackNotFoundRoute];

/** Tên route lõi: guard bỏ qua kiểm tra quyền */
const coreRouteNames = traverseTreeValues(coreRoutes, (route) => route.name);

export { accessRoutes, coreRouteNames, routes };

import type { RouteLocationNormalized, Router } from 'vue-router';

import { LOGIN_PATH } from '@vben/constants';
import { preferences } from '@vben/preferences';
import { useAccessStore, useUserStore } from '@vben/stores';
import { startProgress, stopProgress } from '@vben/utils';

import { accessRoutes, coreRouteNames } from '#/router/routes';
import { useAuthStore } from '#/store';

import { generateAccess } from './access';

/** Thanh tiến trình khi chuyển trang */
function setupCommonGuard(router: Router) {
  const loadedPaths = new Set<string>();

  router.beforeEach((to) => {
    to.meta.loaded = loadedPaths.has(to.path);
    if (!to.meta.loaded && preferences.transition.progress) {
      void startProgress();
    }
    return true;
  });

  router.afterEach((to) => {
    loadedPaths.add(to.path);
    if (preferences.transition.progress) {
      void stopProgress();
    }
  });
}

function toLogin(to: RouteLocationNormalized) {
  return {
    path: LOGIN_PATH,
    query: to.fullPath === '/' ? {} : { redirect: encodeURIComponent(to.fullPath) },
    replace: true,
  };
}

/** Đăng nhập, dựng menu theo quyền, chặn trang không đủ quyền */
function setupAccessGuard(router: Router) {
  router.beforeEach(async (to, from) => {
    const accessStore = useAccessStore();
    const userStore = useUserStore();
    const authStore = useAuthStore();

    // Route lõi (đăng nhập, đăng ký, 403, khung /admin): không kiểm quyền
    if (coreRouteNames.includes(to.name)) {
      if ((to.path === LOGIN_PATH || to.name === 'Register') && accessStore.accessToken) {
        return decodeURIComponent((to.query?.redirect as string) || userStore.userInfo?.homePath || '/');
      }
      return true;
    }

    // Chưa đăng nhập: chỉ vào được trang công khai
    if (!accessStore.accessToken) {
      return to.meta.ignoreAccess ? true : toLogin(to);
    }

    // Lần đầu sau khi đăng nhập / tải lại trang: nạp quyền, gắn trang quản trị vào router
    if (!accessStore.isAccessChecked) {
      try {
        // Luôn hỏi lại server: quyền có thể vừa bị đổi hoặc thu hồi
        await authStore.fetchUserInfo();
      } catch {
        // Cookie hết hạn hoặc tài khoản bị khóa: coi như chưa đăng nhập
        accessStore.setAccessToken(null);
        return to.meta.ignoreAccess ? true : toLogin(to);
      }

      // "vai trò" Vben dùng để lọc route chính là danh sách mã quyền
      const { accessibleMenus, accessibleRoutes } = await generateAccess({
        roles: accessStore.accessCodes,
        router,
        routes: accessRoutes,
      });
      accessStore.setAccessMenus(accessibleMenus);
      accessStore.setAccessRoutes(accessibleRoutes);
      accessStore.setIsAccessChecked(true);

      const redirect = (from.query.redirect as string | undefined) ?? to.fullPath;
      return { ...router.resolve(decodeURIComponent(redirect)), replace: true };
    }

    // Tài khoản dùng mật khẩu tạm phải đổi trước khi làm việc khác
    if (userStore.userInfo?.mustChangePassword && to.name !== 'ChangePassword') {
      return { name: 'ChangePassword', replace: true };
    }

    // Khu quản trị cần admin:access; route có meta.authority cần ít nhất một mã trong đó
    const codes = accessStore.accessCodes;
    const authority = to.meta.authority as string[] | undefined;
    if (
      (to.path.startsWith('/admin') && !codes.includes('admin:access')) ||
      (authority && !authority.some((code) => codes.includes(code)))
    ) {
      return { name: 'Forbidden', replace: true };
    }
    return true;
  });
}

function createRouterGuard(router: Router) {
  setupCommonGuard(router);
  setupAccessGuard(router);
}

export { createRouterGuard };

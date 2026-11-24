import type { UserInfo } from '@vben/types';

import type { Permission } from '#/types/auth';
import type { ReaderInput } from '#/types/models';

import { ref } from 'vue';
import { useRouter } from 'vue-router';

import { LOGIN_PATH } from '@vben/constants';
import { resetAllStores, useAccessStore, useUserStore } from '@vben/stores';

import { notification } from 'ant-design-vue';
import { defineStore } from 'pinia';

import { getMeApi, loginApi, logoutApi, registerApi } from '#/api/auth';
import { formatDate, roleLabel } from '#/utils/format';

/**
 * Phiên đăng nhập nằm trong cookie httpOnly do API Go đặt. accessToken của Vben chỉ là
 * dấu "đã đăng nhập" để guard và layout của Vben hoạt động; quyền thật lấy từ /auth/me.
 */
const SESSION_MARK = 'cookie';

export const useAuthStore = defineStore('auth', () => {
  const accessStore = useAccessStore();
  const userStore = useUserStore();
  const router = useRouter();

  const loginLoading = ref(false);

  /** Tài khoản đang đăng nhập có mã quyền này không */
  function can(code: Permission) {
    return accessStore.accessCodes.includes(code);
  }

  /** Nạp tài khoản + mã quyền từ API vào store của Vben */
  async function fetchUserInfo() {
    const me = await getMeApi();
    const isStaff = me.permissions.includes('admin:access');
    const userInfo: UserInfo = {
      avatar: '',
      desc: me.roles.map((r) => roleLabel[r] ?? r).join(', '),
      homePath: isStaff ? '/admin/dashboard' : '/',
      mustChangePassword: me.user.must_change_password,
      realName: me.user.full_name,
      roles: me.roles,
      token: SESSION_MARK,
      userId: String(me.user.id),
      username: me.user.email,
    };
    userStore.setUserInfo(userInfo);
    accessStore.setAccessCodes(me.permissions);
    return userInfo;
  }

  async function authLogin(params: { email: string; password: string }, onSuccess?: () => Promise<void> | void) {
    let userInfo: null | UserInfo = null;
    try {
      loginLoading.value = true;
      await loginApi(params);
      accessStore.setAccessToken(SESSION_MARK);
      userInfo = await fetchUserInfo();

      if (accessStore.loginExpired) {
        accessStore.setLoginExpired(false);
      } else if (onSuccess) {
        await onSuccess();
      } else {
        const redirect = router.currentRoute.value.query.redirect as string | undefined;
        await router.push(redirect ? decodeURIComponent(redirect) : userInfo.homePath);
      }
      notification.success({
        description: `Xin chào, ${userInfo.realName}`,
        duration: 3,
        message: 'Đăng nhập thành công',
      });
    } finally {
      loginLoading.value = false;
    }
    return { userInfo };
  }

  /** Đăng ký độc giả: server đã đặt cookie phiên nên vào thẳng trang tài khoản */
  async function authRegister(data: ReaderInput & { password: string }) {
    try {
      loginLoading.value = true;
      const { reader } = await registerApi(data);
      accessStore.setAccessToken(SESSION_MARK);
      await fetchUserInfo();
      await router.push({ name: 'MyAccount' });
      notification.success({
        description: `Thẻ số ${reader.card_no}, dùng được đến ${formatDate(reader.card_expires_at)}.`,
        duration: 6,
        message: 'Đăng ký thành công',
      });
    } finally {
      loginLoading.value = false;
    }
  }

  /** Đăng xuất; toLogin=false thì về trang tra cứu sách (dùng ở khu độc giả) */
  async function logout(toLogin = true) {
    await logoutApi().catch(() => undefined);
    resetAllStores();
    accessStore.setLoginExpired(false);
    if (!toLogin) {
      await router.replace('/');
      return;
    }
    const current = router.currentRoute.value;
    await router.replace({
      path: LOGIN_PATH,
      query: current.path === LOGIN_PATH ? {} : { redirect: encodeURIComponent(current.fullPath) },
    });
  }

  /**
   * API báo 401 (cookie hết hạn, tài khoản bị khóa): xóa phiên phía trình duyệt.
   * Lúc guard đang dựng quyền (isAccessChecked = false) thì để guard tự chuyển trang.
   */
  async function expireSession() {
    const wasChecked = accessStore.isAccessChecked;
    resetAllStores();
    const current = router.currentRoute.value;
    if (wasChecked && !current.meta.ignoreAccess) {
      await router.replace({ path: LOGIN_PATH, query: { redirect: encodeURIComponent(current.fullPath) } });
    }
  }

  function $reset() {
    loginLoading.value = false;
  }

  return { $reset, authLogin, authRegister, can, expireSession, fetchUserInfo, loginLoading, logout };
});

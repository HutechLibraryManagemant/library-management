<script lang="ts" setup>
import { computed } from 'vue';
import { useRouter } from 'vue-router';

import { AuthenticationLoginExpiredModal } from '@vben/common-ui';
import { BasicLayout, UserDropdown } from '@vben/layouts';
import { preferences } from '@vben/preferences';
import { useAccessStore, useUserStore } from '@vben/stores';

import { KeyRound, Library, UserRound } from '@lucide/vue';

import { useAuthStore } from '#/store';
import LoginForm from '#/views/_core/authentication/login.vue';

// Khung quản trị của Vben: sidebar, tab, thanh đầu trang
const router = useRouter();
const userStore = useUserStore();
const authStore = useAuthStore();
const accessStore = useAccessStore();

const menus = computed(() => [
  { handler: () => router.push({ name: 'Home' }), icon: Library, text: 'Trang tra cứu sách' },
  ...(authStore.can('self:read')
    ? [{ handler: () => router.push({ name: 'MyAccount' }), icon: UserRound, text: 'Tài khoản của tôi' }]
    : []),
  { handler: () => router.push({ name: 'ChangePassword' }), icon: KeyRound, text: 'Đổi mật khẩu' },
]);

const avatar = computed(() => userStore.userInfo?.avatar || preferences.app.defaultAvatar);

async function handleLogout() {
  await authStore.logout();
}
</script>

<template>
  <BasicLayout
    :avatar
    :text="userStore.userInfo?.realName"
    @clear-preferences-and-logout="handleLogout"
    @logout="handleLogout"
  >
    <template #user-dropdown>
      <UserDropdown
        :avatar
        :avatar-dot="false"
        :description="userStore.userInfo?.username"
        :menus
        :tag-text="userStore.userInfo?.desc"
        :text="userStore.userInfo?.realName"
        @clear-preferences-and-logout="handleLogout"
        @logout="handleLogout"
      />
    </template>
    <template #extra>
      <AuthenticationLoginExpiredModal v-model:open="accessStore.loginExpired" :avatar>
        <LoginForm />
      </AuthenticationLoginExpiredModal>
    </template>
  </BasicLayout>
</template>

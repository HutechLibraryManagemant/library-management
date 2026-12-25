<script lang="ts" setup>
import { computed, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';

import { AuthenticationLoginExpiredModal } from '@vben/common-ui';
import { BasicLayout, UserDropdown } from '@vben/layouts';
import { preferences, updatePreferences } from '@vben/preferences';
import { useAccessStore, useUserStore } from '@vben/stores';

import { ArrowLeft, KeyRound, Library, UserRound } from '@lucide/vue';
import { Button } from 'ant-design-vue';

import BrandMark from '#/components/brand-mark.vue';
import NavBar from '#/components/nav-bar.vue';
import { useCompact } from '#/composables/use-compact';
import { adminTabs } from '#/router/nav';
import { useAuthStore } from '#/store';
import LoginForm from '#/views/_core/authentication/login.vue';

// Khung quản trị của Vben: sidebar, tab, thanh đầu trang. Dưới 1024px đổi sang khung gọn: thanh đầu
// trang chỉ còn tên trang và nút chính, thanh điều hướng nằm dưới (điện thoại) hoặc cạnh trái (máy tính bảng).
const route = useRoute();
const router = useRouter();
const userStore = useUserStore();
const authStore = useAuthStore();
const accessStore = useAccessStore();

const menus = computed(() => [
  { handler: () => router.push({ name: 'Home' }), icon: Library, text: 'Trang chủ thư viện' },
  ...(authStore.can('self:read')
    ? [{ handler: () => router.push({ name: 'MyAccount' }), icon: UserRound, text: 'Tài khoản của tôi' }]
    : []),
  { handler: () => router.push({ name: 'ChangePassword' }), icon: KeyRound, text: 'Đổi mật khẩu' },
]);

const avatar = computed(() => userStore.userInfo?.avatar || preferences.app.defaultAvatar);

async function handleLogout() {
  await authStore.logout();
}

const compact = useCompact();
const tabs = computed(() => adminTabs(authStore.can));
/** Trang nằm trên thanh điều hướng; trang khác thuộc mục Menu và có nút quay lại */
const onTab = computed(() => tabs.value.some((t) => t.name === route.name));
const activeTab = computed(() => (onTab.value ? String(route.name) : 'AdminMenu'));

// Vben lưu preferences vào localStorage, nên đặt lại cả hai chiều mỗi khi qua mốc 1024px
watch(
  compact,
  (on) => {
    updatePreferences({
      header: { height: on ? 60 : 50 },
      logo: { enable: !on },
      sidebar: { enable: !on },
      // Hai mục dưới không tắt hẳn bằng `enable`: tắt là Vben dựng lại trang, xoay máy sẽ mất giỏ đang nhập.
      // Tên hiệu ứng khác 'fade-slide' = không có hiệu ứng
      tabbar: { height: on ? 0 : 38 },
      transition: { name: on ? 'none' : 'fade-slide' },
      widget: { fullscreen: !on, globalSearch: !on, refresh: !on, sidebarToggle: !on, themeToggle: !on },
    });
  },
  { immediate: true },
);

function back() {
  if (window.history.state?.back) router.back();
  else router.push({ name: 'AdminMenu' });
}
</script>

<template>
  <BasicLayout
    :avatar
    :text="userStore.userInfo?.realName"
    @clear-preferences-and-logout="handleLogout"
    @logout="handleLogout"
  >
    <template v-if="compact" #header-left-1>
      <Button v-if="!onTab" aria-label="Quay lại" class="back-button -ml-2 shrink-0" type="text" @click="back">
        <template #icon><ArrowLeft class="inline size-6" /></template>
      </Button>
      <BrandMark v-else-if="route.name === 'AdminDashboard'" class="mr-3 size-7 md:hidden" />
      <h1 class="truncate text-lg font-semibold">{{ route.meta.title }}</h1>
    </template>
    <template v-if="compact" #header-right-1>
      <div id="top-action" class="empty:hidden mr-4"></div>
    </template>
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
      <NavBar v-if="compact" :active="activeTab" :items="tabs" rail />
      <AuthenticationLoginExpiredModal v-model:open="accessStore.loginExpired" :avatar>
        <LoginForm />
      </AuthenticationLoginExpiredModal>
    </template>
  </BasicLayout>
</template>

<style>
/* Chừa chỗ cho thanh điều hướng gọn (components/nav-bar.vue) */
@media (width < 768px) {
  [data-layout-region='main'] {
    padding-bottom: 4.25rem;
  }
}

/* Trang con có nút chính ở cuối: nút thay chỗ thanh điều hướng, quay lại bằng mũi tên đầu trang */
@media (width < 768px) {
  [data-layout-region='layout']:has(.back-button):has(.action-bar) {
    .nav-bar {
      display: none;
    }

    [data-layout-region='main'] {
      padding-bottom: 0;
    }
  }
}

/* Thanh đầu trang gọn: bỏ nút mở sidebar và hàng tab; đã có tên trang nên ẩn phần tiêu đề của Page;
   trang có nút chính (components/top-action.vue) thì nút thay chỗ ảnh đại diện */
@media (width < 1024px) {
  [data-layout-action='toggle-sidebar'],
  [data-layout-region='header'] > section,
  #top-action:has(button) ~ * {
    display: none;
  }

  /* Nút "lên đầu trang" của Vben đè lên thanh điều hướng và nút chính */
  .z-popup.shadow-float.fixed {
    display: none;
  }

  [data-layout-region='main'] :has(+ [data-layout-region='page-content']) {
    display: none;
  }
}

@media (width >= 768px) and (width < 1024px) {
  [data-layout-region='main'] {
    margin-left: 5.5rem;
  }

  /* Thanh đầu trang của Vben là fixed, rộng 100% màn hình */
  [data-layout-region='header'] {
    width: calc(100% - 5.5rem) !important;
  }
}

@media print {
  [data-layout-region='main'] {
    padding: 0;
    margin: 0;
  }
}
</style>

<script lang="ts" setup>
import type { MenuProps } from 'ant-design-vue';

import type { NavItem } from '#/router/nav';

import { computed } from 'vue';
import { RouterLink, RouterView, useRoute, useRouter } from 'vue-router';

import { UserDropdown } from '@vben/layouts';
import { preferences } from '@vben/preferences';
import { useAccessStore, useUserStore } from '@vben/stores';

import { ArrowLeft, House, KeyRound, LayoutDashboard, Search, UserRound } from '@lucide/vue';
import { Button, Menu } from 'ant-design-vue';

import BrandMark from '#/components/brand-mark.vue';
import NavBar from '#/components/nav-bar.vue';
import { useAuthStore } from '#/store';

// Khu độc giả: thanh đầu trang gọn, nội dung giữa trang; không dùng sidebar/tab của khu quản trị
const route = useRoute();
const router = useRouter();
const accessStore = useAccessStore();
const userStore = useUserStore();
const authStore = useAuthStore();

const loggedIn = computed(() => Boolean(accessStore.accessToken && userStore.userInfo));

const navItems = computed<MenuProps['items']>(() => [
  { key: 'Home', label: 'Trang chủ' },
  { key: 'Search', label: 'Tra cứu sách' },
  ...(authStore.can('self:read') ? [{ key: 'MyAccount', label: 'Tài khoản của tôi' }] : []),
]);
/** Thanh điều hướng dưới màn hình điện thoại; chưa đăng nhập mà bấm Tài khoản thì sang trang đăng nhập */
const tabs = computed<NavItem[]>(() => [
  { icon: House, label: 'Trang chủ', name: 'Home' },
  { icon: Search, label: 'Tra cứu', name: 'Search' },
  ...(!loggedIn.value || authStore.can('self:read')
    ? [{ icon: UserRound, label: 'Tài khoản', name: 'MyAccount' }]
    : []),
]);
const activeTab = computed(() => (route.name === 'BookDetail' ? 'Search' : String(route.name)));
const selectedKeys = computed(() => [String(route.name)]);

const userMenus = computed(() => [
  ...(authStore.can('admin:access')
    ? [{ handler: () => router.push({ name: 'AdminDashboard' }), icon: LayoutDashboard, text: 'Khu quản trị' }]
    : []),
  ...(authStore.can('self:read')
    ? [{ handler: () => router.push({ name: 'MyAccount' }), icon: UserRound, text: 'Tài khoản của tôi' }]
    : []),
  { handler: () => router.push({ name: 'ChangePassword' }), icon: KeyRound, text: 'Đổi mật khẩu' },
]);

function onNav({ key }: { key: number | string }) {
  router.push({ name: String(key) });
}

async function logout() {
  await authStore.logout(false);
}
</script>

<template>
  <div class="min-h-full bg-background">
    <header class="sticky top-0 z-30 border-b border-border bg-background/90 backdrop-blur">
      <div class="mx-auto flex h-16 max-w-6xl items-center gap-3 px-4 md:gap-6">
        <RouterLink
          v-if="route.name === 'BookDetail'"
          :to="{ name: 'Search' }"
          class="flex h-11 min-w-0 items-center gap-2 font-semibold whitespace-nowrap !text-foreground md:hidden"
        >
          <ArrowLeft class="size-6" />
          Chi tiết sách
        </RouterLink>
        <RouterLink
          :class="{ 'max-md:hidden': route.name === 'BookDetail' }"
          :to="{ name: 'Home' }"
          class="flex shrink-0 items-center gap-2.5 !text-foreground"
        >
          <BrandMark class="size-7" />
          <span class="font-serif text-lg font-semibold">Thư viện</span>
        </RouterLink>
        <Menu
          :items="navItems"
          :selected-keys="selectedKeys"
          class="hidden min-w-0 flex-1 border-b-0 bg-transparent md:flex"
          mode="horizontal"
          @click="onNav"
        />
        <div class="ml-auto flex gap-2">
          <UserDropdown
            v-if="loggedIn"
            :avatar="preferences.app.defaultAvatar"
            :avatar-dot="false"
            :description="userStore.userInfo?.username"
            :menus="userMenus"
            :tag-text="userStore.userInfo?.desc"
            :text="userStore.userInfo?.realName"
            @clear-preferences-and-logout="logout"
            @logout="logout"
          />
          <template v-else>
            <Button @click="router.push({ name: 'Register' })">Đăng ký</Button>
            <Button type="primary" @click="router.push({ name: 'Login', query: { redirect: route.fullPath } })">
              Đăng nhập
            </Button>
          </template>
        </div>
      </div>
    </header>
    <main class="mx-auto max-w-6xl px-4 pt-6 pb-16 md:pt-10">
      <RouterView />
    </main>
    <footer class="border-t border-border max-md:pb-17">
      <div class="mx-auto flex max-w-6xl flex-wrap items-center gap-x-6 gap-y-2 px-4 py-8 text-sm text-muted-foreground">
        <span class="flex items-center gap-2 text-foreground">
          <BrandMark class="size-5" />
          <span class="font-serif font-semibold">Thư viện</span>
        </span>
        <span>Hệ thống quản lý thư viện, đồ án môn Công nghệ phần mềm.</span>
        <span class="ml-auto flex gap-4">
          <RouterLink :to="{ name: 'Search' }" class="!text-muted-foreground hover:!text-foreground">Tra cứu sách</RouterLink>
          <template v-if="!loggedIn">
            <RouterLink :to="{ name: 'Register' }" class="!text-muted-foreground hover:!text-foreground">Đăng ký</RouterLink>
            <RouterLink :to="{ name: 'Login' }" class="!text-muted-foreground hover:!text-foreground">Đăng nhập</RouterLink>
          </template>
        </span>
      </div>
    </footer>
    <NavBar :active="activeTab" :items="tabs" class="md:hidden" />
  </div>
</template>

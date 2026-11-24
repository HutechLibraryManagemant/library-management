<script lang="ts" setup>
import type { MenuProps } from 'ant-design-vue';

import { computed } from 'vue';
import { RouterLink, RouterView, useRoute, useRouter } from 'vue-router';

import { UserDropdown } from '@vben/layouts';
import { preferences } from '@vben/preferences';
import { useAccessStore, useUserStore } from '@vben/stores';

import { KeyRound, LayoutDashboard, UserRound } from '@lucide/vue';
import { Button, Menu } from 'ant-design-vue';

import BrandMark from '#/components/brand-mark.vue';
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
      <div class="mx-auto flex h-16 max-w-6xl items-center gap-6 px-4">
        <RouterLink :to="{ name: 'Home' }" class="flex shrink-0 items-center gap-2.5 !text-foreground">
          <BrandMark class="size-7" />
          <span class="font-serif text-lg font-semibold">Thư viện</span>
        </RouterLink>
        <Menu
          :items="navItems"
          :selected-keys="selectedKeys"
          class="hidden min-w-0 flex-1 border-b-0 bg-transparent sm:flex"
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
    <main class="mx-auto max-w-6xl px-4 pt-10 pb-16">
      <RouterView />
    </main>
    <footer class="border-t border-border">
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
  </div>
</template>

<script lang="ts" setup>
import type { Component } from 'vue';

import { computed } from 'vue';
import { useRouter } from 'vue-router';

import { Page } from '@vben/common-ui';
import { ThemeToggle } from '@vben/layouts';

import { ChevronRight, KeyRound, Library, LogOut, UserRound } from '@lucide/vue';
import { Card } from 'ant-design-vue';

import { adminMenuGroups } from '#/router/nav';
import { useAuthStore } from '#/store';

defineOptions({ name: 'AdminMenu' });

// Trang Menu trên điện thoại và máy tính bảng: những trang không nằm trên thanh điều hướng
interface Row {
  danger?: boolean;
  icon: Component;
  label: string;
  run: () => void;
}

const router = useRouter();
const authStore = useAuthStore();

const go = (name: string) => () => void router.push({ name });

const groups = computed<{ rows: Row[]; title: string }[]>(() => [
  ...adminMenuGroups(authStore.can).map((g) => ({
    rows: g.items.map((i) => ({ icon: i.icon, label: i.label, run: go(i.name) })),
    title: g.title,
  })),
  {
    rows: [
      ...(authStore.can('self:read')
        ? [{ icon: UserRound, label: 'Tài khoản của tôi', run: go('MyAccount') }]
        : []),
      { icon: Library, label: 'Trang chủ thư viện', run: go('Home') },
      { icon: KeyRound, label: 'Đổi mật khẩu', run: go('ChangePassword') },
      { danger: true, icon: LogOut, label: 'Đăng xuất', run: () => void authStore.logout() },
    ],
    title: 'Tài khoản',
  },
]);
</script>

<template>
  <Page>
    <div class="grid items-start gap-5 md:grid-cols-2">
      <section v-for="group in groups" :key="group.title">
        <h2 class="mb-2 ml-1 text-sm font-semibold text-muted-foreground">{{ group.title }}</h2>
        <Card :body-style="{ padding: '0 16px' }">
          <div
            v-for="row in group.rows"
            :key="row.label"
            class="flex h-14 cursor-pointer items-center gap-3 border-border text-base not-first:border-t"
            role="link"
            tabindex="0"
            @click="row.run"
            @keydown.enter="row.run"
          >
            <component :is="row.icon" :class="row.danger ? 'text-destructive' : 'text-primary dark:text-foreground'" class="size-5.5" />
            <span class="flex-1">{{ row.label }}</span>
            <ChevronRight class="size-4.5 text-muted-foreground" />
          </div>
        </Card>
      </section>
      <div class="flex items-center gap-2 text-sm text-muted-foreground"><ThemeToggle /> Giao diện sáng hoặc tối</div>
    </div>
  </Page>
</template>

<script lang="ts" setup>
import type { NavItem } from '#/router/nav';

import { RouterLink } from 'vue-router';

import BrandMark from '#/components/brand-mark.vue';

// Thanh điều hướng gọn: nằm dưới màn hình điện thoại; có `rail` thì từ 768px chuyển sang cạnh trái.
defineProps<{ active?: string; items: NavItem[]; rail?: boolean }>();
</script>

<template>
  <nav
    :class="{ 'md:inset-y-0 md:right-auto md:h-auto md:w-22 md:flex-col md:gap-3 md:border-t-0 md:border-r md:pt-4': rail }"
    aria-label="Điều hướng chính"
    class="nav-bar fixed inset-x-0 bottom-0 z-[210] flex h-17 border-border bg-card border-t print:hidden"
  >
    <BrandMark v-if="rail" class="mx-auto mb-1 hidden size-7 md:block" />
    <RouterLink
      v-for="item in items"
      :key="item.name"
      :aria-current="item.name === active ? 'page' : undefined"
      :class="item.name === active ? 'font-semibold !text-primary dark:!text-foreground' : '!text-muted-foreground'"
      :to="{ name: item.name }"
      class="flex min-w-0 flex-1 flex-col items-center gap-0.5 pt-1.5 text-xs md:flex-none"
    >
      <span
        :class="{ 'bg-primary/15 dark:bg-primary': item.name === active }"
        class="flex h-7.5 w-13 items-center justify-center rounded-full"
      >
        <component :is="item.icon" class="size-5.5" />
      </span>
      {{ item.label }}
    </RouterLink>
  </nav>
</template>

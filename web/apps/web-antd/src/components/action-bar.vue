<script lang="ts" setup>
import { useCompact } from '#/composables/use-compact';

// Nút chính của trang quản trị. Màn hình rộng: nằm tại chỗ. Màn hình hẹp: thanh cố định ở cuối
// khung nội dung (CSS ẩn thanh điều hướng trên trang con nằm ở layouts/basic.vue).
defineOptions({ inheritAttrs: false });

const compact = useCompact();
</script>

<template>
  <Teleport :disabled="!compact" defer to="[data-layout-region='main']">
    <div
      v-bind="$attrs"
      :class="{
        'action-bar !mt-0 flex shrink-0 flex-wrap items-center !gap-x-4 !gap-y-2.5 border-t border-border bg-card px-4 py-3 print:hidden':
          compact,
        '[&_.ant-btn]:h-12 [&_.ant-btn]:flex-1 [&_.ant-btn]:text-base md:[&_.ant-btn]:ml-auto md:[&_.ant-btn]:min-w-60 md:[&_.ant-btn]:flex-none':
          compact,
      }"
    >
      <slot></slot>
    </div>
  </Teleport>
</template>

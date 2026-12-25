<script lang="ts" setup>
import { useCompact } from '#/composables/use-compact';

// Nút chính của trang (vd. Thêm) trên thanh đầu trang gọn; chỗ đặt nút nằm ở layouts/basic.vue
const compact = useCompact();
</script>

<template>
  <Teleport v-if="compact" defer to="#top-action">
    <slot></slot>
  </Teleport>
</template>

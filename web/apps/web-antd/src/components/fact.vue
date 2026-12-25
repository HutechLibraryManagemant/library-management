<script lang="ts" setup>
// Một cặp nhãn và giá trị xếp dọc, dùng trong thẻ trên màn hình hẹp
defineProps<{ danger?: boolean; label: string }>();
</script>

<template>
  <div class="min-w-0">
    <div class="text-sm text-muted-foreground">{{ label }}</div>
    <div :class="{ 'text-destructive': danger }" class="text-base font-semibold tabular-nums">
      <slot></slot>
    </div>
  </div>
</template>

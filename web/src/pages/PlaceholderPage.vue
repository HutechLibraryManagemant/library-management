<script setup lang="ts">
import { useRoute } from 'vue-router'

// Trang giữ chỗ: route và kiểm tra quyền đã có, nội dung làm ở sprint ghi trong meta.
const route = useRoute()
</script>

<template>
  <div class="max-w-2xl">
    <h1 class="text-2xl font-semibold">{{ route.meta.title }}</h1>
    <p class="mt-2 text-muted-foreground">
      Màn hình này mới có route và kiểm tra quyền; nội dung làm ở Sprint {{ route.meta.sprint }}
      (xem <code>docs/DESIGN.md</code>).
    </p>
    <p v-if="route.meta.permission" class="mt-4 text-sm">
      Quyền cần: <code class="rounded bg-muted px-1.5 py-0.5">{{ route.meta.permission }}</code>
    </p>
  </div>
</template>

<script setup lang="ts">
import { RouterLink } from 'vue-router'
import { Button } from '@/components/ui/button'
</script>

<template>
  <div class="flex min-h-svh flex-col items-center justify-center gap-3 p-6 text-center">
    <p class="text-5xl font-semibold">403</p>
    <h1 class="text-xl font-medium">Bạn không có quyền vào trang này</h1>
    <p class="text-muted-foreground">Liên hệ quản trị viên nếu bạn cần được cấp quyền.</p>
    <Button as-child class="mt-2"><RouterLink :to="{ name: 'home' }">Về trang chủ</RouterLink></Button>
  </div>
</template>

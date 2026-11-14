<script setup lang="ts">
import { RouterLink } from 'vue-router'
import { Button } from '@/components/ui/button'
</script>

<template>
  <div class="flex min-h-svh flex-col items-center justify-center gap-3 p-6 text-center">
    <p class="text-5xl font-semibold">404</p>
    <h1 class="text-xl font-medium">Không tìm thấy trang</h1>
    <Button as-child class="mt-2"><RouterLink :to="{ name: 'home' }">Về trang chủ</RouterLink></Button>
  </div>
</template>

<script setup lang="ts">
import { SearchIcon } from '@lucide/vue'
import { ref } from 'vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'

const q = ref('')
</script>

<template>
  <section class="mx-auto max-w-2xl py-12 text-center">
    <h1 class="text-3xl font-semibold tracking-tight">Tra cứu sách</h1>
    <p class="mt-2 text-muted-foreground">Tìm theo tên sách, tác giả, thể loại hoặc ISBN.</p>
    <form class="mt-6 flex gap-2" @submit.prevent>
      <Input v-model="q" placeholder="Nhập từ khóa…" class="h-10" />
      <Button type="submit" class="h-10" disabled>
        <SearchIcon />
        Tìm
      </Button>
    </form>
    <p class="mt-3 text-sm text-muted-foreground">Kết nối API tra cứu ở Sprint 2.</p>
  </section>
</template>

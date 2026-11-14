<script setup lang="ts">
import { watchEffect } from 'vue'
import { RouterView, useRoute } from 'vue-router'
import { Toaster } from '@/components/ui/sonner'

const route = useRoute()
watchEffect(() => {
  document.title = route.meta.title ? `${route.meta.title} · Thư viện` : 'Thư viện'
})
</script>

<template>
  <RouterView />
  <Toaster rich-colors />
</template>

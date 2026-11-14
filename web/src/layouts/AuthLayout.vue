<script setup lang="ts">
import { LibraryIcon } from '@lucide/vue'
import { RouterLink, RouterView } from 'vue-router'
</script>

<template>
  <div class="flex min-h-svh flex-col items-center justify-center gap-6 bg-muted p-6">
    <RouterLink :to="{ name: 'home' }" class="flex items-center gap-2 text-lg font-semibold">
      <LibraryIcon class="size-6" />
      Thư viện
    </RouterLink>
    <RouterView />
  </div>
</template>

<script setup lang="ts">
import { LibraryIcon } from '@lucide/vue'
import { RouterLink, RouterView } from 'vue-router'
import UserMenu from '@/components/shared/UserMenu.vue'
</script>

<template>
  <div class="min-h-svh bg-background">
    <header class="border-b">
      <div class="mx-auto flex h-14 max-w-6xl items-center gap-4 px-4">
        <RouterLink :to="{ name: 'home' }" class="flex items-center gap-2 font-semibold">
          <LibraryIcon class="size-5" />
          Thư viện
        </RouterLink>
        <div class="ml-auto">
          <UserMenu />
        </div>
      </div>
    </header>
    <main class="mx-auto max-w-6xl px-4 py-8">
      <RouterView />
    </main>
  </div>
</template>

<script setup lang="ts">
import { LibraryIcon } from '@lucide/vue'
import { computed } from 'vue'
import { RouterLink, RouterView, useRoute } from 'vue-router'
import UserMenu from '@/components/shared/UserMenu.vue'
import {
  Sidebar,
  SidebarContent,
  SidebarGroup,
  SidebarGroupLabel,
  SidebarHeader,
  SidebarInset,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarProvider,
  SidebarTrigger,
} from '@/components/ui/sidebar'
import { adminRoutes } from '@/router/admin.routes'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const route = useRoute()

// Sidebar dựng từ route con của /admin, chỉ giữ mục tài khoản có quyền
const menu = computed(() =>
  (adminRoutes[0]?.children ?? []).filter(
    r => r.meta?.title && (!r.meta.permission || auth.can(r.meta.permission)),
  ),
)
</script>

<template>
  <SidebarProvider>
    <Sidebar>
      <SidebarHeader>
        <RouterLink :to="{ name: 'admin.dashboard' }" class="flex items-center gap-2 px-2 py-1.5 font-semibold">
          <LibraryIcon class="size-5" />
          Thư viện · Quản trị
        </RouterLink>
      </SidebarHeader>
      <SidebarContent>
        <SidebarGroup>
          <SidebarGroupLabel>Chức năng</SidebarGroupLabel>
          <SidebarMenu>
            <SidebarMenuItem v-for="item in menu" :key="String(item.name)">
              <SidebarMenuButton as-child :is-active="route.name === item.name">
                <RouterLink :to="{ name: item.name }">
                  <component :is="item.meta?.icon" />
                  <span>{{ item.meta?.title }}</span>
                </RouterLink>
              </SidebarMenuButton>
            </SidebarMenuItem>
          </SidebarMenu>
        </SidebarGroup>
      </SidebarContent>
    </Sidebar>
    <SidebarInset>
      <header class="flex h-14 items-center gap-2 border-b px-4">
        <SidebarTrigger />
        <span class="font-medium">{{ route.meta.title }}</span>
        <div class="ml-auto">
          <UserMenu />
        </div>
      </header>
      <main class="flex-1 p-6">
        <RouterView />
      </main>
    </SidebarInset>
  </SidebarProvider>
</template>

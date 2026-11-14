<script setup lang="ts">
import { KeyRoundIcon, LayoutDashboardIcon, LibraryIcon, LogOutIcon, UserIcon } from '@lucide/vue'
import { computed } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const router = useRouter()

const initials = computed(() =>
  (auth.user?.full_name ?? '?').split(' ').filter(Boolean).slice(-2).map(w => w[0]).join('').toUpperCase(),
)

async function logout() {
  await auth.logout()
  await router.push({ name: 'home' })
}
</script>

<template>
  <Button v-if="!auth.user" as-child size="sm">
    <RouterLink :to="{ name: 'login' }">Đăng nhập</RouterLink>
  </Button>

  <DropdownMenu v-else>
    <DropdownMenuTrigger as-child>
      <Button variant="ghost" class="h-9 gap-2 px-2">
        <Avatar class="size-7">
          <AvatarFallback>{{ initials }}</AvatarFallback>
        </Avatar>
        <span class="hidden text-sm sm:inline">{{ auth.user.full_name }}</span>
      </Button>
    </DropdownMenuTrigger>
    <DropdownMenuContent align="end" class="w-56">
      <DropdownMenuLabel>
        <div class="font-medium">{{ auth.user.full_name }}</div>
        <div class="text-xs font-normal text-muted-foreground">{{ auth.user.email }}</div>
      </DropdownMenuLabel>
      <DropdownMenuSeparator />
      <DropdownMenuItem as-child>
        <RouterLink :to="{ name: 'home' }"><LibraryIcon />Trang độc giả</RouterLink>
      </DropdownMenuItem>
      <DropdownMenuItem v-if="auth.can('self:read')" as-child>
        <RouterLink :to="{ name: 'me' }"><UserIcon />Tài khoản của tôi</RouterLink>
      </DropdownMenuItem>
      <DropdownMenuItem v-if="auth.can('admin:access')" as-child>
        <RouterLink :to="{ name: 'admin.dashboard' }"><LayoutDashboardIcon />Khu quản trị</RouterLink>
      </DropdownMenuItem>
      <DropdownMenuItem as-child>
        <RouterLink :to="{ name: 'change-password' }"><KeyRoundIcon />Đổi mật khẩu</RouterLink>
      </DropdownMenuItem>
      <DropdownMenuSeparator />
      <DropdownMenuItem @select="logout"><LogOutIcon />Đăng xuất</DropdownMenuItem>
    </DropdownMenuContent>
  </DropdownMenu>
</template>

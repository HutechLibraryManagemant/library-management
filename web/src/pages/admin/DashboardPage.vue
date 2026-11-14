<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import Can from '@/components/shared/Can.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const permissions = computed(() => [...auth.permissions].sort())
</script>

<template>
  <div class="grid max-w-4xl gap-6">
    <div>
      <h1 class="text-2xl font-semibold">Xin chào, {{ auth.user?.full_name }}</h1>
      <p class="text-muted-foreground">Số liệu mượn trả sẽ hiện ở đây từ Sprint 3.</p>
    </div>

    <Card>
      <CardHeader>
        <CardTitle>Thao tác nhanh</CardTitle>
        <CardDescription>Chỉ hiện nút ứng với quyền của bạn.</CardDescription>
      </CardHeader>
      <CardContent class="flex flex-wrap gap-2">
        <Can code="loan:create">
          <Button as-child><RouterLink :to="{ name: 'admin.borrow' }">Cho mượn sách</RouterLink></Button>
        </Can>
        <Can code="loan:return">
          <Button as-child variant="outline"><RouterLink :to="{ name: 'admin.return' }">Nhận trả sách</RouterLink></Button>
        </Can>
        <Can code="reader:create">
          <Button as-child variant="outline"><RouterLink :to="{ name: 'admin.readers.new' }">Lập thẻ độc giả</RouterLink></Button>
        </Can>
        <Can code="role:manage">
          <Button as-child variant="outline"><RouterLink :to="{ name: 'admin.roles' }">Vai trò & quyền</RouterLink></Button>
        </Can>
      </CardContent>
    </Card>

    <Card>
      <CardHeader>
        <CardTitle>Phân quyền của tài khoản</CardTitle>
        <CardDescription>Vai trò: {{ auth.roles.join(', ') || '—' }} · {{ permissions.length }} mã quyền</CardDescription>
      </CardHeader>
      <CardContent class="flex flex-wrap gap-2">
        <Badge v-for="code in permissions" :key="code" variant="secondary" class="font-mono">{{ code }}</Badge>
      </CardContent>
    </Card>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { notifyError } from '@/api/http'
import { adminApi } from '@/api/library'
import Can from '@/components/shared/Can.vue'
import StatCard from '@/components/shared/StatCard.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { formatMoney } from '@/lib/format'
import { useAuthStore } from '@/stores/auth'
import type { DashboardStats } from '@/types/models'

const auth = useAuthStore()
const stats = ref<DashboardStats | null>(null)
const permissions = computed(() => [...auth.permissions].sort())

onMounted(async () => {
  try {
    stats.value = await adminApi.dashboard()
  } catch (err) {
    notifyError(err)
  }
})
</script>

<template>
  <div class="grid gap-6">
    <div>
      <h1 class="text-2xl font-semibold">Xin chào, {{ auth.user?.full_name }}</h1>
      <p class="text-muted-foreground">Tình hình thư viện hôm nay.</p>
    </div>

    <div v-if="stats" class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
      <StatCard label="Đầu sách" :value="stats.titles" :hint="`${stats.copies} cuốn, ${stats.available} cuốn sẵn sàng`" />
      <StatCard label="Độc giả" :value="stats.readers" />
      <StatCard label="Đang cho mượn" :value="stats.active_loans" />
      <StatCard label="Quá hạn chưa trả" :value="stats.overdue_loans" tone="danger" />
      <StatCard label="Tiền phạt chưa thu" :value="formatMoney(stats.total_debt)" tone="danger" />
      <StatCard label="Đang chờ đặt giữ" :value="stats.waiting_reservations" />
      <StatCard label="Sách đang giữ cho người đặt" :value="stats.ready_holds" />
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
        <Can code="fine:collect">
          <Button as-child variant="outline"><RouterLink :to="{ name: 'admin.payments' }">Thu tiền phạt</RouterLink></Button>
        </Can>
        <Can code="report:view">
          <Button as-child variant="outline"><RouterLink :to="{ name: 'admin.reports' }">Báo cáo</RouterLink></Button>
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

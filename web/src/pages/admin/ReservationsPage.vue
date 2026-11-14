<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { notifyError } from '@/api/http'
import { adminApi } from '@/api/library'
import PageHeader from '@/components/shared/PageHeader.vue'
import { Badge } from '@/components/ui/badge'
import { Card, CardContent } from '@/components/ui/card'
import { Table, TableBody, TableCell, TableEmpty, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { formatDate, formatDateTime, reservationStatus } from '@/lib/format'
import { selectClass } from '@/lib/ui'
import type { ReservationRow } from '@/types/models'

// YC14: thủ thư theo dõi lượt đặt giữ; cuốn "Sách đã về" cần để riêng cho người đặt.
const status = ref('')
const rows = ref<ReservationRow[]>([])

async function load() {
  try {
    rows.value = await adminApi.reservations(status.value)
  } catch (err) {
    notifyError(err)
  }
}

watch(status, load)
onMounted(load)
</script>

<template>
  <PageHeader title="Đặt giữ sách" description="Sách trả về được tự động giữ cho người chờ lâu nhất trong số ngày quy định.">
    <select v-model="status" :class="selectClass" class="w-48" aria-label="Lọc trạng thái">
      <option value="">Đang mở (chờ + đã về)</option>
      <option value="waiting">Đang chờ</option>
      <option value="ready">Sách đã về</option>
      <option value="fulfilled">Đã mượn</option>
      <option value="expired">Quá hạn giữ</option>
      <option value="cancelled">Đã hủy</option>
    </select>
  </PageHeader>

  <Card>
    <CardContent>
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Sách</TableHead>
            <TableHead>Độc giả</TableHead>
            <TableHead>Ngày đặt</TableHead>
            <TableHead>Trạng thái</TableHead>
            <TableHead>Ghi chú</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-for="r in rows" :key="r.id">
            <TableCell class="font-medium">{{ r.title }}</TableCell>
            <TableCell>{{ r.reader_name }}<div class="text-xs text-muted-foreground">{{ r.card_no }}</div></TableCell>
            <TableCell>{{ formatDateTime(r.created_at) }}</TableCell>
            <TableCell><Badge :variant="reservationStatus[r.status].variant">{{ reservationStatus[r.status].label }}</Badge></TableCell>
            <TableCell class="text-sm">
              <template v-if="r.status === 'waiting'">Thứ tự chờ: {{ r.position }}</template>
              <template v-else-if="r.status === 'ready'">
                Để riêng cuốn <span class="font-mono text-xs">{{ r.barcode }}</span> đến hết {{ formatDate(r.expires_at) }}
              </template>
            </TableCell>
          </TableRow>
          <TableEmpty v-if="rows.length === 0" :colspan="5">Không có lượt đặt giữ nào.</TableEmpty>
        </TableBody>
      </Table>
    </CardContent>
  </Card>
</template>

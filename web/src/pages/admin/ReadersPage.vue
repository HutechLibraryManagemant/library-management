<script setup lang="ts">
import { PlusIcon, SearchIcon } from '@lucide/vue'
import { onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { toast } from 'vue-sonner'
import { notifyError } from '@/api/http'
import { adminApi } from '@/api/library'
import Can from '@/components/shared/Can.vue'
import ConfirmAction from '@/components/shared/ConfirmAction.vue'
import PageHeader from '@/components/shared/PageHeader.vue'
import Pager from '@/components/shared/Pager.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Table, TableBody, TableCell, TableEmpty, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { formatDate, formatMoney, todayISO } from '@/lib/format'
import type { PageResult, ReaderRow } from '@/types/models'

const q = ref('')
const result = ref<PageResult<ReaderRow> | null>(null)
const today = todayISO()

async function load(page = 1) {
  try {
    result.value = await adminApi.readers({ q: q.value.trim() || undefined, page })
  } catch (err) {
    notifyError(err)
  }
}

function cardState(r: ReaderRow): { label: string, variant: 'default' | 'secondary' | 'destructive' } {
  if (r.card_status === 'locked') return { label: 'Đang khóa', variant: 'destructive' }
  if (r.card_expires_at && r.card_expires_at < today) return { label: 'Hết hạn', variant: 'secondary' }
  return { label: 'Còn hạn', variant: 'default' }
}

function replaceRow(row: ReaderRow) {
  if (!result.value) return
  result.value.data = result.value.data.map(r => (r.id === row.id ? row : r))
}

async function renew(r: ReaderRow) {
  try {
    const row = await adminApi.renewCard(r.id)
    replaceRow(row)
    toast.success(`Đã gia hạn thẻ ${row.card_no} đến ${formatDate(row.card_expires_at)}`)
  } catch (err) {
    notifyError(err)
  }
}

async function toggleLock(r: ReaderRow) {
  if (!r.card_id) return
  try {
    const row = await adminApi.setCardStatus(r.card_id, r.card_status === 'locked' ? 'active' : 'locked')
    replaceRow(row)
    toast.success(row.card_status === 'locked' ? `Đã khóa thẻ ${row.card_no}` : `Đã mở thẻ ${row.card_no}`)
  } catch (err) {
    notifyError(err)
  }
}

onMounted(() => load())
</script>

<template>
  <PageHeader title="Độc giả" description="Tra cứu độc giả, gia hạn và khóa/mở thẻ.">
    <Can code="reader:create">
      <Button as-child><RouterLink :to="{ name: 'admin.readers.new' }"><PlusIcon />Lập thẻ</RouterLink></Button>
    </Can>
  </PageHeader>

  <Card>
    <CardContent class="grid gap-4">
      <form class="flex max-w-md gap-2" @submit.prevent="load()">
        <Input v-model="q" placeholder="Tên, email, số điện thoại, số thẻ…" aria-label="Tìm độc giả" />
        <Button type="submit" variant="outline"><SearchIcon />Tìm</Button>
      </form>
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Độc giả</TableHead>
            <TableHead>Số thẻ</TableHead>
            <TableHead>Hạn thẻ</TableHead>
            <TableHead>Đang mượn</TableHead>
            <TableHead class="text-right">Nợ phạt</TableHead>
            <TableHead class="text-right" />
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-for="r in result?.data ?? []" :key="r.id">
            <TableCell>
              <div class="font-medium">{{ r.full_name }}</div>
              <div class="text-xs text-muted-foreground">{{ r.email }}<template v-if="r.phone"> · {{ r.phone }}</template></div>
            </TableCell>
            <TableCell class="font-mono text-xs">{{ r.card_no ?? '—' }}</TableCell>
            <TableCell>
              {{ formatDate(r.card_expires_at) }}
              <Badge :variant="cardState(r).variant" class="ml-1">{{ cardState(r).label }}</Badge>
            </TableCell>
            <TableCell>
              {{ r.active_loans }}
              <Badge v-if="r.overdue_loans" variant="destructive" class="ml-1">{{ r.overdue_loans }} quá hạn</Badge>
            </TableCell>
            <TableCell class="text-right tabular-nums">{{ r.debt ? formatMoney(r.debt) : '—' }}</TableCell>
            <TableCell class="text-right">
              <Can code="card:manage">
                <div class="flex justify-end gap-1">
                  <ConfirmAction title="Gia hạn thẻ?" :description="`Gia hạn thẻ ${r.card_no} của ${r.full_name} thêm thời hạn theo QĐ1, tính từ hôm nay.`"
                    confirm-text="Gia hạn" @confirm="renew(r)">
                    <Button size="sm" variant="outline" :disabled="r.card_status === 'locked'">Gia hạn</Button>
                  </ConfirmAction>
                  <ConfirmAction :title="r.card_status === 'locked' ? 'Mở khóa thẻ?' : 'Khóa thẻ?'"
                    :description="r.card_status === 'locked' ? `Thẻ ${r.card_no} sẽ mượn được sách trở lại.` : `Thẻ ${r.card_no} sẽ không mượn được sách cho tới khi mở khóa.`"
                    :confirm-text="r.card_status === 'locked' ? 'Mở khóa' : 'Khóa thẻ'" @confirm="toggleLock(r)">
                    <Button size="sm" variant="ghost">{{ r.card_status === 'locked' ? 'Mở khóa' : 'Khóa' }}</Button>
                  </ConfirmAction>
                </div>
              </Can>
            </TableCell>
          </TableRow>
          <TableEmpty v-if="result && result.data.length === 0" :colspan="6">Không có độc giả phù hợp.</TableEmpty>
        </TableBody>
      </Table>
      <Pager v-if="result" :meta="result.meta" @change="load" />
    </CardContent>
  </Card>
</template>

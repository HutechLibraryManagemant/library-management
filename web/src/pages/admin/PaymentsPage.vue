<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { toast } from 'vue-sonner'
import { errorMessage, notifyError } from '@/api/http'
import { adminApi } from '@/api/library'
import PageHeader from '@/components/shared/PageHeader.vue'
import Pager from '@/components/shared/Pager.vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Table, TableBody, TableCell, TableEmpty, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { fineReason, formatDate, formatDateTime, formatMoney } from '@/lib/format'
import type { DebtInfo, PageResult, PaymentRow } from '@/types/models'

// YC08: thu tiền phạt, số tiền thu không vượt quá số nợ (QĐ5).
const route = useRoute()
const cardNo = ref(String(route.query.card_no ?? ''))
const info = ref<DebtInfo | null>(null)
const amount = ref(0)
const error = ref('')
const saving = ref(false)
const recent = ref<PageResult<PaymentRow> | null>(null)

async function lookup() {
  error.value = ''
  info.value = null
  if (!cardNo.value.trim()) return
  try {
    info.value = await adminApi.debtByCard(cardNo.value.trim())
    amount.value = info.value.debt
  } catch (err) {
    error.value = errorMessage(err)
  }
}

async function collect() {
  if (!info.value) return
  saving.value = true
  try {
    info.value = await adminApi.collect(info.value.reader.id, amount.value)
    toast.success(`Đã thu ${formatMoney(amount.value)}, còn nợ ${formatMoney(info.value.debt)}`)
    amount.value = info.value.debt
    await loadRecent(1)
  } catch (err) {
    notifyError(err)
  } finally {
    saving.value = false
  }
}

async function loadRecent(page: number) {
  try {
    recent.value = await adminApi.payments(page)
  } catch (err) {
    notifyError(err)
  }
}

onMounted(async () => {
  await loadRecent(1)
  if (cardNo.value) await lookup()
})
</script>

<template>
  <PageHeader title="Thu tiền phạt" description="Tra số nợ theo số thẻ rồi lập phiếu thu." />

  <div class="grid gap-6 xl:grid-cols-[24rem_1fr]">
    <Card>
      <CardHeader><CardTitle>Lập phiếu thu</CardTitle></CardHeader>
      <CardContent class="grid gap-4">
        <form class="grid gap-2" @submit.prevent="lookup">
          <Label for="card">Số thẻ</Label>
          <div class="flex gap-2">
            <Input id="card" v-model="cardNo" placeholder="VD: TV000001" autocomplete="off" />
            <Button type="submit" variant="outline">Tra nợ</Button>
          </div>
          <p v-if="error" class="text-sm text-destructive">{{ error }}</p>
        </form>

        <template v-if="info">
          <dl class="grid grid-cols-[7rem_1fr] gap-x-3 gap-y-1.5 text-sm">
            <dt class="text-muted-foreground">Độc giả</dt>
            <dd class="font-medium">{{ info.reader.full_name }}</dd>
            <dt class="text-muted-foreground">Tổng phạt</dt>
            <dd>{{ formatMoney(info.total_fines) }}</dd>
            <dt class="text-muted-foreground">Đã nộp</dt>
            <dd>{{ formatMoney(info.total_paid) }}</dd>
            <dt class="text-muted-foreground">Còn nợ</dt>
            <dd class="font-semibold">{{ formatMoney(info.debt) }}</dd>
          </dl>
          <form v-if="info.debt > 0" class="grid gap-2" @submit.prevent="collect">
            <Label for="amount">Số tiền thu (đồng)</Label>
            <Input id="amount" v-model.number="amount" type="number" min="1" :max="info.debt" />
            <Button type="submit" :disabled="saving || amount < 1 || amount > info.debt">
              {{ saving ? 'Đang lưu…' : 'Lập phiếu thu' }}
            </Button>
          </form>
          <p v-else class="text-sm text-muted-foreground">Độc giả không còn nợ.</p>
        </template>
      </CardContent>
    </Card>

    <div class="grid gap-6">
      <Card v-if="info">
        <CardHeader>
          <CardTitle>Phiếu phạt của {{ info.reader.full_name }}</CardTitle>
          <CardDescription>{{ info.fines.length }} phiếu phạt, {{ info.payments.length }} phiếu thu</CardDescription>
        </CardHeader>
        <CardContent>
          <Table>
            <TableHeader>
              <TableRow><TableHead>Ngày</TableHead><TableHead>Lý do</TableHead><TableHead>Sách</TableHead><TableHead class="text-right">Số tiền</TableHead></TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-for="f in info.fines" :key="f.id">
                <TableCell>{{ formatDate(f.created_at) }}</TableCell>
                <TableCell>{{ fineReason[f.reason] }}</TableCell>
                <TableCell>{{ f.title }} <span class="font-mono text-xs text-muted-foreground">{{ f.barcode }}</span></TableCell>
                <TableCell class="text-right tabular-nums">{{ formatMoney(f.amount) }}</TableCell>
              </TableRow>
              <TableEmpty v-if="info.fines.length === 0" :colspan="4">Chưa có phiếu phạt.</TableEmpty>
            </TableBody>
          </Table>
        </CardContent>
      </Card>

      <Card>
        <CardHeader><CardTitle>Phiếu thu gần đây</CardTitle></CardHeader>
        <CardContent>
          <Table>
            <TableHeader>
              <TableRow><TableHead>Thời gian</TableHead><TableHead>Độc giả</TableHead><TableHead>Người thu</TableHead><TableHead class="text-right">Số tiền</TableHead></TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-for="p in recent?.data ?? []" :key="p.id">
                <TableCell>{{ formatDateTime(p.created_at) }}</TableCell>
                <TableCell>{{ p.reader_name }} <span class="text-xs text-muted-foreground">{{ p.card_no }}</span></TableCell>
                <TableCell>{{ p.collected_by }}</TableCell>
                <TableCell class="text-right tabular-nums">{{ formatMoney(p.amount) }}</TableCell>
              </TableRow>
              <TableEmpty v-if="!recent || recent.data.length === 0" :colspan="4">Chưa có phiếu thu.</TableEmpty>
            </TableBody>
          </Table>
          <Pager v-if="recent" :meta="recent.meta" @change="loadRecent" />
        </CardContent>
      </Card>
    </div>
  </div>
</template>

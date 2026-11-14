<script setup lang="ts">
import { PrinterIcon, Trash2Icon } from '@lucide/vue'
import { computed, ref } from 'vue'
import { toast } from 'vue-sonner'
import { errorMessage, notifyError } from '@/api/http'
import { adminApi } from '@/api/library'
import PageHeader from '@/components/shared/PageHeader.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Table, TableBody, TableCell, TableEmpty, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { copyStatus, formatDate, formatDateTime, formatMoney } from '@/lib/format'
import type { CopyInfo, Eligibility, LoanResult } from '@/types/models'

// Màn hình Cho mượn (YC06): kiểm tra ở đây chỉ để báo sớm, server kiểm lại QĐ3.
const cardNo = ref('')
const barcode = ref('')
const reader = ref<Eligibility | null>(null)
const cardError = ref('')
const copyError = ref('')
const cart = ref<CopyInfo[]>([])
const result = ref<LoanResult | null>(null)
const saving = ref(false)

const canBorrow = computed(() => reader.value !== null && reader.value.problems.length === 0 && cart.value.length > 0)
const slotsLeft = computed(() => reader.value ? reader.value.max_loans - reader.value.reader.active_loans - cart.value.length : 0)

async function checkCard() {
  cardError.value = ''
  reader.value = null
  cart.value = []
  if (!cardNo.value.trim()) return
  try {
    reader.value = await adminApi.checkCard(cardNo.value.trim())
  } catch (err) {
    cardError.value = errorMessage(err)
  }
}

async function addCopy() {
  copyError.value = ''
  const code = barcode.value.trim()
  if (!code || !reader.value) return
  if (cart.value.some(c => c.barcode === code)) {
    copyError.value = `Cuốn ${code} đã có trong giỏ`
    return
  }
  try {
    const c = await adminApi.lookupCopy(code)
    const heldForOther = c.status === 'reserved' && c.held_for_reader_id !== reader.value.reader.id
    if (c.status !== 'available' && c.status !== 'reserved') {
      copyError.value = `Cuốn ${code} đang ở trạng thái “${copyStatus[c.status].label}”`
    } else if (heldForOther) {
      copyError.value = `Cuốn ${code} đang được giữ cho ${c.held_for}`
    } else if (slotsLeft.value <= 0) {
      copyError.value = `Độc giả chỉ được mượn tối đa ${reader.value.max_loans} cuốn (QĐ3)`
    } else {
      cart.value.push(c)
      barcode.value = ''
    }
  } catch (err) {
    copyError.value = errorMessage(err)
  }
}

async function submit() {
  saving.value = true
  try {
    result.value = await adminApi.borrow(cardNo.value.trim(), cart.value.map(c => c.barcode))
    toast.success(`Đã lập phiếu mượn số ${result.value.loan_id}`)
  } catch (err) {
    notifyError(err)
  } finally {
    saving.value = false
  }
}

function reset() {
  cardNo.value = ''
  barcode.value = ''
  reader.value = null
  cart.value = []
  result.value = null
}

function print() {
  window.print()
}
</script>

<template>
  <PageHeader title="Cho mượn sách" description="Quét số thẻ, rồi quét mã vạch từng cuốn sách." />

  <Card v-if="result" class="max-w-2xl print:shadow-none">
    <CardHeader>
      <CardTitle>Phiếu mượn số {{ result.loan_id }}</CardTitle>
      <CardDescription>{{ result.reader_name }} · thẻ {{ result.card_no }} · {{ formatDateTime(result.borrowed_at) }}</CardDescription>
    </CardHeader>
    <CardContent class="grid gap-4">
      <Table>
        <TableHeader>
          <TableRow><TableHead>Sách</TableHead><TableHead>Mã vạch</TableHead><TableHead>Hạn trả</TableHead></TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-for="it in result.items" :key="it.item_id">
            <TableCell>{{ it.title }}</TableCell>
            <TableCell class="font-mono text-xs">{{ it.barcode }}</TableCell>
            <TableCell>{{ formatDate(it.due_date) }}</TableCell>
          </TableRow>
        </TableBody>
      </Table>
      <div class="flex gap-2 print:hidden">
        <Button variant="outline" @click="print"><PrinterIcon />In phiếu</Button>
        <Button @click="reset">Lập phiếu mới</Button>
      </div>
    </CardContent>
  </Card>

  <div v-else class="grid gap-6 lg:grid-cols-[22rem_1fr]">
    <Card>
      <CardHeader><CardTitle>Độc giả</CardTitle></CardHeader>
      <CardContent class="grid gap-4">
        <form class="grid gap-2" @submit.prevent="checkCard">
          <Label for="card">Số thẻ</Label>
          <div class="flex gap-2">
            <Input id="card" v-model="cardNo" placeholder="VD: TV000001" autocomplete="off" />
            <Button type="submit" variant="outline">Kiểm tra</Button>
          </div>
          <p v-if="cardError" class="text-sm text-destructive">{{ cardError }}</p>
        </form>

        <dl v-if="reader" class="grid grid-cols-[7rem_1fr] gap-x-3 gap-y-1.5 text-sm">
          <dt class="text-muted-foreground">Họ tên</dt>
          <dd class="font-medium">{{ reader.reader.full_name }}</dd>
          <dt class="text-muted-foreground">Hạn thẻ</dt>
          <dd>{{ formatDate(reader.reader.card_expires_at) }}</dd>
          <dt class="text-muted-foreground">Đang mượn</dt>
          <dd>{{ reader.reader.active_loans }}/{{ reader.max_loans }} cuốn</dd>
          <dt class="text-muted-foreground">Quá hạn</dt>
          <dd>{{ reader.reader.overdue_loans }} cuốn</dd>
          <dt class="text-muted-foreground">Nợ phạt</dt>
          <dd>{{ formatMoney(reader.reader.debt) }}</dd>
        </dl>
        <ul v-if="reader?.problems.length" class="grid gap-1 rounded-lg bg-destructive/10 p-3 text-sm text-destructive">
          <li v-for="p in reader.problems" :key="p">{{ p }}</li>
        </ul>
        <Badge v-else-if="reader" class="w-fit">Đủ điều kiện mượn</Badge>
      </CardContent>
    </Card>

    <Card>
      <CardHeader>
        <CardTitle>Giỏ mượn</CardTitle>
        <CardDescription v-if="reader">Còn mượn thêm được {{ Math.max(slotsLeft, 0) }} cuốn.</CardDescription>
      </CardHeader>
      <CardContent class="grid gap-4">
        <form class="grid gap-2" @submit.prevent="addCopy">
          <Label for="barcode">Mã vạch cuốn sách</Label>
          <div class="flex gap-2">
            <Input id="barcode" v-model="barcode" placeholder="VD: C0000001" autocomplete="off"
              :disabled="!reader || reader.problems.length > 0" />
            <Button type="submit" variant="outline" :disabled="!reader || reader.problems.length > 0">Thêm</Button>
          </div>
          <p v-if="copyError" class="text-sm text-destructive">{{ copyError }}</p>
        </form>
        <Table>
          <TableHeader>
            <TableRow><TableHead>Sách</TableHead><TableHead>Mã vạch</TableHead><TableHead /></TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-for="(c, i) in cart" :key="c.id">
              <TableCell>
                {{ c.title }}
                <Badge v-if="c.status === 'reserved'" variant="outline" class="ml-1">Đặt giữ</Badge>
              </TableCell>
              <TableCell class="font-mono text-xs">{{ c.barcode }}</TableCell>
              <TableCell class="text-right">
                <Button size="icon-sm" variant="ghost" aria-label="Bỏ khỏi giỏ" @click="cart.splice(i, 1)">
                  <Trash2Icon />
                </Button>
              </TableCell>
            </TableRow>
            <TableEmpty v-if="cart.length === 0" :colspan="3">Chưa có cuốn nào.</TableEmpty>
          </TableBody>
        </Table>
        <Button class="w-fit" :disabled="!canBorrow || saving" @click="submit">
          {{ saving ? 'Đang lập phiếu…' : `Lập phiếu mượn (${cart.length} cuốn)` }}
        </Button>
      </CardContent>
    </Card>
  </div>
</template>

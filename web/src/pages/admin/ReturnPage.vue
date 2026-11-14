<script setup lang="ts">
import { Trash2Icon } from '@lucide/vue'
import { computed, ref } from 'vue'
import { RouterLink } from 'vue-router'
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
import { formatDate, formatMoney, returnCondition } from '@/lib/format'
import { selectClass } from '@/lib/ui'
import { useAuthStore } from '@/stores/auth'
import type { OpenLoanItem, ReturnCondition, ReturnResult } from '@/types/models'

// Màn hình Nhận trả (YC07): phạt trễ tính theo QĐ4, hư do thủ thư nhập, mất = giá sách.
interface Row { item: OpenLoanItem, condition: ReturnCondition, damageFee: number }

const auth = useAuthStore()
const barcode = ref('')
const error = ref('')
const rows = ref<Row[]>([])
const result = ref<ReturnResult | null>(null)
const saving = ref(false)

function rowFine(r: Row): number {
  const extra = r.condition === 'damaged' ? r.damageFee : r.condition === 'lost' ? r.item.price : 0
  return r.item.late_fine + extra
}
const total = computed(() => rows.value.reduce((sum, r) => sum + rowFine(r), 0))
const valid = computed(() => rows.value.length > 0 && rows.value.every(r => r.condition !== 'damaged' || r.damageFee > 0))

async function add() {
  error.value = ''
  const code = barcode.value.trim()
  if (!code) return
  if (rows.value.some(r => r.item.barcode === code)) {
    error.value = `Cuốn ${code} đã có trong danh sách`
    return
  }
  try {
    rows.value.push({ item: await adminApi.returnLookup(code), condition: 'normal', damageFee: 0 })
    barcode.value = ''
  } catch (err) {
    error.value = errorMessage(err)
  }
}

async function submit() {
  saving.value = true
  try {
    result.value = await adminApi.returnBooks(rows.value.map(r => ({
      barcode: r.item.barcode,
      condition: r.condition,
      damage_fee: r.condition === 'damaged' ? r.damageFee : 0,
    })))
    toast.success(`Đã nhận trả ${result.value.items.length} cuốn`)
    rows.value = []
  } catch (err) {
    notifyError(err)
  }
  finally {
    saving.value = false
  }
}
</script>

<template>
  <PageHeader title="Nhận trả sách" description="Quét mã vạch từng cuốn độc giả trả, chọn tình trạng rồi xác nhận." />

  <Card v-if="result" class="mb-6 max-w-3xl">
    <CardHeader>
      <CardTitle>Đã nhận trả</CardTitle>
      <CardDescription>Tổng tiền phạt phát sinh: {{ formatMoney(result.total_fines) }}</CardDescription>
    </CardHeader>
    <CardContent class="grid gap-3">
      <ul class="grid gap-1 text-sm">
        <li v-for="it in result.items" :key="it.barcode">
          <span class="font-mono text-xs">{{ it.barcode }}</span> · {{ it.title }} · {{ it.reader_name }} ·
          {{ returnCondition[it.condition] }}<template v-if="it.fines"> · phạt {{ formatMoney(it.fines) }}</template>
          <Badge v-if="it.held_for" variant="outline" class="ml-1">Để riêng cho {{ it.held_for }} (đặt giữ)</Badge>
        </li>
      </ul>
      <div class="flex gap-2">
        <Button v-if="result.total_fines > 0 && auth.can('fine:collect')" as-child>
          <RouterLink :to="{ name: 'admin.payments' }">Thu tiền phạt</RouterLink>
        </Button>
        <Button variant="outline" @click="result = null">Đóng</Button>
      </div>
    </CardContent>
  </Card>

  <Card>
    <CardContent class="grid gap-4">
      <form class="grid max-w-md gap-2" @submit.prevent="add">
        <Label for="barcode">Mã vạch</Label>
        <div class="flex gap-2">
          <Input id="barcode" v-model="barcode" placeholder="VD: C0000001" autocomplete="off" />
          <Button type="submit" variant="outline">Thêm</Button>
        </div>
        <p v-if="error" class="text-sm text-destructive">{{ error }}</p>
      </form>

      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Sách</TableHead>
            <TableHead>Độc giả</TableHead>
            <TableHead>Hạn trả</TableHead>
            <TableHead>Trễ</TableHead>
            <TableHead>Tình trạng</TableHead>
            <TableHead class="text-right">Phạt</TableHead>
            <TableHead />
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-for="(r, i) in rows" :key="r.item.item_id">
            <TableCell>
              <div class="font-medium">{{ r.item.title }}</div>
              <div class="font-mono text-xs text-muted-foreground">{{ r.item.barcode }}</div>
            </TableCell>
            <TableCell>{{ r.item.reader_name }}<div class="text-xs text-muted-foreground">{{ r.item.card_no }}</div></TableCell>
            <TableCell>{{ formatDate(r.item.due_date) }}</TableCell>
            <TableCell>
              <Badge v-if="r.item.days_late > 0" variant="destructive">{{ r.item.days_late }} ngày</Badge>
              <span v-else class="text-muted-foreground">—</span>
            </TableCell>
            <TableCell class="min-w-48">
              <select v-model="r.condition" :class="selectClass" aria-label="Tình trạng">
                <option value="normal">Bình thường</option>
                <option value="damaged">Hư</option>
                <option value="lost">Mất (phạt {{ formatMoney(r.item.price) }})</option>
              </select>
              <Input v-if="r.condition === 'damaged'" v-model.number="r.damageFee" type="number" min="1"
                placeholder="Tiền phạt hư" class="mt-1" aria-label="Tiền phạt hư" />
            </TableCell>
            <TableCell class="text-right tabular-nums">{{ formatMoney(rowFine(r)) }}</TableCell>
            <TableCell class="text-right">
              <Button size="icon-sm" variant="ghost" aria-label="Bỏ khỏi danh sách" @click="rows.splice(i, 1)">
                <Trash2Icon />
              </Button>
            </TableCell>
          </TableRow>
          <TableEmpty v-if="rows.length === 0" :colspan="7">Chưa quét cuốn nào.</TableEmpty>
        </TableBody>
      </Table>

      <div class="flex flex-wrap items-center gap-4">
        <span class="text-sm">Tổng phạt dự tính: <strong>{{ formatMoney(total) }}</strong></span>
        <Button :disabled="!valid || saving" @click="submit">
          {{ saving ? 'Đang lưu…' : `Xác nhận trả (${rows.length} cuốn)` }}
        </Button>
      </div>
    </CardContent>
  </Card>
</template>

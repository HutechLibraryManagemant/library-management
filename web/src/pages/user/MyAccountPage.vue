<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { toast } from 'vue-sonner'
import { errorMessage, notifyError } from '@/api/http'
import { meApi } from '@/api/library'
import ConfirmAction from '@/components/shared/ConfirmAction.vue'
import StatCard from '@/components/shared/StatCard.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Table, TableBody, TableCell, TableEmpty, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { fineReason, formatDate, formatDateTime, formatMoney, reservationStatus, returnCondition } from '@/lib/format'
import { useAuthStore } from '@/stores/auth'
import type { DebtInfo, MyLoanItem, ReaderRow, ReservationRow } from '@/types/models'

const auth = useAuthStore()
const card = ref<ReaderRow | null>(null)
const active = ref<MyLoanItem[]>([])
const history = ref<MyLoanItem[]>([])
const fines = ref<DebtInfo | null>(null)
const reservations = ref<ReservationRow[]>([])
const error = ref('')

async function load() {
  try {
    const [c, a, h, f] = await Promise.all([meApi.card(), meApi.loans('active'), meApi.loans('history'), meApi.fines()])
    card.value = c
    active.value = a
    history.value = h
    fines.value = f
    if (auth.can('self:reserve')) reservations.value = await meApi.reservations()
  } catch (err) {
    error.value = errorMessage(err)
  }
}

async function renew(item: MyLoanItem) {
  try {
    const r = await meApi.renew(item.item_id)
    toast.success(`Đã gia hạn "${r.title}" đến ${formatDate(r.due_date)}`)
    active.value = await meApi.loans('active')
  } catch (err) {
    notifyError(err)
  }
}

async function cancel(r: ReservationRow) {
  try {
    await meApi.cancelReservation(r.id)
    toast.success(`Đã hủy đặt giữ "${r.title}"`)
    reservations.value = await meApi.reservations()
  } catch (err) {
    notifyError(err)
  }
}

function renewHint(it: MyLoanItem): string {
  if (it.overdue) return 'Đã quá hạn'
  if (it.others_waiting > 0) return 'Có người đặt giữ'
  return 'Đã gia hạn tối đa'
}

onMounted(load)
</script>

<template>
  <h1 class="mb-6 text-2xl font-semibold tracking-tight">Tài khoản của tôi</h1>
  <p v-if="error" class="text-destructive">{{ error }}</p>

  <template v-else-if="card">
    <div class="mb-6 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
      <StatCard label="Số thẻ" :value="card.card_no ?? '—'"
        :hint="card.card_status === 'active' ? `Hạn đến ${formatDate(card.card_expires_at)}` : 'Thẻ đang bị khóa'" />
      <StatCard label="Đang mượn" :value="card.active_loans" />
      <StatCard label="Quá hạn" :value="card.overdue_loans" tone="danger" />
      <StatCard label="Tiền phạt còn nợ" :value="formatMoney(card.debt)" tone="danger" />
    </div>

    <Tabs default-value="loans">
      <TabsList>
        <TabsTrigger value="loans">Đang mượn ({{ active.length }})</TabsTrigger>
        <TabsTrigger value="history">Lịch sử</TabsTrigger>
        <TabsTrigger value="fines">Tiền phạt</TabsTrigger>
        <TabsTrigger v-if="auth.can('self:reserve')" value="reservations">Đặt giữ</TabsTrigger>
        <TabsTrigger value="card">Thẻ</TabsTrigger>
      </TabsList>

      <TabsContent value="loans">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Sách</TableHead>
              <TableHead>Mã vạch</TableHead>
              <TableHead>Ngày mượn</TableHead>
              <TableHead>Hạn trả</TableHead>
              <TableHead class="text-right">Gia hạn</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-for="it in active" :key="it.item_id">
              <TableCell class="font-medium">{{ it.title }}</TableCell>
              <TableCell class="font-mono text-xs">{{ it.barcode }}</TableCell>
              <TableCell>{{ formatDate(it.borrowed_at) }}</TableCell>
              <TableCell>
                {{ formatDate(it.due_date) }}
                <Badge v-if="it.overdue" variant="destructive" class="ml-1">Quá hạn</Badge>
              </TableCell>
              <TableCell class="text-right">
                <Button v-if="it.can_renew && auth.can('self:renew')" size="sm" variant="outline" @click="renew(it)">
                  Gia hạn
                </Button>
                <span v-else class="text-xs text-muted-foreground">{{ renewHint(it) }}</span>
              </TableCell>
            </TableRow>
            <TableEmpty v-if="active.length === 0" :colspan="5">Bạn không mượn cuốn nào.</TableEmpty>
          </TableBody>
        </Table>
      </TabsContent>

      <TabsContent value="history">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Sách</TableHead>
              <TableHead>Ngày mượn</TableHead>
              <TableHead>Ngày trả</TableHead>
              <TableHead>Tình trạng khi trả</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-for="it in history" :key="it.item_id">
              <TableCell class="font-medium">{{ it.title }}</TableCell>
              <TableCell>{{ formatDate(it.borrowed_at) }}</TableCell>
              <TableCell>{{ formatDateTime(it.returned_at) }}</TableCell>
              <TableCell>{{ it.return_condition ? returnCondition[it.return_condition] : '—' }}</TableCell>
            </TableRow>
            <TableEmpty v-if="history.length === 0" :colspan="4">Chưa có lịch sử mượn.</TableEmpty>
          </TableBody>
        </Table>
      </TabsContent>

      <TabsContent v-if="fines" value="fines" class="grid gap-4">
        <p class="text-sm">
          Tổng phạt {{ formatMoney(fines.total_fines) }} · đã nộp {{ formatMoney(fines.total_paid) }} ·
          <strong>còn nợ {{ formatMoney(fines.debt) }}</strong>. Nộp tiền phạt tại quầy thủ thư.
        </p>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Ngày</TableHead>
              <TableHead>Lý do</TableHead>
              <TableHead>Sách</TableHead>
              <TableHead class="text-right">Số tiền</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-for="f in fines.fines" :key="f.id">
              <TableCell>{{ formatDate(f.created_at) }}</TableCell>
              <TableCell>{{ fineReason[f.reason] }}</TableCell>
              <TableCell>{{ f.title }}</TableCell>
              <TableCell class="text-right tabular-nums">{{ formatMoney(f.amount) }}</TableCell>
            </TableRow>
            <TableEmpty v-if="fines.fines.length === 0" :colspan="4">Bạn chưa bị phạt lần nào.</TableEmpty>
          </TableBody>
        </Table>
        <Card v-if="fines.payments.length > 0">
          <CardHeader><CardTitle>Đã nộp</CardTitle></CardHeader>
          <CardContent>
            <ul class="grid gap-1 text-sm">
              <li v-for="p in fines.payments" :key="p.id">
                {{ formatDateTime(p.created_at) }} — {{ formatMoney(p.amount) }} (thu bởi {{ p.collected_by }})
              </li>
            </ul>
          </CardContent>
        </Card>
      </TabsContent>

      <TabsContent v-if="auth.can('self:reserve')" value="reservations">
        <p class="mb-2 text-sm text-muted-foreground">
          Đặt giữ từ trang chi tiết của sách đang hết.
          <RouterLink :to="{ name: 'home' }" class="underline">Tra cứu sách</RouterLink>
        </p>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Sách</TableHead>
              <TableHead>Ngày đặt</TableHead>
              <TableHead>Trạng thái</TableHead>
              <TableHead>Ghi chú</TableHead>
              <TableHead class="text-right" />
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-for="r in reservations" :key="r.id">
              <TableCell class="font-medium">{{ r.title }}</TableCell>
              <TableCell>{{ formatDate(r.created_at) }}</TableCell>
              <TableCell><Badge :variant="reservationStatus[r.status].variant">{{ reservationStatus[r.status].label }}</Badge></TableCell>
              <TableCell class="text-sm">
                <template v-if="r.status === 'waiting'">Bạn xếp thứ {{ r.position }}</template>
                <template v-else-if="r.status === 'ready'">Đến lấy trước hết ngày {{ formatDate(r.expires_at) }}</template>
              </TableCell>
              <TableCell class="text-right">
                <ConfirmAction v-if="r.status === 'waiting' || r.status === 'ready'" title="Hủy đặt giữ?"
                  :description="`Hủy lượt đặt giữ sách “${r.title}”.`" confirm-text="Hủy đặt giữ" @confirm="cancel(r)">
                  <Button size="sm" variant="ghost">Hủy</Button>
                </ConfirmAction>
              </TableCell>
            </TableRow>
            <TableEmpty v-if="reservations.length === 0" :colspan="5">Bạn chưa đặt giữ sách nào.</TableEmpty>
          </TableBody>
        </Table>
      </TabsContent>

      <TabsContent value="card">
        <dl class="grid max-w-lg grid-cols-[9rem_1fr] gap-x-4 gap-y-2 text-sm">
          <dt class="text-muted-foreground">Họ tên</dt>
          <dd>{{ card.full_name }}</dd>
          <dt class="text-muted-foreground">Email</dt>
          <dd>{{ card.email }}</dd>
          <dt class="text-muted-foreground">Ngày sinh</dt>
          <dd>{{ formatDate(card.date_of_birth) }}</dd>
          <dt class="text-muted-foreground">Điện thoại</dt>
          <dd>{{ card.phone ?? '—' }}</dd>
          <dt class="text-muted-foreground">Ngày lập thẻ</dt>
          <dd>{{ formatDate(card.card_issued_at) }}</dd>
          <dt class="text-muted-foreground">Hạn thẻ</dt>
          <dd>{{ formatDate(card.card_expires_at) }}</dd>
        </dl>
        <Button as-child variant="outline" size="sm" class="mt-4">
          <RouterLink :to="{ name: 'change-password' }">Đổi mật khẩu</RouterLink>
        </Button>
      </TabsContent>
    </Tabs>
  </template>
  <p v-else class="text-muted-foreground">Đang tải…</p>
</template>

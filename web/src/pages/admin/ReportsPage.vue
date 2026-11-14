<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { notifyError } from '@/api/http'
import { adminApi } from '@/api/library'
import PageHeader from '@/components/shared/PageHeader.vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Table, TableBody, TableCell, TableEmpty, TableFooter, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { formatDate, formatMoney, todayISO } from '@/lib/format'
import type { CategoryLoanRow, OverdueRow, ReaderRow } from '@/types/models'

// YC13: lượt mượn theo thể loại, sách trả trễ, độc giả còn nợ.
const today = todayISO()
const from = ref(`${today.slice(0, 8)}01`)
const to = ref(today)
const byCategory = ref<CategoryLoanRow[]>([])
const overdue = ref<OverdueRow[]>([])
const debtors = ref<ReaderRow[]>([])

const totalLoans = computed(() => byCategory.value.reduce((s, r) => s + r.loans, 0))
const totalDebt = computed(() => debtors.value.reduce((s, r) => s + r.debt, 0))

async function loadByCategory() {
  try {
    byCategory.value = (await adminApi.loansByCategory(from.value, to.value)).rows
  } catch (err) {
    notifyError(err)
  }
}

onMounted(async () => {
  await loadByCategory()
  try {
    const [o, d] = await Promise.all([adminApi.overdue(), adminApi.debtors()])
    overdue.value = o.rows
    debtors.value = d.rows
  } catch (err) {
    notifyError(err)
  }
})
</script>

<template>
  <PageHeader title="Báo cáo" />
  <Card>
    <CardContent>
      <Tabs default-value="category">
        <TabsList>
          <TabsTrigger value="category">Lượt mượn theo thể loại</TabsTrigger>
          <TabsTrigger value="overdue">Sách trả trễ ({{ overdue.length }})</TabsTrigger>
          <TabsTrigger value="debtors">Độc giả còn nợ ({{ debtors.length }})</TabsTrigger>
        </TabsList>

        <TabsContent value="category" class="grid gap-4">
          <form class="flex flex-wrap items-end gap-3" @submit.prevent="loadByCategory">
            <div class="grid gap-1.5"><Label for="from">Từ ngày</Label><Input id="from" v-model="from" type="date" /></div>
            <div class="grid gap-1.5"><Label for="to">Đến ngày</Label><Input id="to" v-model="to" type="date" /></div>
            <Button type="submit" variant="outline">Xem</Button>
          </form>
          <Table>
            <TableHeader>
              <TableRow><TableHead>Thể loại</TableHead><TableHead class="text-right">Lượt mượn</TableHead><TableHead class="text-right">Số độc giả</TableHead><TableHead class="text-right">Tỷ lệ</TableHead></TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-for="r in byCategory" :key="r.category">
                <TableCell>{{ r.category }}</TableCell>
                <TableCell class="text-right tabular-nums">{{ r.loans }}</TableCell>
                <TableCell class="text-right tabular-nums">{{ r.readers }}</TableCell>
                <TableCell class="text-right tabular-nums">{{ Math.round((r.loans / totalLoans) * 100) }}%</TableCell>
              </TableRow>
              <TableEmpty v-if="byCategory.length === 0" :colspan="4">Không có lượt mượn trong khoảng này.</TableEmpty>
            </TableBody>
            <TableFooter v-if="byCategory.length">
              <TableRow><TableCell>Tổng</TableCell><TableCell class="text-right tabular-nums">{{ totalLoans }}</TableCell><TableCell colspan="2" /></TableRow>
            </TableFooter>
          </Table>
        </TabsContent>

        <TabsContent value="overdue">
          <Table>
            <TableHeader>
              <TableRow><TableHead>Độc giả</TableHead><TableHead>Sách</TableHead><TableHead>Hạn trả</TableHead><TableHead class="text-right">Trễ</TableHead><TableHead class="text-right">Phạt dự tính</TableHead></TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-for="r in overdue" :key="r.barcode">
                <TableCell>{{ r.reader_name }}<div class="text-xs text-muted-foreground">{{ r.card_no }}<template v-if="r.phone"> · {{ r.phone }}</template></div></TableCell>
                <TableCell>{{ r.title }} <span class="font-mono text-xs text-muted-foreground">{{ r.barcode }}</span></TableCell>
                <TableCell>{{ formatDate(r.due_date) }}</TableCell>
                <TableCell class="text-right tabular-nums">{{ r.days_late }} ngày</TableCell>
                <TableCell class="text-right tabular-nums">{{ formatMoney(r.late_fine) }}</TableCell>
              </TableRow>
              <TableEmpty v-if="overdue.length === 0" :colspan="5">Không có sách quá hạn.</TableEmpty>
            </TableBody>
          </Table>
        </TabsContent>

        <TabsContent value="debtors">
          <Table>
            <TableHeader>
              <TableRow><TableHead>Độc giả</TableHead><TableHead>Số thẻ</TableHead><TableHead>Điện thoại</TableHead><TableHead class="text-right">Còn nợ</TableHead></TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-for="r in debtors" :key="r.id">
                <TableCell>{{ r.full_name }}</TableCell>
                <TableCell class="font-mono text-xs">{{ r.card_no }}</TableCell>
                <TableCell>{{ r.phone ?? '—' }}</TableCell>
                <TableCell class="text-right tabular-nums">{{ formatMoney(r.debt) }}</TableCell>
              </TableRow>
              <TableEmpty v-if="debtors.length === 0" :colspan="4">Không độc giả nào còn nợ.</TableEmpty>
            </TableBody>
            <TableFooter v-if="debtors.length">
              <TableRow><TableCell colspan="3">Tổng</TableCell><TableCell class="text-right tabular-nums">{{ formatMoney(totalDebt) }}</TableCell></TableRow>
            </TableFooter>
          </Table>
        </TabsContent>
      </Tabs>
    </CardContent>
  </Card>
</template>

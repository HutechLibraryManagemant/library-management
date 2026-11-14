<script setup lang="ts">
import { ref, watch } from 'vue'
import { toast } from 'vue-sonner'
import { notifyError } from '@/api/http'
import { adminApi } from '@/api/library'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Table, TableBody, TableCell, TableEmpty, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { copyStatus, formatDate } from '@/lib/format'
import type { CopyRow } from '@/types/models'

// Tiếp nhận sách (YC04): mỗi cuốn có mã vạch riêng do hệ thống sinh.
const props = defineProps<{ bookId: number | null, title: string }>()
const open = defineModel<boolean>('open', { required: true })
const emit = defineEmits<{ changed: [] }>()

const copies = ref<CopyRow[]>([])
const count = ref(1)
const saving = ref(false)

watch(open, async (isOpen) => {
  if (!isOpen || !props.bookId) return
  count.value = 1
  try {
    copies.value = await adminApi.copies(props.bookId)
  } catch (err) {
    notifyError(err)
  }
})

async function add() {
  if (!props.bookId) return
  saving.value = true
  try {
    const before = copies.value.length
    copies.value = await adminApi.addCopies(props.bookId, count.value)
    toast.success(`Đã nhập ${copies.value.length - before} cuốn`)
    emit('changed')
  } catch (err) {
    notifyError(err)
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent class="max-h-[90vh] overflow-y-auto sm:max-w-2xl">
      <DialogHeader>
        <DialogTitle>Cuốn sách: {{ title }}</DialogTitle>
        <DialogDescription>{{ copies.length }} cuốn. Cuốn mới nhập sẽ được giữ ngay cho người đang chờ đặt giữ (nếu có).</DialogDescription>
      </DialogHeader>
      <form class="flex items-end gap-2" @submit.prevent="add">
        <div class="grid gap-2">
          <Label for="count">Nhập thêm (cuốn)</Label>
          <Input id="count" v-model.number="count" type="number" min="1" max="50" class="w-28" />
        </div>
        <Button type="submit" :disabled="saving || count < 1 || count > 50">Tiếp nhận</Button>
      </form>
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Mã vạch</TableHead>
            <TableHead>Trạng thái</TableHead>
            <TableHead>Ngày nhập</TableHead>
            <TableHead>Ghi chú</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-for="c in copies" :key="c.id">
            <TableCell class="font-mono text-xs">{{ c.barcode }}</TableCell>
            <TableCell><Badge :variant="copyStatus[c.status].variant">{{ copyStatus[c.status].label }}</Badge></TableCell>
            <TableCell>{{ formatDate(c.received_at) }}</TableCell>
            <TableCell class="text-sm">
              <template v-if="c.borrower_name">{{ c.borrower_name }}, hạn {{ formatDate(c.due_date) }}</template>
              <template v-else-if="c.held_for">Giữ cho {{ c.held_for }}</template>
            </TableCell>
          </TableRow>
          <TableEmpty v-if="copies.length === 0" :colspan="4">Chưa có cuốn nào.</TableEmpty>
        </TableBody>
      </Table>
    </DialogContent>
  </Dialog>
</template>

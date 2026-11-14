<script setup lang="ts">
import { PlusIcon, SearchIcon } from '@lucide/vue'
import { onMounted, ref } from 'vue'
import { toast } from 'vue-sonner'
import { notifyError } from '@/api/http'
import { adminApi } from '@/api/library'
import BookFormDialog from '@/components/admin/BookFormDialog.vue'
import CopiesDialog from '@/components/admin/CopiesDialog.vue'
import ConfirmAction from '@/components/shared/ConfirmAction.vue'
import PageHeader from '@/components/shared/PageHeader.vue'
import Pager from '@/components/shared/Pager.vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Table, TableBody, TableCell, TableEmpty, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import type { BookSummary, PageResult } from '@/types/models'

const q = ref('')
const page = ref(1)
const result = ref<PageResult<BookSummary> | null>(null)
const formOpen = ref(false)
const editingId = ref<number | null>(null)
const copiesOpen = ref(false)
const copiesBook = ref<BookSummary | null>(null)

async function load(p = page.value) {
  page.value = p
  try {
    result.value = await adminApi.books({ q: q.value.trim() || undefined, page: p })
  } catch (err) {
    notifyError(err)
  }
}

function openForm(id: number | null) {
  editingId.value = id
  formOpen.value = true
}

function openCopies(b: BookSummary) {
  copiesBook.value = b
  copiesOpen.value = true
}

async function remove(b: BookSummary) {
  try {
    await adminApi.deleteBook(b.id)
    toast.success(`Đã xóa "${b.title}"`)
    await load()
  } catch (err) {
    notifyError(err)
  }
}

onMounted(() => load(1))
</script>

<template>
  <PageHeader title="Quản lý sách" description="Đầu sách và các cuốn sách của thư viện (QĐ2: chỉ nhận sách xuất bản trong số năm quy định).">
    <Button @click="openForm(null)"><PlusIcon />Thêm đầu sách</Button>
  </PageHeader>

  <Card>
    <CardContent class="grid gap-4">
      <form class="flex max-w-md gap-2" @submit.prevent="load(1)">
        <Input v-model="q" placeholder="Tên sách, tác giả, thể loại, ISBN…" aria-label="Tìm sách" />
        <Button type="submit" variant="outline"><SearchIcon />Tìm</Button>
      </form>
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Tên sách</TableHead>
            <TableHead>Thể loại</TableHead>
            <TableHead>Năm</TableHead>
            <TableHead>Sẵn sàng / tổng</TableHead>
            <TableHead class="text-right" />
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-for="b in result?.data ?? []" :key="b.id">
            <TableCell>
              <div class="font-medium">{{ b.title }}</div>
              <div class="text-xs text-muted-foreground">{{ b.authors || 'Chưa rõ tác giả' }}<template v-if="b.isbn"> · ISBN {{ b.isbn }}</template></div>
            </TableCell>
            <TableCell>{{ b.category_name }}</TableCell>
            <TableCell>{{ b.publish_year }}</TableCell>
            <TableCell class="tabular-nums">{{ b.available_copies }} / {{ b.total_copies }}</TableCell>
            <TableCell class="text-right">
              <div class="flex justify-end gap-1">
                <Button size="sm" variant="outline" @click="openCopies(b)">Cuốn sách</Button>
                <Button size="sm" variant="ghost" @click="openForm(b.id)">Sửa</Button>
                <ConfirmAction title="Xóa đầu sách?" :description="`Xóa “${b.title}”. Chỉ xóa được đầu sách chưa nhập cuốn nào.`"
                  confirm-text="Xóa" @confirm="remove(b)">
                  <Button size="sm" variant="ghost" class="text-destructive">Xóa</Button>
                </ConfirmAction>
              </div>
            </TableCell>
          </TableRow>
          <TableEmpty v-if="result && result.data.length === 0" :colspan="5">Chưa có đầu sách phù hợp.</TableEmpty>
        </TableBody>
      </Table>
      <Pager v-if="result" :meta="result.meta" @change="load" />
    </CardContent>
  </Card>

  <BookFormDialog v-model:open="formOpen" :book-id="editingId" @saved="load()" />
  <CopiesDialog v-model:open="copiesOpen" :book-id="copiesBook?.id ?? null" :title="copiesBook?.title ?? ''" @changed="load()" />
</template>

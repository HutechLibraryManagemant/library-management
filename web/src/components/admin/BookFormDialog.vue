<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { toast } from 'vue-sonner'
import { errorMessage } from '@/api/http'
import { adminApi } from '@/api/library'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { selectClass } from '@/lib/ui'
import type { BookDetail, NamedItem } from '@/types/models'

// Form đầu sách (YC04). Năm xuất bản kiểm theo QĐ2 ở server.
const props = defineProps<{ bookId: number | null }>()
const open = defineModel<boolean>('open', { required: true })
const emit = defineEmits<{ saved: [book: BookDetail] }>()

interface BookForm {
  title: string
  isbn: string
  category_id: number
  publisher_id: number | null
  publish_year: number
  pages: number | undefined
  price: number
  description: string
  author_ids: number[]
}
const blank = (): BookForm => ({
  title: '', isbn: '', category_id: 0, publisher_id: null, publish_year: new Date().getFullYear(),
  pages: undefined, price: 0, description: '', author_ids: [],
})
const form = reactive<BookForm>(blank())
const categories = ref<NamedItem[]>([])
const publishers = ref<NamedItem[]>([])
const authors = ref<NamedItem[]>([])
const authorFilter = ref('')
const error = ref('')
const saving = ref(false)

const shownAuthors = computed(() => {
  const f = authorFilter.value.trim().toLowerCase()
  return f ? authors.value.filter(a => a.name.toLowerCase().includes(f)) : authors.value
})

watch(open, async (isOpen) => {
  if (!isOpen) return
  error.value = ''
  authorFilter.value = ''
  Object.assign(form, blank())
  try {
    const [c, p, a] = await Promise.all([
      adminApi.listNamed('categories'), adminApi.listNamed('publishers'), adminApi.listNamed('authors'),
    ])
    categories.value = c
    publishers.value = p
    authors.value = a
    if (props.bookId) {
      const b = await adminApi.book(props.bookId)
      Object.assign(form, {
        title: b.title, isbn: b.isbn ?? '', category_id: b.category_id, publisher_id: b.publisher_id,
        publish_year: b.publish_year, pages: b.pages ?? undefined, price: b.price, description: b.description ?? '',
        author_ids: [...b.author_ids],
      })
    } else if (c[0]) {
      form.category_id = c[0].id
    }
  } catch (err) {
    error.value = errorMessage(err)
  }
})

function toggleAuthor(id: number, on: boolean) {
  form.author_ids = on ? [...form.author_ids, id] : form.author_ids.filter(a => a !== id)
}

async function submit() {
  error.value = ''
  saving.value = true
  try {
    const input = { ...form, isbn: form.isbn.trim() || null, pages: form.pages || null, description: form.description.trim() || null }
    const saved = props.bookId ? await adminApi.updateBook(props.bookId, input) : await adminApi.createBook(input)
    toast.success(props.bookId ? 'Đã cập nhật đầu sách' : `Đã thêm "${saved.title}"`)
    emit('saved', saved)
    open.value = false
  } catch (err) {
    error.value = errorMessage(err)
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent class="max-h-[90vh] overflow-y-auto sm:max-w-2xl">
      <DialogHeader>
        <DialogTitle>{{ bookId ? 'Sửa đầu sách' : 'Thêm đầu sách' }}</DialogTitle>
        <DialogDescription>Sau khi lưu, nhập số cuốn ở nút “Cuốn sách”.</DialogDescription>
      </DialogHeader>
      <form id="book-form" class="grid gap-4 sm:grid-cols-2" @submit.prevent="submit">
        <div class="grid gap-2 sm:col-span-2">
          <Label for="title">Tên sách *</Label>
          <Input id="title" v-model="form.title" maxlength="255" required />
        </div>
        <div class="grid gap-2">
          <Label for="category">Thể loại *</Label>
          <select id="category" v-model.number="form.category_id" :class="selectClass" required>
            <option v-for="c in categories" :key="c.id" :value="c.id">{{ c.name }}</option>
          </select>
        </div>
        <div class="grid gap-2">
          <Label for="publisher">Nhà xuất bản</Label>
          <select id="publisher" v-model="form.publisher_id" :class="selectClass">
            <option :value="null">—</option>
            <option v-for="p in publishers" :key="p.id" :value="p.id">{{ p.name }}</option>
          </select>
        </div>
        <div class="grid gap-2">
          <Label for="year">Năm xuất bản *</Label>
          <Input id="year" v-model.number="form.publish_year" type="number" required />
        </div>
        <div class="grid gap-2">
          <Label for="isbn">ISBN</Label>
          <Input id="isbn" v-model="form.isbn" maxlength="17" />
        </div>
        <div class="grid gap-2">
          <Label for="pages">Số trang</Label>
          <Input id="pages" v-model.number="form.pages" type="number" min="1" />
        </div>
        <div class="grid gap-2">
          <Label for="price">Giá (đồng) — dùng để phạt khi mất</Label>
          <Input id="price" v-model.number="form.price" type="number" min="0" />
        </div>
        <div class="grid gap-2 sm:col-span-2">
          <Label>Tác giả ({{ form.author_ids.length }} đã chọn)</Label>
          <Input v-model="authorFilter" placeholder="Lọc tác giả…" aria-label="Lọc tác giả" />
          <div class="grid max-h-36 gap-1.5 overflow-y-auto rounded-lg border p-2 sm:grid-cols-2">
            <label v-for="a in shownAuthors" :key="a.id" class="flex items-center gap-2 text-sm">
              <Checkbox :model-value="form.author_ids.includes(a.id)"
                @update:model-value="(v) => toggleAuthor(a.id, v === true)" />
              {{ a.name }}
            </label>
            <span v-if="authors.length === 0" class="text-sm text-muted-foreground">Chưa có tác giả — thêm ở trang Danh mục.</span>
          </div>
        </div>
        <div class="grid gap-2 sm:col-span-2">
          <Label for="desc">Mô tả</Label>
          <Textarea id="desc" v-model="form.description" rows="3" />
        </div>
        <p v-if="error" class="text-sm text-destructive sm:col-span-2">{{ error }}</p>
      </form>
      <DialogFooter>
        <Button variant="outline" @click="open = false">Hủy</Button>
        <Button type="submit" form="book-form" :disabled="saving">{{ saving ? 'Đang lưu…' : 'Lưu' }}</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { toast } from 'vue-sonner'
import { errorMessage, notifyError } from '@/api/http'
import { adminApi, type CatalogKind } from '@/api/library'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Table, TableBody, TableCell, TableEmpty, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import type { NamedItem } from '@/types/models'

// Một danh mục (thể loại / tác giả / NXB): danh sách + form thêm/sửa tại chỗ.
const props = defineProps<{ kind: CatalogKind, label: string }>()

const items = ref<NamedItem[]>([])
const form = reactive<{ id?: number, name: string, address: string }>({ name: '', address: '' })
const filter = ref('')
const error = ref('')
const withAddress = props.kind === 'publishers'

async function load() {
  try {
    items.value = await adminApi.listNamed(props.kind)
  } catch (err) {
    notifyError(err)
  }
}

function edit(item: NamedItem) {
  Object.assign(form, { id: item.id, name: item.name, address: item.address ?? '' })
}

function reset() {
  Object.assign(form, { id: undefined, name: '', address: '' })
  error.value = ''
}

async function save() {
  error.value = ''
  try {
    const saved = await adminApi.saveNamed(props.kind, { ...form, address: form.address.trim() || null })
    toast.success(form.id ? `Đã sửa "${saved.name}"` : `Đã thêm "${saved.name}"`)
    reset()
    await load()
  } catch (err) {
    error.value = errorMessage(err)
  }
}

const shown = () => {
  const f = filter.value.trim().toLowerCase()
  return f ? items.value.filter(i => i.name.toLowerCase().includes(f)) : items.value
}

onMounted(load)
</script>

<template>
  <div class="grid gap-4">
    <form class="flex flex-wrap items-start gap-2" @submit.prevent="save">
      <Input v-model="form.name" :placeholder="`Tên ${label.toLowerCase()}`" class="w-64" required :aria-label="`Tên ${label}`" />
      <Input v-if="withAddress" v-model="form.address" placeholder="Địa chỉ" class="w-64" aria-label="Địa chỉ" />
      <Button type="submit">{{ form.id ? 'Lưu' : 'Thêm' }}</Button>
      <Button v-if="form.id" type="button" variant="ghost" @click="reset">Hủy sửa</Button>
      <p v-if="error" class="w-full text-sm text-destructive">{{ error }}</p>
    </form>
    <Input v-model="filter" placeholder="Lọc…" class="max-w-xs" :aria-label="`Lọc ${label}`" />
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead>{{ label }}</TableHead>
          <TableHead v-if="withAddress">Địa chỉ</TableHead>
          <TableHead class="text-right" />
        </TableRow>
      </TableHeader>
      <TableBody>
        <TableRow v-for="i in shown()" :key="i.id">
          <TableCell class="font-medium">{{ i.name }}</TableCell>
          <TableCell v-if="withAddress">{{ i.address ?? '—' }}</TableCell>
          <TableCell class="text-right"><Button size="sm" variant="ghost" @click="edit(i)">Sửa</Button></TableCell>
        </TableRow>
        <TableEmpty v-if="items.length === 0" :colspan="withAddress ? 3 : 2">Chưa có dữ liệu.</TableEmpty>
      </TableBody>
    </Table>
  </div>
</template>

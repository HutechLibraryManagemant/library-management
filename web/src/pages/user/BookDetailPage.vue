<script setup lang="ts">
import { ArrowLeftIcon, BookmarkPlusIcon } from '@lucide/vue'
import { onMounted, ref } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { toast } from 'vue-sonner'
import { errorMessage, notifyError } from '@/api/http'
import { meApi, publicApi } from '@/api/library'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { formatMoney } from '@/lib/format'
import { useAuthStore } from '@/stores/auth'
import type { BookDetail, ReservationRow } from '@/types/models'

const route = useRoute()
const auth = useAuthStore()
const book = ref<BookDetail | null>(null)
const mine = ref<ReservationRow | null>(null) // lượt đặt giữ đang mở của mình cho sách này
const error = ref('')
const reserving = ref(false)

async function load() {
  try {
    book.value = await publicApi.getBook(Number(route.params.id))
    if (auth.can('self:reserve')) {
      const list = await meApi.reservations()
      mine.value = list.find(r => r.book_id === book.value?.id && (r.status === 'waiting' || r.status === 'ready')) ?? null
    }
  } catch (err) {
    error.value = errorMessage(err)
  }
}

async function reserve() {
  if (!book.value) return
  reserving.value = true
  try {
    const r = await meApi.reserve(book.value.id)
    toast.success(`Đã đặt giữ, bạn xếp thứ ${r.position}. Sách về thư viện sẽ được giữ cho bạn.`)
    await load()
  } catch (err) {
    notifyError(err)
  } finally {
    reserving.value = false
  }
}

onMounted(load)
</script>

<template>
  <RouterLink :to="{ name: 'home' }" class="mb-4 inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-foreground">
    <ArrowLeftIcon class="size-4" />
    Về tra cứu
  </RouterLink>

  <p v-if="error" class="text-destructive">{{ error }}</p>
  <Card v-else-if="book" class="max-w-3xl">
    <CardHeader>
      <CardTitle class="text-2xl">{{ book.title }}</CardTitle>
      <CardDescription>{{ book.authors || 'Chưa rõ tác giả' }}</CardDescription>
    </CardHeader>
    <CardContent class="grid gap-6">
      <dl class="grid grid-cols-[8rem_1fr] gap-x-4 gap-y-2 text-sm">
        <dt class="text-muted-foreground">Thể loại</dt>
        <dd>{{ book.category_name }}</dd>
        <dt class="text-muted-foreground">Nhà xuất bản</dt>
        <dd>{{ book.publisher_name ?? '—' }}</dd>
        <dt class="text-muted-foreground">Năm xuất bản</dt>
        <dd>{{ book.publish_year }}</dd>
        <dt class="text-muted-foreground">ISBN</dt>
        <dd>{{ book.isbn ?? '—' }}</dd>
        <dt class="text-muted-foreground">Số trang</dt>
        <dd>{{ book.pages ?? '—' }}</dd>
        <dt class="text-muted-foreground">Giá</dt>
        <dd>{{ book.price ? formatMoney(book.price) : '—' }}</dd>
      </dl>
      <p v-if="book.description" class="whitespace-pre-line text-sm leading-relaxed">{{ book.description }}</p>

      <div class="flex flex-wrap items-center gap-3 rounded-lg border p-4">
        <Badge :variant="book.available_copies > 0 ? 'default' : 'secondary'">
          {{ book.available_copies > 0 ? `Còn ${book.available_copies}/${book.total_copies} cuốn` : 'Đang hết sách' }}
        </Badge>
        <span v-if="mine" class="text-sm">
          {{ mine.status === 'ready' ? 'Sách đã về, đang giữ cho bạn.' : `Bạn đã đặt giữ, xếp thứ ${mine.position}.` }}
          <RouterLink :to="{ name: 'me' }" class="underline">Xem ở Tài khoản của tôi</RouterLink>
        </span>
        <span v-else-if="book.available_copies > 0" class="text-sm text-muted-foreground">
          Mang thẻ thư viện đến quầy để mượn.
        </span>
        <template v-else>
          <span class="text-sm text-muted-foreground">
            {{ book.waiting_reservations > 0 ? `${book.waiting_reservations} người đang chờ.` : 'Chưa ai đặt giữ.' }}
          </span>
          <Button v-if="auth.can('self:reserve')" size="sm" :disabled="reserving" class="ml-auto" @click="reserve">
            <BookmarkPlusIcon />
            Đặt giữ sách này
          </Button>
          <Button v-else-if="!auth.user" as-child size="sm" variant="outline" class="ml-auto">
            <RouterLink :to="{ name: 'login', query: { redirect: route.fullPath } }">Đăng nhập để đặt giữ</RouterLink>
          </Button>
        </template>
      </div>
    </CardContent>
  </Card>
  <p v-else class="text-muted-foreground">Đang tải…</p>
</template>

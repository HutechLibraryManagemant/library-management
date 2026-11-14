<script setup lang="ts">
import { SearchIcon } from '@lucide/vue'
import { onMounted, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { notifyError } from '@/api/http'
import { publicApi } from '@/api/library'
import Pager from '@/components/shared/Pager.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { selectClass } from '@/lib/ui'
import type { BookSummary, NamedItem, PageResult } from '@/types/models'

// Từ khóa, thể loại, trang nằm trên URL để tải lại hay gửi link vẫn giữ kết quả
const route = useRoute()
const router = useRouter()
const q = ref(String(route.query.q ?? ''))
const categoryId = ref(Number(route.query.category_id ?? 0))
const categories = ref<NamedItem[]>([])
const result = ref<PageResult<BookSummary> | null>(null)
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    result.value = await publicApi.searchBooks({
      q: String(route.query.q ?? ''),
      category_id: Number(route.query.category_id ?? 0) || undefined,
      page: Number(route.query.page ?? 1),
      page_size: 12,
    })
  } catch (err) {
    notifyError(err)
  } finally {
    loading.value = false
  }
}

function search(page = 1) {
  router.replace({
    query: { q: q.value.trim() || undefined, category_id: categoryId.value || undefined, page: page > 1 ? page : undefined },
  })
}

watch(() => route.query, load)
onMounted(async () => {
  await load()
  categories.value = await publicApi.categories().catch(() => [])
})
</script>

<template>
  <section class="mx-auto max-w-3xl pt-6 text-center">
    <h1 class="text-3xl font-semibold tracking-tight">Tra cứu sách</h1>
    <p class="mt-2 text-muted-foreground">Tìm theo tên sách, tác giả, thể loại hoặc ISBN.</p>
    <form class="mt-6 flex flex-col gap-2 sm:flex-row" @submit.prevent="search()">
      <Input v-model="q" placeholder="Nhập từ khóa…" class="h-10 flex-1" aria-label="Từ khóa" />
      <select v-model.number="categoryId" :class="selectClass" class="h-10 sm:w-48" aria-label="Thể loại">
        <option :value="0">Mọi thể loại</option>
        <option v-for="c in categories" :key="c.id" :value="c.id">{{ c.name }}</option>
      </select>
      <Button type="submit" class="h-10">
        <SearchIcon />
        Tìm
      </Button>
    </form>
  </section>

  <section class="mt-10">
    <p v-if="loading && !result" class="text-center text-muted-foreground">Đang tải…</p>
    <p v-else-if="result && result.data.length === 0" class="text-center text-muted-foreground">
      Không tìm thấy sách phù hợp.
    </p>
    <div v-else-if="result" class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
      <RouterLink v-for="b in result.data" :key="b.id" :to="{ name: 'book-detail', params: { id: b.id } }"
        class="rounded-xl transition hover:ring-2 hover:ring-ring/40">
        <Card class="h-full">
          <CardHeader>
            <CardTitle class="leading-snug">{{ b.title }}</CardTitle>
            <CardDescription>{{ b.authors || 'Chưa rõ tác giả' }}</CardDescription>
          </CardHeader>
          <CardContent class="mt-auto flex items-center justify-between gap-2 text-sm text-muted-foreground">
            <span>{{ b.category_name }} · {{ b.publish_year }}</span>
            <Badge :variant="b.available_copies > 0 ? 'default' : 'secondary'">
              {{ b.available_copies > 0 ? `Còn ${b.available_copies}/${b.total_copies}` : 'Đang hết' }}
            </Badge>
          </CardContent>
        </Card>
      </RouterLink>
    </div>
    <Pager v-if="result" :meta="result.meta" @change="search" />
  </section>
</template>

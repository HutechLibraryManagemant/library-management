<script lang="ts" setup>
import type { BookSummary, NamedItem, PageResult } from '#/types/models';

import { computed, onMounted, ref, watch } from 'vue';
import { RouterLink, useRoute, useRouter } from 'vue-router';

import { Button, CheckableTag, Empty, InputSearch, Pagination, Skeleton, SkeletonImage, Tag } from 'ant-design-vue';

import { publicApi } from '#/api';
import BookCover from '#/components/book-cover.vue';

defineOptions({ name: 'Home' });

const PAGE_SIZE = 18;

// Từ khóa, thể loại, trang nằm trên URL để tải lại hay gửi link vẫn giữ kết quả
const route = useRoute();
const router = useRouter();
const q = ref(String(route.query.q ?? ''));
const categoryId = ref(Number(route.query.category_id ?? 0));
const categories = ref<NamedItem[]>([]);
const result = ref<null | PageResult<BookSummary>>(null);
const loading = ref(false);

const searched = computed(() => String(route.query.q ?? ''));
const filtered = computed(() => Boolean(route.query.q || route.query.category_id));

async function load() {
  loading.value = true;
  try {
    result.value = await publicApi.searchBooks({
      category_id: Number(route.query.category_id ?? 0) || undefined,
      page: Number(route.query.page ?? 1),
      page_size: PAGE_SIZE,
      q: searched.value,
    });
  } finally {
    loading.value = false;
  }
}

function search(page = 1) {
  router.replace({
    query: {
      category_id: categoryId.value || undefined,
      page: page > 1 ? page : undefined,
      q: q.value.trim() || undefined,
    },
  });
}

function pickCategory(id: number) {
  categoryId.value = id;
  search();
}

function clearFilters() {
  q.value = '';
  categoryId.value = 0;
  search();
}

watch(() => route.query, load);
onMounted(async () => {
  await load();
  categories.value = await publicApi.categories().catch(() => []);
});
</script>

<template>
  <section class="max-w-3xl">
    <h1 class="font-serif text-4xl leading-tight font-semibold tracking-tight text-balance md:text-5xl">
      Tìm sách trong thư viện
    </h1>
    <p class="mt-3 max-w-xl text-muted-foreground">
      Gõ tên sách, tác giả hoặc mã ISBN. Sách đang hết vẫn đặt giữ được; khi có cuốn trả về, thư viện để riêng cho
      người đặt sớm nhất.
    </p>
    <InputSearch
      v-model:value="q"
      allow-clear
      aria-label="Từ khóa tìm sách"
      class="mt-7"
      enter-button="Tìm sách"
      placeholder="Ví dụ: Lập trình Go, Nguyễn Văn Code, 978…"
      size="large"
      @search="search()"
    />
    <div v-if="categories.length" aria-label="Lọc theo thể loại" class="mt-4 flex flex-wrap gap-y-2" role="group">
      <CheckableTag :checked="categoryId === 0" class="chip" @change="pickCategory(0)">Tất cả thể loại</CheckableTag>
      <CheckableTag
        v-for="c in categories"
        :key="c.id"
        :checked="categoryId === c.id"
        class="chip"
        @change="pickCategory(c.id)"
      >
        {{ c.name }}
      </CheckableTag>
    </div>
  </section>

  <section aria-live="polite" class="mt-12">
    <div v-if="loading && !result" class="grid grid-cols-2 gap-x-5 gap-y-8 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6">
      <div v-for="i in 6" :key="i">
        <SkeletonImage class="!aspect-[2/3] !h-auto !w-full" />
        <Skeleton :paragraph="{ rows: 1 }" active class="mt-3" />
      </div>
    </div>

    <Empty
      v-else-if="result && result.data.length === 0"
      :description="searched ? `Không có sách nào khớp với “${searched}”. Thử từ khóa ngắn hơn hoặc bỏ dấu.` : 'Thể loại này chưa có sách.'"
      class="rounded-lg border border-dashed border-border py-10"
    >
      <Button @click="clearFilters">Xem tất cả sách</Button>
    </Empty>

    <template v-else-if="result">
      <h2 class="mb-5 text-sm text-muted-foreground">
        {{ filtered ? `Tìm thấy ${result.meta.total} đầu sách` : `${result.meta.total} đầu sách trong thư viện` }}
      </h2>
      <ul class="grid grid-cols-2 gap-x-5 gap-y-9 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6">
        <li v-for="b in result.data" :key="b.id">
          <RouterLink :to="{ name: 'BookDetail', params: { id: b.id } }" class="group block rounded-md !text-foreground">
            <BookCover :author="b.authors" :title="b.title" :tone="b.category_id" />
            <div class="mt-3 line-clamp-2 leading-snug font-medium group-hover:underline group-hover:underline-offset-4">
              {{ b.title }}
            </div>
            <div class="mt-0.5 truncate text-sm text-muted-foreground">{{ b.authors || 'Chưa rõ tác giả' }}</div>
            <Tag :color="b.available_copies > 0 ? 'green' : 'default'" :bordered="false" class="mt-2">
              {{ b.available_copies > 0 ? `Còn ${b.available_copies} trên ${b.total_copies} cuốn` : 'Đang hết, đặt giữ được' }}
            </Tag>
          </RouterLink>
        </li>
      </ul>
      <Pagination
        v-if="result.meta.total > PAGE_SIZE"
        :current="result.meta.page"
        :page-size="PAGE_SIZE"
        :show-size-changer="false"
        :total="result.meta.total"
        class="mt-10"
        @change="search"
      />
    </template>
  </section>
</template>

<style scoped>
/* Chip lọc thể loại: CheckableTag bo tròn, cỡ dễ bấm */
.chip {
  padding: 4px 14px;
  font-size: 14px;
  border: 1px solid hsl(var(--border));
  border-radius: 999px;
}

.chip.ant-tag-checkable-checked {
  border-color: hsl(var(--primary));
}
</style>

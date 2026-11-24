<script lang="ts" setup>
import type { BookSummary } from '#/types/models';

import { RouterLink } from 'vue-router';

import { Tag } from 'ant-design-vue';

import BookCover from '#/components/book-cover.vue';

// Một ô sách trên kệ: bìa, tên, tác giả, còn bao nhiêu cuốn. Dùng ở trang chủ và trang tra cứu.
defineProps<{ book: BookSummary }>();
</script>

<template>
  <RouterLink :to="{ name: 'BookDetail', params: { id: book.id } }" class="group block rounded-md !text-foreground">
    <BookCover :author="book.authors" :title="book.title" :tone="book.category_id" />
    <div class="mt-3 line-clamp-2 leading-snug font-medium group-hover:underline group-hover:underline-offset-4">
      {{ book.title }}
    </div>
    <div class="mt-0.5 truncate text-sm text-muted-foreground">{{ book.authors || 'Chưa rõ tác giả' }}</div>
    <Tag :bordered="false" :color="book.available_copies > 0 ? 'green' : 'default'" class="mt-2">
      {{ book.available_copies > 0 ? `Còn ${book.available_copies} trên ${book.total_copies} cuốn` : 'Đang hết, đặt giữ được' }}
    </Tag>
  </RouterLink>
</template>

<script lang="ts" setup>
import BookCover from '#/components/book-cover.vue';

// Một cuốn sách trong thẻ: bìa nhỏ, tên sách, các dòng thông tin; slot `extra` nằm bên phải
defineProps<{ title: string; tone: number }>();
</script>

<template>
  <div class="flex items-start gap-3">
    <BookCover :title="title" :tone="tone" bare class="w-12 shrink-0" />
    <div class="min-w-0 flex-1">
      <div class="text-base leading-snug font-semibold">{{ title }}</div>
      <div class="mt-0.5 text-sm text-muted-foreground"><slot></slot></div>
    </div>
    <slot name="extra"></slot>
  </div>
</template>

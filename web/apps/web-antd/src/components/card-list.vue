<script generic="T extends { id: number }" lang="ts" setup>
import { computed, onMounted, ref, shallowRef } from 'vue';

import { Search } from '@lucide/vue';
import { useDebounceFn } from '@vueuse/core';
import { Input } from 'ant-design-vue';

import Cards from './cards.vue';

// Danh sách dạng thẻ cho màn hình hẹp, thay cho bảng VbenVxeGrid của cùng trang: tìm kiếm và phân
// trang ở server. Bỏ trống `placeholder` thì không có ô tìm; bỏ trống `pageSize` thì không phân trang.
const props = defineProps<{
  empty: string;
  pageSize?: number;
  placeholder?: string;
  query: (params: { page: number; page_size: number; q?: string }) => Promise<{ items: T[]; total: number }>;
  /** Đơn vị đếm, vd. "đầu sách" */
  unit?: string;
}>();

const items = shallowRef<T[]>([]);
const total = ref(0);
const page = ref(1);
const q = ref('');
const loading = ref(true);
let latest = 0;

/** Tải lại trang đang xem (dùng sau khi thêm, sửa, xóa) */
async function reload() {
  latest += 1;
  const mine = latest;
  loading.value = true;
  try {
    const r = await props.query({ page: page.value, page_size: props.pageSize ?? 0, q: q.value.trim() || undefined });
    // Gõ nhanh: chỉ nhận kết quả của lần tìm mới nhất
    if (mine !== latest) return;
    items.value = r.items;
    total.value = r.total;
  } finally {
    if (mine === latest) loading.value = false;
  }
}

function goto(p: number) {
  page.value = p;
  return reload();
}

const search = useDebounceFn(() => goto(1), 300);

const pagination = computed(() => {
  if (!props.pageSize || total.value <= props.pageSize) return false;
  return {
    current: page.value,
    onChange: goto,
    pageSize: props.pageSize,
    showSizeChanger: false,
    size: 'small' as const,
    total: total.value,
  };
});

onMounted(reload);
defineExpose({ reload });
</script>

<template>
  <div>
    <Input
      v-if="placeholder"
      v-model:value="q"
      :aria-label="placeholder"
      :placeholder="placeholder"
      allow-clear
      class="mb-3"
      @change="search"
    >
      <template #prefix><Search class="mr-1 size-5 text-muted-foreground" /></template>
    </Input>
    <p v-if="unit" aria-live="polite" class="mb-3 text-sm text-muted-foreground">{{ total }} {{ unit }}</p>
    <Cards v-slot="{ item }" :empty="empty" :items="items" :loading="loading" :pagination="pagination" row-key="id">
      <slot :item="item"></slot>
    </Cards>
  </div>
</template>

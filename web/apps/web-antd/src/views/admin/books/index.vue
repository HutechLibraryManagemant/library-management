<script lang="ts" setup>
import type { VxeTableGridOptions } from '#/adapter/vxe-table';
import type { BookSummary } from '#/types/models';

import { Page, useVbenModal } from '@vben/common-ui';

import { Plus } from '@lucide/vue';
import { Button, message, Popconfirm } from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import { adminApi } from '#/api';
import BookCover from '#/components/book-cover.vue';

import BookFormModalContent from './book-form-modal.vue';
import CopiesModalContent from './copies-modal.vue';

defineOptions({ name: 'AdminBooks' });

// YC04: đầu sách và các cuốn sách của thư viện
const gridOptions: VxeTableGridOptions<BookSummary> = {
  columns: [
    { align: 'left', field: 'title', minWidth: 280, slots: { default: 'book' }, title: 'Tên sách' },
    { align: 'left', field: 'category_name', minWidth: 140, title: 'Thể loại' },
    { field: 'publish_year', title: 'Năm', width: 90 },
    { field: 'available_copies', slots: { default: 'copies' }, title: 'Sẵn sàng / tổng', width: 140 },
    { align: 'right', fixed: 'right', slots: { default: 'action' }, title: 'Thao tác', width: 210 },
  ],
  emptyText: 'Chưa có đầu sách phù hợp.',
  keepSource: true,
  proxyConfig: {
    ajax: {
      query: async ({ page }, form) => {
        const r = await adminApi.books({ page: page.currentPage, page_size: page.pageSize, q: form.q?.trim() || undefined });
        return { items: r.data, total: r.meta.total };
      },
    },
  },
  // Hàng hai dòng (tên + tác giả) cần cao hơn mặc định
  cellConfig: { height: 56 },
  rowConfig: { keyField: 'id' },
  toolbarConfig: { refresh: true },
};

const [Grid, gridApi] = useVbenVxeGrid<BookSummary>({
  formOptions: {
    schema: [
      {
        component: 'Input',
        componentProps: { allowClear: true, placeholder: 'Tên sách, tác giả, thể loại, ISBN…' },
        fieldName: 'q',
        label: 'Tìm sách',
      },
    ],
    submitButtonOptions: { content: 'Tìm' },
  },
  gridOptions,
});

const [BookFormModal, bookFormApi] = useVbenModal({ connectedComponent: BookFormModalContent });
const [CopiesModal, copiesApi] = useVbenModal({ connectedComponent: CopiesModalContent });

function openForm(id: null | number) {
  bookFormApi.setData({ id }).open();
}

function openCopies(b: BookSummary) {
  copiesApi.setData({ id: b.id, title: b.title }).open();
}

async function remove(b: BookSummary) {
  await adminApi.deleteBook(b.id);
  message.success(`Đã xóa "${b.title}"`);
  await gridApi.query();
}
</script>

<template>
  <Page auto-content-height>
    <Grid
      table-title="Đầu sách"
      table-title-help="Đầu sách và các cuốn sách của thư viện (QĐ2: chỉ nhận sách xuất bản trong số năm quy định)."
    >
      <template #toolbar-tools>
        <Button type="primary" @click="openForm(null)">
          <template #icon><Plus class="mr-1 inline size-4" /></template>
          Thêm đầu sách
        </Button>
      </template>

      <template #book="{ row }">
        <div class="flex items-center gap-3">
          <BookCover :title="row.title" :tone="row.category_id" bare class="w-6 shrink-0" />
          <div class="min-w-0">
            <div class="truncate font-medium">{{ row.title }}</div>
            <div class="truncate text-xs text-muted-foreground">
              {{ row.authors || 'Chưa rõ tác giả' }}<template v-if="row.isbn">, ISBN {{ row.isbn }}</template>
            </div>
          </div>
        </div>
      </template>

      <template #copies="{ row }">
        <span class="tabular-nums">{{ row.available_copies }} / {{ row.total_copies }}</span>
      </template>

      <template #action="{ row }">
        <Button size="small" type="link" @click="openCopies(row)">Cuốn sách</Button>
        <Button size="small" type="link" @click="openForm(row.id)">Sửa</Button>
        <Popconfirm
          :description="`Xóa “${row.title}”. Chỉ xóa được đầu sách chưa nhập cuốn nào.`"
          :ok-button-props="{ danger: true }"
          ok-text="Xóa"
          title="Xóa đầu sách?"
          @confirm="remove(row)"
        >
          <Button danger size="small" type="link">Xóa</Button>
        </Popconfirm>
      </template>
    </Grid>

    <BookFormModal @saved="gridApi.query()" />
    <CopiesModal @changed="gridApi.query()" />
  </Page>
</template>

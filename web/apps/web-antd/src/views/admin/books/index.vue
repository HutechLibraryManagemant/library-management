<script lang="ts" setup>
import type { VxeTableGridOptions } from '#/adapter/vxe-table';
import type { BookSummary } from '#/types/models';

import { ref } from 'vue';

import { confirm, Page, useVbenModal } from '@vben/common-ui';

import { Ellipsis, Plus } from '@lucide/vue';
import { Button, Dropdown, Menu, MenuItem, message, Popconfirm, Tag } from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import { adminApi } from '#/api';
import BookCover from '#/components/book-cover.vue';
import BookLine from '#/components/book-line.vue';
import CardList from '#/components/card-list.vue';
import TopAction from '#/components/top-action.vue';
import { useCompact } from '#/composables/use-compact';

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

// Màn hình hẹp: mỗi đầu sách một thẻ
const compact = useCompact();
const list = ref<{ reload: () => Promise<void> }>();

async function queryCards(params: { page: number; page_size: number; q?: string }) {
  const r = await adminApi.books(params);
  return { items: r.data, total: r.meta.total };
}

async function refresh() {
  await (compact.value ? list.value?.reload() : gridApi.query());
}

async function confirmRemove(b: BookSummary) {
  try {
    await confirm(`Xóa “${b.title}”. Chỉ xóa được đầu sách chưa nhập cuốn nào.`, 'Xóa đầu sách?', { confirmText: 'Xóa' });
  } catch {
    return; // bấm Hủy
  }
  await remove(b);
}

async function remove(b: BookSummary) {
  await adminApi.deleteBook(b.id);
  message.success(`Đã xóa "${b.title}"`);
  await refresh();
}
</script>

<template>
  <Page :auto-content-height="!compact">
    <template v-if="compact">
      <TopAction>
        <Button type="primary" @click="openForm(null)">
          <template #icon><Plus class="mr-1 inline size-4" /></template>
          Thêm
        </Button>
      </TopAction>
      <CardList
        ref="list"
        :page-size="20"
        :query="queryCards"
        empty="Chưa có đầu sách phù hợp."
        placeholder="Tên sách, tác giả, thể loại, ISBN"
        unit="đầu sách"
      >
        <template #default="{ item }">
          <BookLine :title="item.title" :tone="item.category_id">
            <div>{{ item.authors || 'Chưa rõ tác giả' }}</div>
            <div>{{ item.category_name }}, {{ item.publish_year }}</div>
          </BookLine>
          <div class="mt-3 flex items-center gap-2 border-t border-border pt-3">
            <Tag :color="item.available_copies > 0 ? 'success' : 'warning'" class="!mr-auto">
              {{ item.available_copies > 0 ? 'Sẵn sàng' : 'Đang hết,' }} {{ item.available_copies }} / {{ item.total_copies }}
            </Tag>
            <Button @click="openCopies(item)">Cuốn sách</Button>
            <Dropdown :trigger="['click']" placement="bottomRight">
              <Button :aria-label="`Việc khác với ${item.title}`">
                <template #icon><Ellipsis class="inline size-5" /></template>
              </Button>
              <template #overlay>
                <Menu>
                  <MenuItem key="edit" class="!min-w-36 !py-2.5" @click="openForm(item.id)">Sửa</MenuItem>
                  <MenuItem key="remove" class="!py-2.5" danger @click="confirmRemove(item)">Xóa</MenuItem>
                </Menu>
              </template>
            </Dropdown>
          </div>
        </template>
      </CardList>
    </template>

    <Grid
      v-else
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

    <BookFormModal @saved="refresh" />
    <CopiesModal @changed="refresh" />
  </Page>
</template>

<script lang="ts" setup>
import type { VxeTableGridOptions } from '#/adapter/vxe-table';
import type { ReservationRow, ReservationStatus } from '#/types/models';

import { ref } from 'vue';

import { Page } from '@vben/common-ui';

import { Empty, Segmented, Tag } from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import { adminApi } from '#/api';
import BookLine from '#/components/book-line.vue';
import CardList from '#/components/card-list.vue';
import { useCompact } from '#/composables/use-compact';
import { formatDate, formatDateTime, reservationStatus } from '#/utils/format';

defineOptions({ name: 'AdminReservations' });

// YC14: thủ thư theo dõi lượt đặt giữ; cuốn "Sách đã về" cần để riêng cho người đặt.
const filterOrder: ReservationStatus[] = ['waiting', 'ready', 'fulfilled', 'expired', 'cancelled'];
// Trạng thái rỗng = mặc định của API: lượt đang mở (chờ và đã về)
const statusOptions = [
  { label: 'Đang mở (chờ và đã về)', value: '' },
  ...filterOrder.map((s) => ({ label: reservationStatus[s].label, value: s })),
];

const gridOptions: VxeTableGridOptions<ReservationRow> = {
  columns: [
    { align: 'left', field: 'title', minWidth: 220, slots: { default: 'book' }, title: 'Sách' },
    { align: 'left', field: 'reader_name', minWidth: 200, slots: { default: 'reader' }, title: 'Độc giả' },
    {
      field: 'created_at',
      formatter: ({ cellValue }) => formatDateTime(cellValue),
      title: 'Ngày đặt',
      width: 150,
    },
    { field: 'status', slots: { default: 'status' }, title: 'Trạng thái', width: 130 },
    { align: 'left', field: 'position', minWidth: 280, slots: { default: 'note' }, title: 'Ghi chú' },
  ],
  // API trả cả danh sách, không phân trang
  pagerConfig: { enabled: false },
  proxyConfig: {
    ajax: {
      query: async (_params, form) => {
        const rows = await adminApi.reservations(form.status ?? '');
        return { items: rows, total: rows.length };
      },
    },
  },
  // Hàng hai dòng (tên + số thẻ) cần cao hơn mặc định
  cellConfig: { height: 56 },
  rowConfig: { keyField: 'id' },
  toolbarConfig: { refresh: true },
};

const [Grid] = useVbenVxeGrid<ReservationRow>({
  formOptions: {
    schema: [
      {
        component: 'Select',
        componentProps: { options: statusOptions },
        defaultValue: '',
        fieldName: 'status',
        label: 'Trạng thái',
      },
    ],
    showDefaultActions: false,
    submitOnChange: true,
  },
  gridOptions,
});

// Màn hình hẹp: hai mục, mỗi lượt đặt một thẻ
const compact = useCompact();
const tab = ref<'done' | 'open'>('open');
const tabs = [
  { label: 'Đang mở', value: 'open' },
  { label: 'Đã xong', value: 'done' },
];

async function queryCards() {
  // API lọc theo một trạng thái mỗi lần gọi
  const status: string[] = tab.value === 'open' ? [''] : ['fulfilled', 'expired', 'cancelled'];
  const lists = await Promise.all(status.map((s) => adminApi.reservations(s)));
  const rows = lists.flat();
  if (tab.value === 'done') rows.sort((a, b) => b.created_at.localeCompare(a.created_at));
  return { items: rows, total: rows.length };
}
</script>

<template>
  <Page v-if="compact">
    <Segmented v-model:value="tab" :options="tabs" block class="mb-3" />
    <CardList :key="tab" v-slot="{ item }" :query="queryCards" empty="Không có lượt đặt giữ nào." unit="lượt đặt">
      <BookLine :title="item.title" :tone="item.category_id">
        <div><span class="text-foreground">{{ item.reader_name }}</span> {{ item.card_no }}</div>
        <div>Đặt ngày {{ formatDate(item.created_at) }}</div>
        <Tag :color="reservationStatus[item.status].color" class="!mt-1.5">
          {{ reservationStatus[item.status].label }}<template v-if="item.status === 'waiting'">, thứ {{ item.position }}</template>
        </Tag>
        <div v-if="item.status === 'ready'" class="mt-1 text-foreground">
          Để riêng cuốn <span class="font-mono">{{ item.barcode }}</span> đến hết {{ formatDate(item.expires_at) }}
        </div>
      </BookLine>
    </CardList>
  </Page>

  <Page v-else auto-content-height>
    <Grid
      table-title="Đặt giữ sách"
      table-title-help="Sách trả về được tự động giữ cho người chờ lâu nhất trong số ngày quy định."
    >
      <template #book="{ row }">
        <span class="font-medium">{{ row.title }}</span>
      </template>

      <template #reader="{ row }">
        <div>{{ row.reader_name }}</div>
        <div class="text-xs text-muted-foreground">{{ row.card_no }}</div>
      </template>

      <template #status="{ row }">
        <Tag :color="reservationStatus[row.status as ReservationStatus].color">
          {{ reservationStatus[row.status as ReservationStatus].label }}
        </Tag>
      </template>

      <template #note="{ row }">
        <template v-if="row.status === 'waiting'">Thứ tự chờ: {{ row.position }}</template>
        <template v-else-if="row.status === 'ready'">
          Để riêng cuốn <span class="font-mono text-xs">{{ row.barcode }}</span> đến hết
          {{ formatDate(row.expires_at) }}
        </template>
      </template>

      <template #empty>
        <Empty :image="Empty.PRESENTED_IMAGE_SIMPLE" description="Không có lượt đặt giữ nào." />
      </template>
    </Grid>
  </Page>
</template>

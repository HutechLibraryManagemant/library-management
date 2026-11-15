<script lang="ts" setup>
import type { VxeTableGridOptions } from '#/adapter/vxe-table';
import type { ReaderRow } from '#/types/models';

import { useRouter } from 'vue-router';

import { Page } from '@vben/common-ui';

import { Plus } from '@lucide/vue';
import { Button, message, Popconfirm, Tag } from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import { adminApi } from '#/api';
import { useAuthStore } from '#/store';
import { formatDate, formatMoney, todayISO } from '#/utils/format';

defineOptions({ name: 'AdminReaders' });

// YC03/YC04: tra cứu độc giả, gia hạn và khóa/mở thẻ
const router = useRouter();
const authStore = useAuthStore();
const today = todayISO();

const gridOptions: VxeTableGridOptions<ReaderRow> = {
  columns: [
    { align: 'left', field: 'full_name', minWidth: 220, slots: { default: 'reader' }, title: 'Độc giả' },
    { field: 'card_no', title: 'Số thẻ', width: 110 },
    { field: 'card_expires_at', slots: { default: 'card' }, title: 'Hạn thẻ', width: 190 },
    { field: 'active_loans', slots: { default: 'loans' }, title: 'Đang mượn', width: 150 },
    {
      align: 'right',
      field: 'debt',
      formatter: ({ cellValue }) => (cellValue ? formatMoney(cellValue) : '—'),
      title: 'Nợ phạt',
      width: 120,
    },
    { align: 'right', fixed: 'right', slots: { default: 'action' }, title: 'Thao tác', width: 190 },
  ],
  keepSource: true,
  proxyConfig: {
    ajax: {
      query: async ({ page }, form) => {
        const r = await adminApi.readers({ page: page.currentPage, page_size: page.pageSize, q: form.q?.trim() || undefined });
        return { items: r.data, total: r.meta.total };
      },
    },
  },
  // Hàng hai dòng (tên + email) cần cao hơn mặc định
  cellConfig: { height: 56 },
  rowConfig: { keyField: 'id' },
  toolbarConfig: { refresh: true },
};

const [Grid, gridApi] = useVbenVxeGrid<ReaderRow>({
  formOptions: {
    schema: [
      {
        component: 'Input',
        componentProps: { allowClear: true, placeholder: 'Tên, email, số điện thoại, số thẻ…' },
        fieldName: 'q',
        label: 'Tìm độc giả',
      },
    ],
    submitButtonOptions: { content: 'Tìm' },
  },
  gridOptions,
});

function cardState(r: ReaderRow): { color: string; label: string } {
  if (r.card_status === 'locked') return { color: 'error', label: 'Đang khóa' };
  if (r.card_expires_at && r.card_expires_at < today) return { color: 'warning', label: 'Hết hạn' };
  return { color: 'success', label: 'Còn hạn' };
}

async function renew(r: ReaderRow) {
  const row = await adminApi.renewCard(r.id);
  message.success(`Đã gia hạn thẻ ${row.card_no} đến ${formatDate(row.card_expires_at)}`);
  await gridApi.reload();
}

async function toggleLock(r: ReaderRow) {
  if (!r.card_id) return;
  const row = await adminApi.setCardStatus(r.card_id, r.card_status === 'locked' ? 'active' : 'locked');
  message.success(row.card_status === 'locked' ? `Đã khóa thẻ ${row.card_no}` : `Đã mở thẻ ${row.card_no}`);
  await gridApi.reload();
}
</script>

<template>
  <Page auto-content-height>
    <Grid table-title="Độc giả" table-title-help="Tra cứu độc giả, gia hạn và khóa/mở thẻ">
      <template #toolbar-tools>
        <Button v-if="authStore.can('reader:create')" type="primary" @click="router.push({ name: 'AdminCreateCard' })">
          <template #icon><Plus class="mr-1 inline size-4" /></template>
          Lập thẻ
        </Button>
      </template>

      <template #reader="{ row }">
        <div class="font-medium">{{ row.full_name }}</div>
        <div class="text-xs text-muted-foreground">
          {{ row.email }}<template v-if="row.phone">, {{ row.phone }}</template>
        </div>
      </template>

      <template #card="{ row }">
        {{ formatDate(row.card_expires_at) }}
        <Tag :color="cardState(row).color" class="ml-1">{{ cardState(row).label }}</Tag>
      </template>

      <template #loans="{ row }">
        {{ row.active_loans }}
        <Tag v-if="row.overdue_loans" class="ml-1" color="error">{{ row.overdue_loans }} quá hạn</Tag>
      </template>

      <template #action="{ row }">
        <template v-if="authStore.can('card:manage') && row.card_id">
          <Popconfirm
            :description="`Gia hạn thẻ ${row.card_no} của ${row.full_name} thêm thời hạn theo QĐ1, tính từ hôm nay.`"
            ok-text="Gia hạn"
            title="Gia hạn thẻ?"
            @confirm="renew(row)"
          >
            <Button :disabled="row.card_status === 'locked'" size="small" type="link">Gia hạn</Button>
          </Popconfirm>
          <Popconfirm
            :description="
              row.card_status === 'locked'
                ? `Thẻ ${row.card_no} sẽ mượn được sách trở lại.`
                : `Thẻ ${row.card_no} sẽ không mượn được sách cho tới khi mở khóa.`
            "
            :ok-text="row.card_status === 'locked' ? 'Mở khóa' : 'Khóa thẻ'"
            :title="row.card_status === 'locked' ? 'Mở khóa thẻ?' : 'Khóa thẻ?'"
            @confirm="toggleLock(row)"
          >
            <Button :danger="row.card_status !== 'locked'" size="small" type="link">
              {{ row.card_status === 'locked' ? 'Mở khóa' : 'Khóa' }}
            </Button>
          </Popconfirm>
        </template>
      </template>
    </Grid>
  </Page>
</template>

<script lang="ts" setup>
import type { TableColumnsType } from 'ant-design-vue';

import type { VxeTableGridOptions } from '#/adapter/vxe-table';
import type { DebtInfo, FineRow, PaymentRow } from '#/types/models';

import { computed, onMounted, ref } from 'vue';
import { useRoute } from 'vue-router';

import { Page } from '@vben/common-ui';

import {
  Button,
  Card,
  Col,
  Descriptions,
  DescriptionsItem,
  Empty,
  Form,
  FormItem,
  InputNumber,
  InputSearch,
  message,
  Row,
  Table,
} from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import { adminApi, errorMessage } from '#/api';
import { fineReason, formatDate, formatDateTime, formatMoney, formatThousands, parseThousands } from '#/utils/format';

defineOptions({ name: 'AdminPayments' });

// YC08: thu tiền phạt, số tiền thu không vượt quá số nợ (QĐ5).
const route = useRoute();
const cardNo = ref(String(route.query.card_no ?? ''));
const info = ref<DebtInfo | null>(null);
const amount = ref<number>();
const cardError = ref('');
const checking = ref(false);
const saving = ref(false);

const canCollect = computed(
  () => info.value !== null && !!amount.value && amount.value >= 1 && amount.value <= info.value.debt,
);

/** Ô nhập tiền hiện kiểu Việt Nam (15.000) */
const fineColumns: TableColumnsType<FineRow> = [
  { customRender: ({ text }) => formatDate(text), dataIndex: 'created_at', key: 'date', title: 'Ngày', width: 110 },
  { customRender: ({ record }) => fineReason[record.reason], key: 'reason', title: 'Lý do', width: 130 },
  { dataIndex: 'title', key: 'book', title: 'Sách' },
  { align: 'right', customRender: ({ text }) => formatMoney(text), dataIndex: 'amount', key: 'amount', title: 'Số tiền', width: 120 },
];

const gridOptions: VxeTableGridOptions<PaymentRow> = {
  columns: [
    {
      field: 'created_at',
      formatter: ({ cellValue }) => formatDateTime(cellValue),
      title: 'Thời gian',
      width: 150,
    },
    { align: 'left', field: 'reader_name', minWidth: 200, slots: { default: 'reader' }, title: 'Độc giả' },
    { align: 'left', field: 'collected_by', minWidth: 150, title: 'Người thu' },
    {
      align: 'right',
      field: 'amount',
      formatter: ({ cellValue }) => formatMoney(cellValue),
      title: 'Số tiền',
      width: 130,
    },
  ],
  pagerConfig: { pageSize: 10 },
  proxyConfig: {
    ajax: {
      query: async ({ page }) => {
        const r = await adminApi.payments(page.currentPage, page.pageSize);
        return { items: r.data, total: r.meta.total };
      },
    },
  },
  rowConfig: { keyField: 'id' },
  toolbarConfig: { refresh: true },
};

const [Grid, gridApi] = useVbenVxeGrid<PaymentRow>({ gridOptions });

async function lookup() {
  cardError.value = '';
  info.value = null;
  if (!cardNo.value.trim()) return;
  checking.value = true;
  try {
    info.value = await adminApi.debtByCard(cardNo.value.trim());
    amount.value = info.value.debt;
  } catch (error) {
    cardError.value = errorMessage(error);
  } finally {
    checking.value = false;
  }
}

async function collect() {
  if (!info.value || !amount.value || !canCollect.value) return;
  const paid = amount.value;
  saving.value = true;
  try {
    info.value = await adminApi.collect(info.value.reader.id, paid);
    message.success(`Đã thu ${formatMoney(paid)}, còn nợ ${formatMoney(info.value.debt)}`);
    amount.value = info.value.debt;
    await gridApi.reload();
  } finally {
    saving.value = false;
  }
}

// Mở từ trang khác kèm ?card_no=… thì tra nợ ngay
onMounted(async () => {
  if (cardNo.value) await lookup();
});
</script>

<template>
  <Page description="Tra số nợ theo số thẻ rồi lập phiếu thu." title="Thu tiền phạt">
    <Row :gutter="[16, 16]">
      <Col :lg="10" :xl="8" :xs="24">
        <Card title="Lập phiếu thu">
          <Form layout="vertical" @submit.prevent>
            <FormItem
              :help="cardError || undefined"
              :validate-status="cardError ? 'error' : undefined"
              class="mb-4"
              label="Số thẻ"
            >
              <InputSearch
                v-model:value="cardNo"
                :loading="checking"
                autocomplete="off"
                enter-button="Tra nợ"
                placeholder="VD: TV000001"
                @search="lookup"
              />
            </FormItem>
          </Form>

          <template v-if="info">
            <Descriptions :column="1" bordered size="small">
              <DescriptionsItem label="Độc giả">
                <span class="font-medium">{{ info.reader.full_name }}</span>
              </DescriptionsItem>
              <DescriptionsItem label="Tổng phạt">{{ formatMoney(info.total_fines) }}</DescriptionsItem>
              <DescriptionsItem label="Đã nộp">{{ formatMoney(info.total_paid) }}</DescriptionsItem>
              <DescriptionsItem label="Còn nợ">
                <span class="font-semibold">{{ formatMoney(info.debt) }}</span>
              </DescriptionsItem>
            </Descriptions>

            <Form v-if="info.debt > 0" class="mt-4" layout="vertical" @submit.prevent="collect">
              <FormItem extra="Thu một phần hoặc toàn bộ, tối đa bằng số nợ." label="Số tiền thu (đồng)">
                <InputNumber
                  v-model:value="amount"
                  :formatter="formatThousands"
                  :max="info.debt"
                  :min="1"
                  :parser="parseThousands"
                  :precision="0"
                  :step="1000"
                  class="w-full"
                />
              </FormItem>
              <Button :disabled="!canCollect" :loading="saving" html-type="submit" type="primary">Lập phiếu thu</Button>
            </Form>
            <p v-else class="mt-4 text-muted-foreground">Độc giả không còn nợ.</p>
          </template>
        </Card>
      </Col>

      <Col :lg="14" :xl="16" :xs="24">
        <div class="grid gap-4">
          <Card v-if="info" :title="`Phiếu phạt của ${info.reader.full_name}`">
            <template #extra>
              <span class="text-muted-foreground">
                {{ info.fines.length }} phiếu phạt, {{ info.payments.length }} phiếu thu
              </span>
            </template>
            <Table
              :columns="fineColumns"
              :data-source="info.fines"
              :locale="{ emptyText: 'Chưa có phiếu phạt.' }"
              :pagination="false"
              row-key="id"
              size="small"
            >
              <template #bodyCell="{ column, record }">
                <template v-if="column.key === 'book'">
                  {{ record.title }}
                  <span class="font-mono text-xs text-muted-foreground">{{ record.barcode }}</span>
                </template>
              </template>
            </Table>
          </Card>

          <Grid table-title="Phiếu thu gần đây">
            <template #reader="{ row }">
              {{ row.reader_name }}
              <span class="text-xs text-muted-foreground">{{ row.card_no }}</span>
            </template>
            <template #empty>
              <Empty :image="Empty.PRESENTED_IMAGE_SIMPLE" description="Chưa có phiếu thu." />
            </template>
          </Grid>
        </div>
      </Col>
    </Row>
  </Page>
</template>

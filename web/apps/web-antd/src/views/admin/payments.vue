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
import ActionBar from '#/components/action-bar.vue';
import CardList from '#/components/card-list.vue';
import Cards from '#/components/cards.vue';
import { useCompact } from '#/composables/use-compact';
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
const compact = useCompact();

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

/** Phiếu thu gần đây trên màn hình hẹp, chỉ hiện khi chưa tra nợ ai */
async function queryRecent(p: { page: number; page_size: number }) {
  const r = await adminApi.payments(p.page, p.page_size);
  return { items: r.data, total: r.meta.total };
}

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
    if (!compact.value) await gridApi.reload();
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
        <Card :title="compact ? undefined : 'Lập phiếu thu'">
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
            <div v-if="compact">
              <div class="text-muted-foreground">{{ info.reader.full_name }} còn nợ</div>
              <div :class="{ 'text-destructive': info.debt > 0 }" class="text-3xl font-semibold tabular-nums">
                {{ formatMoney(info.debt) }}
              </div>
              <div class="text-sm text-muted-foreground">
                Tổng phạt {{ formatMoney(info.total_fines) }}, đã nộp {{ formatMoney(info.total_paid) }}
              </div>
            </div>
            <Descriptions v-else :column="1" bordered size="small">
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
              <FormItem :class="{ '!mb-0': compact }" extra="Thu một phần hoặc toàn bộ, tối đa bằng số nợ." label="Số tiền thu (đồng)">
                <InputNumber
                  v-model:value="amount"
                  :formatter="formatThousands"
                  :max="info.debt"
                  :min="1"
                  :parser="parseThousands"
                  :precision="0"
                  :step="1000"
                  class="w-full"
                  inputmode="numeric"
                />
              </FormItem>
              <!-- Thanh nút của màn hình hẹp nằm ngoài form nên gọi collect trực tiếp -->
              <ActionBar>
                <Button
                  :disabled="!canCollect"
                  :html-type="compact ? 'button' : 'submit'"
                  :loading="saving"
                  type="primary"
                  @click="compact && collect()"
                >
                  {{ compact && amount ? `Lập phiếu thu ${formatMoney(amount)}` : 'Lập phiếu thu' }}
                </Button>
              </ActionBar>
            </Form>
            <p v-else class="mt-4 text-muted-foreground">Độc giả không còn nợ.</p>
          </template>
        </Card>
      </Col>

      <Col :lg="14" :xl="16" :xs="24">
        <template v-if="compact">
          <template v-if="info">
            <h2 class="mb-2 text-base font-semibold">Phiếu phạt</h2>
            <Cards v-slot="{ item }" :items="info.fines" empty="Chưa có phiếu phạt." row-key="id">
              <div class="flex items-center gap-3">
                <div class="min-w-0 flex-1">
                  <div class="text-base font-semibold">{{ fineReason[item.reason] }}</div>
                  <div class="text-sm text-muted-foreground">{{ item.title }}, {{ formatDate(item.created_at) }}</div>
                </div>
                <div class="text-base font-semibold tabular-nums">{{ formatMoney(item.amount) }}</div>
              </div>
            </Cards>
            <h2 class="mt-2 mb-2 text-base font-semibold">Phiếu thu</h2>
            <Cards v-slot="{ item }" :items="info.payments" empty="Chưa có phiếu thu." row-key="id">
              <div class="flex items-center gap-3">
                <div class="min-w-0 flex-1">
                  <div class="text-base font-semibold">Đã thu</div>
                  <div class="text-sm text-muted-foreground">{{ item.collected_by }}, {{ formatDate(item.created_at) }}</div>
                </div>
                <div class="text-base font-semibold tabular-nums">{{ formatMoney(item.amount) }}</div>
              </div>
            </Cards>
          </template>
          <template v-else>
            <h2 class="mb-2 text-base font-semibold">Phiếu thu gần đây</h2>
            <CardList v-slot="{ item }" :page-size="10" :query="queryRecent" empty="Chưa có phiếu thu.">
              <div class="flex items-center gap-3">
                <div class="min-w-0 flex-1">
                  <div class="text-base font-semibold">{{ item.reader_name }}</div>
                  <div class="text-sm text-muted-foreground">
                    {{ item.card_no }}, {{ formatDateTime(item.created_at) }}
                  </div>
                  <div class="text-sm text-muted-foreground">{{ item.collected_by }} thu</div>
                </div>
                <div class="text-base font-semibold tabular-nums">{{ formatMoney(item.amount) }}</div>
              </div>
            </CardList>
          </template>
        </template>
        <div v-else class="grid gap-4">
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

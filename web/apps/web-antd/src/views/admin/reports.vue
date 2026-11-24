<script lang="ts" setup>
import type { TableColumnsType } from 'ant-design-vue';

import type { CategoryLoanRow, OverdueRow, ReaderRow } from '#/types/models';

import { computed, onMounted, ref } from 'vue';

import { Page } from '@vben/common-ui';

import {
  Button,
  Card,
  Form,
  FormItem,
  RangePicker,
  Table,
  TableSummaryCell,
  TableSummaryRow,
  TabPane,
  Tabs,
} from 'ant-design-vue';

import { adminApi } from '#/api';
import { formatDate, formatMoney, todayISO } from '#/utils/format';

defineOptions({ name: 'AdminReports' });

// YC13: lượt mượn theo thể loại, sách trả trễ, độc giả còn nợ.
const today = todayISO();
// Mặc định: từ đầu tháng đến hôm nay
const range = ref<[string, string]>([`${today.slice(0, 8)}01`, today]);
const byCategory = ref<CategoryLoanRow[]>([]);
const overdue = ref<OverdueRow[]>([]);
const debtors = ref<ReaderRow[]>([]);
const loadingCategory = ref(false);
const loadingLists = ref(false);

const totalLoans = computed(() => byCategory.value.reduce((s, r) => s + r.loans, 0));
const totalDebt = computed(() => debtors.value.reduce((s, r) => s + r.debt, 0));

const categoryColumns: TableColumnsType<CategoryLoanRow> = [
  { dataIndex: 'category', key: 'category', title: 'Thể loại' },
  { align: 'right', dataIndex: 'loans', key: 'loans', title: 'Lượt mượn', width: 140 },
  { align: 'right', dataIndex: 'readers', key: 'readers', title: 'Số độc giả', width: 140 },
  {
    align: 'right',
    customRender: ({ record }) =>
      `${totalLoans.value ? Math.round((record.loans / totalLoans.value) * 100) : 0}%`,
    key: 'ratio',
    title: 'Tỷ lệ',
    width: 120,
  },
];

const overdueColumns: TableColumnsType<OverdueRow> = [
  { key: 'reader', title: 'Độc giả' },
  { key: 'book', title: 'Sách' },
  { customRender: ({ text }) => formatDate(text), dataIndex: 'due_date', key: 'due', title: 'Hạn trả', width: 120 },
  { align: 'right', customRender: ({ text }) => `${text} ngày`, dataIndex: 'days_late', key: 'late', title: 'Trễ', width: 100 },
  {
    align: 'right',
    customRender: ({ text }) => formatMoney(text),
    dataIndex: 'late_fine',
    key: 'fine',
    title: 'Phạt dự tính',
    width: 140,
  },
];

const debtorColumns: TableColumnsType<ReaderRow> = [
  { dataIndex: 'full_name', key: 'name', title: 'Độc giả' },
  { dataIndex: 'card_no', key: 'card', title: 'Số thẻ', width: 140 },
  { customRender: ({ text }) => text ?? '—', dataIndex: 'phone', key: 'phone', title: 'Điện thoại', width: 160 },
  { align: 'right', customRender: ({ text }) => formatMoney(text), dataIndex: 'debt', key: 'debt', title: 'Còn nợ', width: 140 },
];

async function loadByCategory() {
  loadingCategory.value = true;
  try {
    const report = await adminApi.loansByCategory(range.value[0], range.value[1]);
    byCategory.value = report.rows;
  } finally {
    loadingCategory.value = false;
  }
}

async function loadLists() {
  loadingLists.value = true;
  try {
    const [o, d] = await Promise.all([adminApi.overdue(), adminApi.debtors()]);
    overdue.value = o.rows;
    debtors.value = d.rows;
  } finally {
    loadingLists.value = false;
  }
}

onMounted(() => Promise.all([loadByCategory(), loadLists()]));
</script>

<template>
  <Page title="Báo cáo">
    <Card>
      <Tabs default-active-key="category">
        <TabPane key="category" tab="Lượt mượn theo thể loại">
          <Form class="mb-4" layout="inline" @submit.prevent="loadByCategory">
            <FormItem label="Khoảng ngày">
              <RangePicker
                v-model:value="range"
                :allow-clear="false"
                :placeholder="['Từ ngày', 'Đến ngày']"
                format="DD/MM/YYYY"
                value-format="YYYY-MM-DD"
              />
            </FormItem>
            <FormItem>
              <Button :loading="loadingCategory" html-type="submit">Xem</Button>
            </FormItem>
          </Form>
          <Table
            :columns="categoryColumns"
            :data-source="byCategory"
            :loading="loadingCategory"
            :locale="{ emptyText: 'Không có lượt mượn trong khoảng này.' }"
            :pagination="false"
            row-key="category"
            size="small"
          >
            <template v-if="byCategory.length" #summary>
              <TableSummaryRow>
                <TableSummaryCell :index="0" class="font-medium">Tổng</TableSummaryCell>
                <TableSummaryCell :index="1" align="right" class="font-medium tabular-nums">
                  {{ totalLoans }}
                </TableSummaryCell>
                <TableSummaryCell :col-span="2" :index="2" />
              </TableSummaryRow>
            </template>
          </Table>
        </TabPane>

        <TabPane key="overdue" :tab="`Sách trả trễ (${overdue.length})`">
          <Table
            :columns="overdueColumns"
            :data-source="overdue"
            :loading="loadingLists"
            :locale="{ emptyText: 'Không có sách quá hạn.' }"
            :pagination="false"
            row-key="barcode"
            size="small"
          >
            <template #bodyCell="{ column, record }">
              <template v-if="column.key === 'reader'">
                {{ record.reader_name }}
                <div class="text-xs text-muted-foreground">
                  {{ record.card_no }}<template v-if="record.phone"> · {{ record.phone }}</template>
                </div>
              </template>
              <template v-else-if="column.key === 'book'">
                {{ record.title }}
                <span class="font-mono text-xs text-muted-foreground">{{ record.barcode }}</span>
              </template>
            </template>
          </Table>
        </TabPane>

        <TabPane key="debtors" :tab="`Độc giả còn nợ (${debtors.length})`">
          <Table
            :columns="debtorColumns"
            :data-source="debtors"
            :loading="loadingLists"
            :locale="{ emptyText: 'Không độc giả nào còn nợ.' }"
            :pagination="false"
            row-key="id"
            size="small"
          >
            <template #bodyCell="{ column, record }">
              <template v-if="column.key === 'card'">
                <span class="font-mono text-xs">{{ record.card_no }}</span>
              </template>
            </template>
            <template v-if="debtors.length" #summary>
              <TableSummaryRow>
                <TableSummaryCell :col-span="3" :index="0" class="font-medium">Tổng</TableSummaryCell>
                <TableSummaryCell :index="3" align="right" class="font-medium tabular-nums">
                  {{ formatMoney(totalDebt) }}
                </TableSummaryCell>
              </TableSummaryRow>
            </template>
          </Table>
        </TabPane>
      </Tabs>
    </Card>
  </Page>
</template>

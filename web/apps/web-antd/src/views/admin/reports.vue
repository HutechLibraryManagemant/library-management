<script lang="ts" setup>
import type { TableColumnsType } from 'ant-design-vue';

import type { CategoryLoanRow, OverdueRow, ReaderRow } from '#/types/models';

import { computed, onMounted, ref } from 'vue';
import { useRoute } from 'vue-router';

import { Page } from '@vben/common-ui';

import {
  Button,
  Card,
  Form,
  FormItem,
  Progress,
  RangePicker,
  Segmented,
  Table,
  TableSummaryCell,
  TableSummaryRow,
  TabPane,
  Tabs,
  Tag,
} from 'ant-design-vue';

import { adminApi } from '#/api';
import Cards from '#/components/cards.vue';
import { useCompact } from '#/composables/use-compact';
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

// Màn hình hẹp: thanh chọn báo cáo, thanh ngang theo thể loại và danh sách dạng thẻ.
// Trang Tổng quan mở thẳng mục trả trễ bằng ?tab=overdue
const compact = useCompact();
const tab = ref(String(useRoute().query.tab ?? 'category'));
const tabOptions = computed(() => [
  { label: 'Thể loại', value: 'category' },
  { label: `Trả trễ (${overdue.value.length})`, value: 'overdue' },
  { label: `Còn nợ (${debtors.value.length})`, value: 'debtors' },
]);

const totalLoans = computed(() => byCategory.value.reduce((s, r) => s + r.loans, 0));
const percent = (loans: number) => (totalLoans.value ? Math.round((loans / totalLoans.value) * 100) : 0);
const totalDebt = computed(() => debtors.value.reduce((s, r) => s + r.debt, 0));

const categoryColumns: TableColumnsType<CategoryLoanRow> = [
  { dataIndex: 'category', key: 'category', title: 'Thể loại' },
  { align: 'right', dataIndex: 'loans', key: 'loans', title: 'Lượt mượn', width: 140 },
  { align: 'right', dataIndex: 'readers', key: 'readers', title: 'Số độc giả', width: 140 },
  {
    align: 'right',
    customRender: ({ record }) => `${percent(record.loans)}%`,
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
    <Segmented v-if="compact" v-model:value="tab" :options="tabOptions" block class="mb-3" />
    <Card
      :body-style="compact ? { padding: 0 } : undefined"
      :bordered="!compact"
      :class="{ '!bg-transparent !shadow-none': compact }"
    >
      <Tabs v-model:active-key="tab" :tab-bar-style="compact ? { display: 'none' } : undefined">
        <TabPane key="category" tab="Lượt mượn theo thể loại">
          <RangePicker
            v-if="compact"
            v-model:value="range"
            :allow-clear="false"
            :placeholder="['Từ ngày', 'Đến ngày']"
            class="mb-3 w-full"
            format="DD/MM/YYYY"
            input-read-only
            value-format="YYYY-MM-DD"
            @change="loadByCategory"
          />
          <Form v-else class="mb-4" layout="inline" @submit.prevent="loadByCategory">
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
          <Card v-if="compact" :body-style="{ padding: '14px 16px' }" :loading="loadingCategory">
            <div class="flex items-baseline justify-between gap-3">
              <h2 class="text-base font-semibold">Lượt mượn theo thể loại</h2>
              <span class="text-xl font-semibold tabular-nums">{{ totalLoans }}</span>
            </div>
            <p v-if="byCategory.length === 0" class="mt-2 text-muted-foreground">Không có lượt mượn trong khoảng này.</p>
            <div v-for="r in byCategory" :key="r.category" class="mt-3">
              <div class="flex justify-between gap-3">
                <span>{{ r.category }}</span>
                <span class="shrink-0 tabular-nums">
                  <strong>{{ r.loans }}</strong> <span class="text-muted-foreground">lượt, {{ percent(r.loans) }}%</span>
                </span>
              </div>
              <Progress :percent="percent(r.loans)" :show-info="false" class="!m-0" stroke-color="hsl(var(--primary))" />
              <div class="text-sm text-muted-foreground">{{ r.readers }} độc giả</div>
            </div>
          </Card>
          <Table
            v-else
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
          <Cards
            v-if="compact"
            v-slot="{ item }"
            :items="overdue"
            :loading="loadingLists"
            empty="Không có sách quá hạn."
            row-key="barcode"
          >
            <div class="flex items-start justify-between gap-3">
              <div class="min-w-0">
                <div class="text-base leading-snug font-semibold">{{ item.title }}</div>
                <div class="font-mono text-sm text-muted-foreground">{{ item.barcode }}</div>
              </div>
              <Tag class="!mr-0" color="error">Trễ {{ item.days_late }} ngày</Tag>
            </div>
            <div class="mt-2">
              {{ item.reader_name }}, {{ item.card_no
              }}<template v-if="item.phone">, <a :href="`tel:${item.phone}`">{{ item.phone }}</a></template>
            </div>
            <div class="mt-2 flex justify-between gap-3 border-t border-border pt-2">
              <span class="text-muted-foreground">Hạn trả {{ formatDate(item.due_date) }}</span>
              <span>Phạt dự tính <strong class="tabular-nums">{{ formatMoney(item.late_fine) }}</strong></span>
            </div>
          </Cards>
          <Table
            v-else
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
          <template v-if="compact">
            <p v-if="debtors.length" class="mb-3 flex justify-between gap-3">
              <span class="text-muted-foreground">Tổng còn nợ</span>
              <strong class="text-base tabular-nums">{{ formatMoney(totalDebt) }}</strong>
            </p>
            <Cards
              v-slot="{ item }"
              :items="debtors"
              :loading="loadingLists"
              empty="Không độc giả nào còn nợ."
              row-key="id"
            >
              <div class="flex items-center gap-3">
                <div class="min-w-0 flex-1">
                  <div class="text-base font-semibold">{{ item.full_name }}</div>
                  <div class="text-sm text-muted-foreground">
                    {{ item.card_no }}<template v-if="item.phone">, <a :href="`tel:${item.phone}`">{{ item.phone }}</a></template>
                  </div>
                </div>
                <div class="text-base font-semibold tabular-nums text-destructive">{{ formatMoney(item.debt) }}</div>
              </div>
            </Cards>
          </template>
          <Table
            v-else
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

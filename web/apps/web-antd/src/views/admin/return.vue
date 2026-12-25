<script lang="ts" setup>
import type { TableColumnsType } from 'ant-design-vue';

import type { OpenLoanItem, ReturnCondition, ReturnResult } from '#/types/models';

import { computed, ref } from 'vue';
import { useRouter } from 'vue-router';

import { Page } from '@vben/common-ui';

import { Trash2 } from '@lucide/vue';
import {
  Button,
  Card,
  Form,
  FormItem,
  InputNumber,
  InputSearch,
  List,
  ListItem,
  ListItemMeta,
  message,
  Segmented,
  Select,
  Table,
  Tag,
} from 'ant-design-vue';

import { adminApi, errorMessage } from '#/api';
import ActionBar from '#/components/action-bar.vue';
import Cards from '#/components/cards.vue';
import { useCompact } from '#/composables/use-compact';
import { useAuthStore } from '#/store';
import { formatDate, formatMoney, formatThousands, parseThousands, returnCondition } from '#/utils/format';

defineOptions({ name: 'AdminReturn' });

// Màn hình Nhận trả (YC07): phạt trễ tính theo QĐ4, hư do thủ thư nhập, mất = giá sách.
interface Row {
  condition: ReturnCondition;
  damageFee: null | number;
  item: OpenLoanItem;
}

const router = useRouter();
const authStore = useAuthStore();
const barcode = ref('');
const scanError = ref('');
const rows = ref<Row[]>([]);
const result = ref<null | ReturnResult>(null);
const looking = ref(false);
const saving = ref(false);
const compact = useCompact();

const columns: TableColumnsType<Row> = [
  { key: 'book', title: 'Sách' },
  { key: 'reader', title: 'Độc giả' },
  { key: 'due', title: 'Hạn trả', width: 110 },
  { key: 'late', title: 'Trễ', width: 90 },
  { key: 'condition', title: 'Tình trạng', width: 230 },
  { align: 'right', key: 'fine', title: 'Phạt', width: 120 },
  { align: 'right', key: 'action', width: 60 },
];

/** Ô nhập tiền hiện kiểu Việt Nam (15.000) */
const rowKey = (r: Row) => r.item.item_id;

function conditionOptions(r: Row) {
  return [
    { label: returnCondition.normal, value: 'normal' },
    { label: returnCondition.damaged, value: 'damaged' },
    { label: `${returnCondition.lost} (phạt ${formatMoney(r.item.price)})`, value: 'lost' },
  ];
}

/** Thanh chọn trên màn hình hẹp: nhãn ngắn, tiền phạt đã hiện ngay dưới */
const conditionTabs = (['normal', 'damaged', 'lost'] as const).map((value) => ({ label: returnCondition[value], value }));

function rowFine(r: Row): number {
  if (r.condition === 'damaged') return r.item.late_fine + (r.damageFee ?? 0);
  if (r.condition === 'lost') return r.item.late_fine + r.item.price;
  return r.item.late_fine;
}

/** "Nguyễn Văn A, hư, phạt 20.000 đ" */
function resultLine(it: ReturnResult['items'][number]): string {
  const fine = it.fines ? `, phạt ${formatMoney(it.fines)}` : '';
  return `${it.reader_name}, ${returnCondition[it.condition].toLowerCase()}${fine}`;
}

const total = computed(() => rows.value.reduce((sum, r) => sum + rowFine(r), 0));
const valid = computed(
  () => rows.value.length > 0 && rows.value.every((r) => r.condition !== 'damaged' || (r.damageFee ?? 0) > 0),
);

async function add() {
  scanError.value = '';
  const code = barcode.value.trim();
  if (!code) return;
  if (rows.value.some((r) => r.item.barcode === code)) {
    scanError.value = `Cuốn ${code} đã có trong danh sách`;
    return;
  }
  looking.value = true;
  try {
    rows.value.push({ condition: 'normal', damageFee: null, item: await adminApi.returnLookup(code) });
    barcode.value = '';
  } catch (error) {
    scanError.value = errorMessage(error);
  } finally {
    looking.value = false;
  }
}

async function submit() {
  saving.value = true;
  try {
    result.value = await adminApi.returnBooks(
      rows.value.map((r) => ({
        barcode: r.item.barcode,
        condition: r.condition,
        damage_fee: r.condition === 'damaged' ? (r.damageFee ?? 0) : 0,
      })),
    );
    message.success(`Đã nhận trả ${result.value.items.length} cuốn`);
    rows.value = [];
  } finally {
    saving.value = false;
  }
}
</script>

<template>
  <Page description="Quét mã vạch từng cuốn độc giả trả, chọn tình trạng rồi xác nhận." title="Nhận trả sách">
    <Card v-if="result" class="mb-4 max-w-3xl" title="Đã nhận trả">
      <p class="mb-4 text-muted-foreground">Tổng tiền phạt phát sinh: {{ formatMoney(result.total_fines) }}</p>
      <List :data-source="result.items" bordered size="small">
        <template #renderItem="{ item }">
          <ListItem>
            <ListItemMeta>
              <template #title>
                {{ item.title }}
                <span class="font-mono text-xs font-normal text-muted-foreground">{{ item.barcode }}</span>
              </template>
              <template #description>{{ resultLine(item) }}</template>
            </ListItemMeta>
            <Tag v-if="item.held_for" color="warning">Để riêng cho {{ item.held_for }} (đặt giữ)</Tag>
          </ListItem>
        </template>
      </List>
      <div class="mt-4 flex gap-2">
        <Button
          v-if="result.total_fines > 0 && authStore.can('fine:collect')"
          type="primary"
          @click="router.push({ name: 'AdminPayments' })"
        >
          Thu tiền phạt
        </Button>
        <Button @click="result = null">Đóng</Button>
      </div>
    </Card>

    <Card>
      <Form class="max-w-md" layout="vertical" @submit.prevent>
        <FormItem
          :help="scanError || undefined"
          :validate-status="scanError ? 'error' : undefined"
          class="mb-4"
          label="Mã vạch"
        >
          <InputSearch
            v-model:value="barcode"
            :loading="looking"
            autocomplete="off"
            enter-button="Thêm"
            placeholder="VD: C0000001"
            @search="add"
          />
        </FormItem>
      </Form>

      <p v-if="compact && rows.length === 0" class="text-muted-foreground">Chưa quét cuốn nào.</p>
      <Table
        v-if="!compact"
        :columns="columns"
        :data-source="rows"
        :locale="{ emptyText: 'Chưa quét cuốn nào.' }"
        :pagination="false"
        :row-key="rowKey"
        :scroll="{ x: 900 }"
        size="small"
      >
        <template #bodyCell="{ column, record, index }">
          <template v-if="column.key === 'book'">
            <div class="font-medium">{{ record.item.title }}</div>
            <div class="font-mono text-xs text-muted-foreground">{{ record.item.barcode }}</div>
          </template>
          <template v-else-if="column.key === 'reader'">
            {{ record.item.reader_name }}
            <div class="text-xs text-muted-foreground">{{ record.item.card_no }}</div>
          </template>
          <template v-else-if="column.key === 'due'">{{ formatDate(record.item.due_date) }}</template>
          <template v-else-if="column.key === 'late'">
            <Tag v-if="record.item.days_late > 0" color="error">{{ record.item.days_late }} ngày</Tag>
            <span v-else class="text-muted-foreground">—</span>
          </template>
          <template v-else-if="column.key === 'condition'">
            <div class="grid gap-1.5">
              <Select
                v-model:value="record.condition"
                :options="conditionOptions(record as Row)"
                aria-label="Tình trạng"
                class="w-full"
              />
              <InputNumber
                v-if="record.condition === 'damaged'"
                v-model:value="record.damageFee"
                :formatter="formatThousands"
                :min="1"
                :parser="parseThousands"
                :precision="0"
                :step="1000"
                aria-label="Tiền phạt hư"
                class="w-full"
                placeholder="Tiền phạt hư"
              />
            </div>
          </template>
          <template v-else-if="column.key === 'fine'">
            <span class="tabular-nums">{{ formatMoney(rowFine(record as Row)) }}</span>
          </template>
          <template v-else-if="column.key === 'action'">
            <Button aria-label="Bỏ khỏi danh sách" size="small" type="text" @click="rows.splice(index, 1)">
              <template #icon><Trash2 class="size-4" /></template>
            </Button>
          </template>
        </template>
      </Table>

      <ActionBar class="mt-4 flex flex-wrap items-center gap-4">
        <span class="max-lg:flex max-lg:w-full max-lg:justify-between max-lg:gap-2 md:w-auto">
          Tổng phạt dự tính<template v-if="!compact">: </template>
          <strong class="tabular-nums">{{ formatMoney(total) }}</strong>
        </span>
        <Button :disabled="!valid" :loading="saving" type="primary" @click="submit">
          Xác nhận trả ({{ rows.length }} cuốn)
        </Button>
      </ActionBar>
    </Card>

    <Cards v-if="compact && rows.length" v-slot="{ index, item: r }" :items="rows" :row-key="rowKey" class="mt-3" empty="">
      <div class="flex items-start gap-2">
        <div class="min-w-0 flex-1">
          <div class="text-base leading-snug font-semibold">{{ r.item.title }}</div>
          <div class="text-sm text-muted-foreground">
            <span class="font-mono">{{ r.item.barcode }}</span>, {{ r.item.reader_name }}
          </div>
          <div class="text-sm text-muted-foreground">
            Hạn trả {{ formatDate(r.item.due_date) }}
            <Tag v-if="r.item.days_late > 0" class="ml-1" color="error">Trễ {{ r.item.days_late }} ngày</Tag>
          </div>
        </div>
        <Button :aria-label="`Bỏ ${r.item.title} khỏi danh sách`" danger type="text" @click="rows.splice(index, 1)">
          <template #icon><Trash2 class="inline size-5" /></template>
        </Button>
      </div>
      <Segmented v-model:value="r.condition" :options="conditionTabs" aria-label="Tình trạng" block class="mt-3" />
      <InputNumber
        v-if="r.condition === 'damaged'"
        :value="r.damageFee ?? undefined"
        :formatter="formatThousands"
        :min="1"
        :parser="parseThousands"
        :precision="0"
        :step="1000"
        aria-label="Tiền phạt hư"
        class="mt-3 !w-full"
        inputmode="numeric"
        placeholder="Tiền phạt hư (đồng)"
        @update:value="(v) => (r.damageFee = v as null | number)"
      />
      <div class="mt-3 flex justify-between gap-2">
        <span class="text-muted-foreground">Tiền phạt</span>
        <strong class="tabular-nums">{{ formatMoney(rowFine(r)) }}</strong>
      </div>
    </Cards>
  </Page>
</template>

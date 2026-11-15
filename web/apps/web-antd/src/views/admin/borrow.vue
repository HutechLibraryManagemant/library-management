<script lang="ts" setup>
import type { TableColumnsType } from 'ant-design-vue';

import type { CopyInfo, Eligibility, LoanResult } from '#/types/models';

import { computed, ref } from 'vue';

import { Page } from '@vben/common-ui';

import { Printer, Trash2 } from '@lucide/vue';
import { Alert, Button, Card, Col, Descriptions, DescriptionsItem, Form, FormItem, InputSearch, message, Row, Table, Tag } from 'ant-design-vue';

import { adminApi, errorMessage } from '#/api';
import { copyStatus, formatDate, formatDateTime, formatMoney } from '#/utils/format';

defineOptions({ name: 'AdminBorrow' });

// Màn hình Cho mượn (YC06): kiểm tra ở đây chỉ để báo sớm, server kiểm lại QĐ3.
const cardNo = ref('');
const barcode = ref('');
const reader = ref<Eligibility | null>(null);
const cardError = ref('');
const copyError = ref('');
const cart = ref<CopyInfo[]>([]);
const result = ref<LoanResult | null>(null);
const checking = ref(false);
const saving = ref(false);

const eligible = computed(() => reader.value !== null && reader.value.problems.length === 0);
const canBorrow = computed(() => eligible.value && cart.value.length > 0);
const slotsLeft = computed(() =>
  reader.value ? reader.value.max_loans - reader.value.reader.active_loans - cart.value.length : 0,
);

const cartColumns: TableColumnsType<CopyInfo> = [
  { dataIndex: 'title', key: 'title', title: 'Sách' },
  { dataIndex: 'barcode', key: 'barcode', title: 'Mã vạch', width: 130 },
  { align: 'right', key: 'action', width: 60 },
];
const resultColumns: TableColumnsType<LoanResult['items'][number]> = [
  { dataIndex: 'title', key: 'title', title: 'Sách' },
  { dataIndex: 'barcode', key: 'barcode', title: 'Mã vạch', width: 130 },
  { customRender: ({ text }) => formatDate(text), dataIndex: 'due_date', key: 'due', title: 'Hạn trả', width: 120 },
];

async function checkCard() {
  cardError.value = '';
  reader.value = null;
  cart.value = [];
  if (!cardNo.value.trim()) return;
  checking.value = true;
  try {
    reader.value = await adminApi.checkCard(cardNo.value.trim());
  } catch (error) {
    cardError.value = errorMessage(error);
  } finally {
    checking.value = false;
  }
}

async function addCopy() {
  copyError.value = '';
  const code = barcode.value.trim();
  if (!code || !reader.value) return;
  if (cart.value.some((c) => c.barcode === code)) {
    copyError.value = `Cuốn ${code} đã có trong giỏ`;
    return;
  }
  try {
    const c = await adminApi.lookupCopy(code);
    const heldForOther = c.status === 'reserved' && c.held_for_reader_id !== reader.value.reader.id;
    if (c.status !== 'available' && c.status !== 'reserved') {
      copyError.value = `Cuốn ${code} đang ở trạng thái “${copyStatus[c.status].label}”`;
    } else if (heldForOther) {
      copyError.value = `Cuốn ${code} đang được giữ cho ${c.held_for}`;
    } else if (slotsLeft.value <= 0) {
      copyError.value = `Độc giả chỉ được mượn tối đa ${reader.value.max_loans} cuốn (QĐ3)`;
    } else {
      cart.value.push(c);
      barcode.value = '';
    }
  } catch (error) {
    copyError.value = errorMessage(error);
  }
}

async function submit() {
  saving.value = true;
  try {
    result.value = await adminApi.borrow(
      cardNo.value.trim(),
      cart.value.map((c) => c.barcode),
    );
    message.success(`Đã lập phiếu mượn số ${result.value.loan_id}`);
  } finally {
    saving.value = false;
  }
}

function print() {
  window.print();
}

function reset() {
  cardNo.value = '';
  barcode.value = '';
  reader.value = null;
  cart.value = [];
  result.value = null;
}
</script>

<template>
  <Page description="Quét số thẻ độc giả, rồi quét mã vạch từng cuốn sách." title="Cho mượn sách">
    <Card v-if="result" class="max-w-3xl" :title="`Phiếu mượn số ${result.loan_id}`">
      <p class="mb-4 text-muted-foreground">
        {{ result.reader_name }}, thẻ {{ result.card_no }}, lập lúc {{ formatDateTime(result.borrowed_at) }}
      </p>
      <Table :columns="resultColumns" :data-source="result.items" :pagination="false" row-key="item_id" size="small" />
      <div class="mt-4 flex gap-2 print:hidden">
        <Button @click="print">
          <template #icon><Printer class="mr-1 inline size-4" /></template>
          In phiếu
        </Button>
        <Button type="primary" @click="reset">Lập phiếu mới</Button>
      </div>
    </Card>

    <Row v-else :gutter="[16, 16]">
      <Col :lg="9" :xs="24">
        <Card title="Độc giả">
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
                enter-button="Kiểm tra"
                placeholder="VD: TV000001"
                @search="checkCard"
              />
            </FormItem>
          </Form>

          <template v-if="reader">
            <Descriptions :column="1" bordered size="small">
              <DescriptionsItem label="Họ tên">{{ reader.reader.full_name }}</DescriptionsItem>
              <DescriptionsItem label="Hạn thẻ">{{ formatDate(reader.reader.card_expires_at) }}</DescriptionsItem>
              <DescriptionsItem label="Đang mượn">{{ reader.reader.active_loans }}/{{ reader.max_loans }} cuốn</DescriptionsItem>
              <DescriptionsItem label="Quá hạn">{{ reader.reader.overdue_loans }} cuốn</DescriptionsItem>
              <DescriptionsItem label="Nợ phạt">{{ formatMoney(reader.reader.debt) }}</DescriptionsItem>
            </Descriptions>
            <Alert v-if="reader.problems.length" class="mt-4" message="Chưa cho mượn được" show-icon type="error">
              <template #description>
                <ul class="list-disc pl-4">
                  <li v-for="p in reader.problems" :key="p">{{ p }}</li>
                </ul>
              </template>
            </Alert>
            <Tag v-else class="mt-4" color="success">Đủ điều kiện mượn</Tag>
          </template>
        </Card>
      </Col>

      <Col :lg="15" :xs="24">
        <Card title="Giỏ mượn">
          <template v-if="reader" #extra>
            <span class="text-muted-foreground">Còn mượn thêm được {{ Math.max(slotsLeft, 0) }} cuốn</span>
          </template>
          <Form layout="vertical" @submit.prevent>
            <FormItem
              :help="copyError || undefined"
              :validate-status="copyError ? 'error' : undefined"
              class="mb-4"
              label="Mã vạch cuốn sách"
            >
              <InputSearch
                v-model:value="barcode"
                :disabled="!eligible"
                autocomplete="off"
                enter-button="Thêm"
                placeholder="VD: C0000001"
                @search="addCopy"
              />
            </FormItem>
          </Form>
          <Table
            :columns="cartColumns"
            :data-source="cart"
            :locale="{ emptyText: 'Chưa có cuốn nào' }"
            :pagination="false"
            row-key="id"
            size="small"
          >
            <template #bodyCell="{ column, record, index }">
              <template v-if="column.key === 'title'">
                {{ record.title }}
                <Tag v-if="record.status === 'reserved'" class="ml-1" color="warning">Đặt giữ</Tag>
              </template>
              <template v-else-if="column.key === 'action'">
                <Button aria-label="Bỏ khỏi giỏ" size="small" type="text" @click="cart.splice(index, 1)">
                  <template #icon><Trash2 class="size-4" /></template>
                </Button>
              </template>
            </template>
          </Table>
          <Button :disabled="!canBorrow" :loading="saving" class="mt-4" type="primary" @click="submit">
            Lập phiếu mượn ({{ cart.length }} cuốn)
          </Button>
        </Card>
      </Col>
    </Row>
  </Page>
</template>

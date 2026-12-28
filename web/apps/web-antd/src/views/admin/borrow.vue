<script lang="ts" setup>
import type { TableColumnsType } from 'ant-design-vue';

import type { BorrowPayment, CopyInfo, Eligibility, LoanResult } from '#/types/models';

import { computed, ref } from 'vue';

import { Page } from '@vben/common-ui';

import { ExternalLink, Printer, Trash2 } from '@lucide/vue';
import { useIntervalFn, useNow } from '@vueuse/core';
import {
  Alert,
  Button,
  Card,
  Col,
  Descriptions,
  DescriptionsItem,
  Form,
  FormItem,
  InputSearch,
  List,
  ListItem,
  message,
  Popconfirm,
  QRCode,
  Row,
  Table,
  Tag,
} from 'ant-design-vue';

import { adminApi, errorMessage } from '#/api';
import ActionBar from '#/components/action-bar.vue';
import BookLine from '#/components/book-line.vue';
import Fact from '#/components/fact.vue';
import { useCompact } from '#/composables/use-compact';
import { copyStatus, formatDate, formatDateTime, formatMoney } from '#/utils/format';

defineOptions({ name: 'AdminBorrow' });

// Màn hình Cho mượn (YC06): kiểm tra ở đây chỉ để báo sớm, server kiểm lại QĐ3.
// Có phí mượn (QĐ9, YC16): lập phiếu ra mã QR VNPay, phiếu mượn chỉ có sau khi độc giả trả.
const cardNo = ref('');
const barcode = ref('');
const reader = ref<Eligibility | null>(null);
const cardError = ref('');
const copyError = ref('');
const cart = ref<CopyInfo[]>([]);
const result = ref<LoanResult | null>(null);
const checking = ref(false);
const saving = ref(false);
/** phiếu đang chờ độc giả trả phí mượn qua VNPay */
const waiting = ref<LoanResult | null>(null);
const payment = ref<BorrowPayment | null>(null);
const cancelling = ref(false);
const now = useNow();
const compact = useCompact();

const eligible = computed(() => reader.value !== null && reader.value.problems.length === 0);
const canBorrow = computed(() => eligible.value && cart.value.length > 0);
const slotsLeft = computed(() =>
  reader.value ? reader.value.max_loans - reader.value.reader.active_loans - cart.value.length : 0,
);
const fee = computed(() => (reader.value?.borrow_fee ?? 0) * cart.value.length);
const secondsLeft = computed(() =>
  payment.value ? Math.max(0, Math.floor((Date.parse(payment.value.expires_at) - now.value.getTime()) / 1000)) : 0,
);
const countdown = computed(() => {
  const s = secondsLeft.value;
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`;
});
const closedMessage: Record<string, string> = {
  cancelled: 'Đã hủy phiếu, các cuốn sách đã trả về.',
  expired: 'Quá 15 phút độc giả chưa thanh toán nên phiếu đã hủy, các cuốn sách đã trả về.',
  failed: 'Thanh toán không thành công (độc giả hủy hoặc thẻ bị từ chối). Các cuốn sách đã trả về.',
};

// Hỏi server 2 giây một lần xem VNPay đã báo kết quả chưa
const polling = useIntervalFn(
  async () => {
    if (!payment.value) return;
    try {
      payment.value = await adminApi.borrowPayment(payment.value.id);
    } catch {
      return; // mạng chập chờn: lần sau hỏi lại
    }
    if (payment.value.status === 'pending') return;
    polling.pause();
    if (payment.value.status === 'paid' && payment.value.loan) {
      result.value = payment.value.loan;
      message.success(`Độc giả đã thanh toán, đã lập phiếu mượn số ${result.value.loan_id}`);
    }
  },
  2000,
  { immediate: false },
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
    const res = await adminApi.borrow(
      cardNo.value.trim(),
      cart.value.map((c) => c.barcode),
    );
    if (res.payment) {
      waiting.value = res;
      payment.value = res.payment;
      polling.resume();
      return;
    }
    result.value = res;
    message.success(`Đã lập phiếu mượn số ${res.loan_id}`);
  } finally {
    saving.value = false;
  }
}

async function cancelPayment() {
  if (!payment.value) return;
  cancelling.value = true;
  try {
    await adminApi.cancelBorrowPayment(payment.value.id);
    polling.pause();
    payment.value = { ...payment.value, status: 'cancelled' };
  } finally {
    cancelling.value = false;
  }
}

/** Phiếu thanh toán đã đóng mà chưa trả: quay lại giỏ để lập lại */
async function backToCart() {
  waiting.value = null;
  payment.value = null;
  await checkCardKeepCart();
}

/** Kiểm lại thẻ (số cuốn đang mượn đã đổi) nhưng giữ giỏ */
async function checkCardKeepCart() {
  const keep = cart.value;
  await checkCard();
  cart.value = keep;
}

function print() {
  window.print();
}

function reset() {
  polling.pause();
  cardNo.value = '';
  barcode.value = '';
  reader.value = null;
  cart.value = [];
  result.value = null;
  waiting.value = null;
  payment.value = null;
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

    <Card v-else-if="waiting && payment" class="max-w-3xl" title="Chờ độc giả thanh toán phí mượn">
      <div v-if="payment.status === 'pending'" class="flex flex-wrap gap-8">
        <div class="flex flex-col items-center gap-2">
          <QRCode :size="260" :status="secondsLeft > 0 ? 'active' : 'expired'" :value="payment.pay_url" error-level="L" />
          <span class="max-w-64 text-center text-sm text-muted-foreground">
            Độc giả quét mã bằng camera điện thoại để mở trang thanh toán VNPay.
          </span>
        </div>
        <div class="min-w-64 flex-1">
          <Alert v-if="payment.mock" class="mb-4" message="VNPay giả lập để demo, không thu tiền thật" show-icon type="warning" />
          <Descriptions :column="1" bordered size="small">
            <DescriptionsItem label="Độc giả">{{ waiting.reader_name }}, thẻ {{ waiting.card_no }}</DescriptionsItem>
            <DescriptionsItem label="Sách">{{ waiting.items.length }} cuốn</DescriptionsItem>
            <DescriptionsItem label="Phí mượn">
              <span class="text-base font-semibold">{{ formatMoney(payment.amount) }}</span>
            </DescriptionsItem>
            <DescriptionsItem label="Thời gian còn lại">
              {{ secondsLeft > 0 ? countdown : 'Hết giờ, đang chờ VNPay xác nhận lần cuối' }}
            </DescriptionsItem>
          </Descriptions>
          <p class="mt-4 text-sm text-muted-foreground">
            Màn hình tự chuyển sang phiếu mượn khi VNPay báo đã nhận tiền.
          </p>
          <div class="mt-4 flex flex-wrap gap-2">
            <Button :href="payment.pay_url" target="_blank">
              <template #icon><ExternalLink class="mr-1 inline size-4" /></template>
              Mở trang thanh toán
            </Button>
            <Popconfirm
              cancel-text="Không"
              ok-text="Hủy phiếu"
              title="Hủy phiếu và trả sách về? Chỉ hủy khi độc giả chưa thanh toán."
              @confirm="cancelPayment"
            >
              <Button :loading="cancelling" danger>Hủy phiếu</Button>
            </Popconfirm>
          </div>
        </div>
      </div>
      <template v-else>
        <Alert :message="closedMessage[payment.status]" show-icon type="warning" />
        <div class="mt-4 flex gap-2">
          <Button type="primary" @click="backToCart">Quay lại giỏ mượn</Button>
          <Button @click="reset">Lập phiếu mới</Button>
        </div>
      </template>
    </Card>

    <Row v-else :gutter="[16, 16]">
      <Col :lg="9" :md="12" :xs="24">
        <Card :title="compact ? undefined : 'Độc giả'">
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
            <template v-if="compact">
              <div class="mb-2 flex items-start justify-between gap-3">
                <span class="text-lg font-semibold">{{ reader.reader.full_name }}</span>
                <Tag v-if="!reader.problems.length" class="!mt-1 !mr-0" color="success">Được mượn</Tag>
              </div>
              <div class="grid grid-cols-2 gap-3">
                <Fact label="Hạn thẻ">{{ formatDate(reader.reader.card_expires_at) }}</Fact>
                <Fact label="Đang mượn">{{ reader.reader.active_loans }} / {{ reader.max_loans }} cuốn</Fact>
                <Fact :danger="reader.reader.overdue_loans > 0" label="Quá hạn">{{ reader.reader.overdue_loans }} cuốn</Fact>
                <Fact :danger="reader.reader.debt > 0" label="Nợ phạt">{{ formatMoney(reader.reader.debt) }}</Fact>
              </div>
            </template>
            <Descriptions v-else :column="1" bordered size="small">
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
            <Tag v-else-if="!compact" class="mt-4" color="success">Đủ điều kiện mượn</Tag>
          </template>
        </Card>
      </Col>

      <Col :lg="15" :md="12" :xs="24">
        <Card :title="compact ? undefined : 'Giỏ mượn'">
          <template v-if="reader && !compact" #extra>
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
          <template v-if="compact">
            <div class="flex flex-wrap items-baseline justify-between gap-x-3">
              <span class="text-base font-semibold">Giỏ mượn ({{ cart.length }})</span>
              <span v-if="reader" class="text-sm text-muted-foreground">Còn thêm được {{ Math.max(slotsLeft, 0) }} cuốn</span>
            </div>
            <List :data-source="cart" :locale="{ emptyText: 'Chưa có cuốn nào' }" row-key="id">
              <template #renderItem="{ item, index }">
                <ListItem class="!px-0">
                  <BookLine :title="item.title" :tone="item.category_id" class="w-full">
                    <span class="font-mono">{{ item.barcode }}</span>
                    <Tag v-if="item.status === 'reserved'" class="ml-2" color="warning">Đặt giữ</Tag>
                    <template #extra>
                      <Button :aria-label="`Bỏ ${item.title} khỏi giỏ`" danger type="text" @click="cart.splice(index, 1)">
                        <template #icon><Trash2 class="inline size-5" /></template>
                      </Button>
                    </template>
                  </BookLine>
                </ListItem>
              </template>
            </List>
          </template>
          <Table
            v-else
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
          <p v-if="reader && reader.borrow_fee > 0" class="mt-4 text-muted-foreground">
            Phí mượn {{ formatMoney(reader.borrow_fee) }} mỗi cuốn, độc giả trả qua VNPay trước khi nhận sách.
          </p>
          <ActionBar class="mt-4">
            <div v-if="compact && reader" class="flex w-full justify-between gap-2 text-muted-foreground md:w-auto">
              Hạn trả <strong class="text-foreground">{{ formatDate(reader.due_date) }}</strong>
            </div>
            <Button :disabled="!canBorrow" :loading="saving" type="primary" @click="submit">
              Lập phiếu mượn ({{ cart.length }} cuốn{{ fee > 0 ? `, thu ${formatMoney(fee)}` : '' }})
            </Button>
          </ActionBar>
        </Card>
      </Col>
    </Row>
  </Page>
</template>

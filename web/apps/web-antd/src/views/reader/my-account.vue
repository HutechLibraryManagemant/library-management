<script lang="ts" setup>
import type { TableColumnsType } from 'ant-design-vue';

import type { DebtInfo, FineRow, MyLoanItem, PaymentRow, ReaderRow, ReservationRow } from '#/types/models';

import { computed, onMounted, ref } from 'vue';
import { RouterLink, useRouter } from 'vue-router';

import { IdCard, RotateCcw } from '@lucide/vue';
import {
  Alert,
  Button,
  Card,
  Col,
  Descriptions,
  DescriptionsItem,
  message,
  Popconfirm,
  Row,
  Segmented,
  Spin,
  Statistic,
  Table,
  TabPane,
  Tabs,
  Tag,
} from 'ant-design-vue';

import { errorMessage, meApi } from '#/api';
import BookLine from '#/components/book-line.vue';
import Cards from '#/components/cards.vue';
import Fact from '#/components/fact.vue';
import { useCompact } from '#/composables/use-compact';
import { useAuthStore } from '#/store';
import { daysUntil, fineReason, formatDate, formatDateTime, formatMoney, reservationStatus, returnCondition } from '#/utils/format';

defineOptions({ name: 'MyAccount' });

const router = useRouter();
const authStore = useAuthStore();
const card = ref<null | ReaderRow>(null);
const active = ref<MyLoanItem[]>([]);
const history = ref<MyLoanItem[]>([]);
const fines = ref<DebtInfo | null>(null);
const reservations = ref<ReservationRow[]>([]);
const error = ref('');

// Màn hình hẹp: thẻ thư viện, thanh chọn mục và danh sách dạng thẻ thay cho tab và bảng
const compact = useCompact();
const tab = ref('loans');
const tabOptions = computed(() => [
  { label: 'Đang mượn', value: 'loans' },
  ...(authStore.can('self:reserve') ? [{ label: 'Đặt giữ', value: 'reservations' }] : []),
  { label: 'Lịch sử', value: 'history' },
  { label: 'Phạt', value: 'fines' },
  { label: 'Thẻ', value: 'card' },
]);

const danger = { color: 'hsl(var(--destructive))' };

const activeColumns: TableColumnsType<MyLoanItem> = [
  { dataIndex: 'title', key: 'title', title: 'Sách' },
  { dataIndex: 'barcode', key: 'barcode', title: 'Mã vạch', width: 120 },
  { customRender: ({ text }) => formatDate(text), dataIndex: 'borrowed_at', key: 'borrowed', title: 'Ngày mượn', width: 120 },
  { dataIndex: 'due_date', key: 'due', title: 'Hạn trả', width: 170 },
  { align: 'right', key: 'renew', title: 'Gia hạn', width: 160 },
];
const historyColumns: TableColumnsType<MyLoanItem> = [
  { dataIndex: 'title', key: 'title', title: 'Sách' },
  { customRender: ({ text }) => formatDate(text), dataIndex: 'borrowed_at', key: 'borrowed', title: 'Ngày mượn', width: 120 },
  { customRender: ({ text }) => formatDateTime(text), dataIndex: 'returned_at', key: 'returned', title: 'Ngày trả', width: 160 },
  {
    customRender: ({ text }) => (text ? returnCondition[text as MyLoanItem['return_condition'] & string] : '—'),
    dataIndex: 'return_condition',
    key: 'condition',
    title: 'Tình trạng khi trả',
    width: 150,
  },
];
const fineColumns: TableColumnsType<FineRow> = [
  { customRender: ({ text }) => formatDate(text), dataIndex: 'created_at', key: 'date', title: 'Ngày', width: 120 },
  { customRender: ({ text }) => fineReason[text as FineRow['reason']], dataIndex: 'reason', key: 'reason', title: 'Lý do', width: 140 },
  { dataIndex: 'title', key: 'title', title: 'Sách' },
  { align: 'right', customRender: ({ text }) => formatMoney(text), dataIndex: 'amount', key: 'amount', title: 'Số tiền', width: 130 },
];
const paymentColumns: TableColumnsType<PaymentRow> = [
  { customRender: ({ text }) => formatDateTime(text), dataIndex: 'created_at', key: 'date', title: 'Thời gian' },
  { dataIndex: 'collected_by', key: 'by', title: 'Người thu' },
  { align: 'right', customRender: ({ text }) => formatMoney(text), dataIndex: 'amount', key: 'amount', title: 'Số tiền' },
];
const reservationColumns: TableColumnsType<ReservationRow> = [
  { dataIndex: 'title', key: 'title', title: 'Sách' },
  { customRender: ({ text }) => formatDate(text), dataIndex: 'created_at', key: 'date', title: 'Ngày đặt', width: 120 },
  { dataIndex: 'status', key: 'status', title: 'Trạng thái', width: 130 },
  { key: 'note', title: 'Ghi chú' },
  { align: 'right', key: 'action', width: 90 },
];

async function load() {
  try {
    const [c, a, h, f] = await Promise.all([meApi.card(), meApi.loans('active'), meApi.loans('history'), meApi.fines()]);
    card.value = c;
    active.value = a;
    history.value = h;
    fines.value = f;
    if (authStore.can('self:reserve')) reservations.value = await meApi.reservations();
  } catch (error_) {
    error.value = errorMessage(error_);
  }
}

async function renew(item: MyLoanItem) {
  const r = await meApi.renew(item.item_id);
  message.success(`Đã gia hạn “${r.title}” đến ${formatDate(r.due_date)}`);
  active.value = await meApi.loans('active');
}

async function cancel(r: ReservationRow) {
  await meApi.cancelReservation(r.id);
  message.success(`Đã hủy đặt giữ “${r.title}”`);
  reservations.value = await meApi.reservations();
}

const isOpen = (r: ReservationRow) => r.status === 'waiting' || r.status === 'ready';

function renewHint(it: MyLoanItem): string {
  if (it.overdue) return 'Đã quá hạn';
  if (it.others_waiting > 0) return 'Có người đặt giữ';
  return 'Đã gia hạn tối đa';
}

onMounted(load);
</script>

<template>
  <h1 class="font-serif text-3xl font-semibold tracking-tight">Tài khoản của tôi</h1>
  <p class="mt-2 mb-5 text-sm text-muted-foreground lg:mb-8">Sách đang mượn, hạn trả, tiền phạt và lượt đặt giữ của bạn.</p>

  <Alert v-if="error" :message="error" class="max-w-xl" show-icon type="error" />

  <template v-else-if="card">
    <template v-if="compact">
      <div class="flex items-center gap-4 rounded-xl bg-primary px-5 py-4 text-primary-foreground">
        <div class="min-w-0 flex-1">
          <div class="text-sm opacity-90">Thẻ thư viện</div>
          <div class="text-2xl font-semibold tracking-wide">{{ card.card_no ?? '—' }}</div>
          <div class="text-sm opacity-90">
            {{ card.full_name }},
            {{ card.card_status === 'active' ? `hạn đến ${formatDate(card.card_expires_at)}` : 'thẻ đang bị khóa' }}
          </div>
        </div>
        <IdCard class="size-9 shrink-0 text-(--foil)" />
      </div>
      <Card :body-style="{ padding: '14px 16px' }" class="mt-3">
        <div class="grid grid-cols-3 gap-3">
          <Fact label="Đang mượn">{{ card.active_loans }}</Fact>
          <Fact :danger="card.overdue_loans > 0" label="Quá hạn">{{ card.overdue_loans }}</Fact>
          <Fact :danger="card.debt > 0" label="Còn nợ">{{ formatMoney(card.debt) }}</Fact>
        </div>
      </Card>
      <Segmented v-model:value="tab" :options="tabOptions" block class="segments mt-3" />
    </template>

    <Row v-else :gutter="[16, 16]" class="mb-6">
      <Col :lg="6" :sm="12" :xs="24">
        <Card>
          <Statistic :value="card.card_no ?? '—'" title="Số thẻ" />
          <div class="mt-1 text-xs text-muted-foreground">
            {{ card.card_status === 'active' ? `Hạn đến ${formatDate(card.card_expires_at)}` : 'Thẻ đang bị khóa' }}
          </div>
        </Card>
      </Col>
      <Col :lg="6" :sm="12" :xs="24">
        <Card><Statistic :value="card.active_loans" title="Đang mượn" /></Card>
      </Col>
      <Col :lg="6" :sm="12" :xs="24">
        <Card>
          <Statistic :value="card.overdue_loans" :value-style="card.overdue_loans ? danger : undefined" title="Quá hạn" />
        </Card>
      </Col>
      <Col :lg="6" :sm="12" :xs="24">
        <Card>
          <Statistic :value="formatMoney(card.debt)" :value-style="card.debt ? danger : undefined" title="Tiền phạt còn nợ" />
        </Card>
      </Col>
    </Row>

    <Card
      :body-style="compact ? { padding: 0 } : undefined"
      :bordered="!compact"
      :class="{ 'mt-3 !bg-transparent !shadow-none': compact }"
    >
      <Tabs v-model:active-key="tab" :tab-bar-style="compact ? { display: 'none' } : undefined">
        <TabPane key="loans" :tab="`Đang mượn (${active.length})`">
          <Cards v-if="compact" v-slot="{ item }" :items="active" empty="Bạn không mượn cuốn nào." row-key="item_id">
            <BookLine :title="item.title" :tone="item.category_id">
              <div class="font-mono">{{ item.barcode }}</div>
              <div :class="item.overdue ? 'text-destructive' : 'text-foreground'">
                Hạn trả <strong>{{ formatDate(item.due_date) }}</strong>,
                {{ item.overdue ? `trễ ${-daysUntil(item.due_date)} ngày` : `còn ${daysUntil(item.due_date)} ngày` }}
              </div>
            </BookLine>
            <Button v-if="item.can_renew && authStore.can('self:renew')" block class="mt-3" @click="renew(item)">
              <template #icon><RotateCcw class="mr-1 inline size-4" /></template>
              Gia hạn
            </Button>
            <p v-else class="mt-3 text-sm text-muted-foreground">Không gia hạn được: {{ renewHint(item).toLowerCase() }}.</p>
          </Cards>
          <Table v-else :columns="activeColumns" :data-source="active" :locale="{ emptyText: 'Bạn không mượn cuốn nào.' }" :pagination="false" row-key="item_id">
            <template #bodyCell="{ column, record }">
              <template v-if="column.key === 'due'">
                {{ formatDate(record.due_date) }}
                <Tag v-if="record.overdue" class="ml-1" color="error">Quá hạn</Tag>
              </template>
              <template v-else-if="column.key === 'renew'">
                <Button v-if="record.can_renew && authStore.can('self:renew')" size="small" @click="renew(record as MyLoanItem)">Gia hạn</Button>
                <span v-else class="text-xs text-muted-foreground">{{ renewHint(record as MyLoanItem) }}</span>
              </template>
            </template>
          </Table>
        </TabPane>

        <TabPane key="history" tab="Lịch sử">
          <Cards
            v-if="compact"
            v-slot="{ item }"
            :items="history"
            :pagination="history.length > 10 ? { pageSize: 10, size: 'small' } : false"
            empty="Chưa có lịch sử mượn."
            row-key="item_id"
          >
            <BookLine :title="item.title" :tone="item.category_id">
              <div>Mượn {{ formatDate(item.borrowed_at) }}</div>
              <div>
                Trả {{ formatDateTime(item.returned_at) }}<template v-if="item.return_condition">, {{ returnCondition[item.return_condition].toLowerCase() }}</template>
              </div>
            </BookLine>
          </Cards>
          <Table v-else :columns="historyColumns" :data-source="history" :locale="{ emptyText: 'Chưa có lịch sử mượn.' }" row-key="item_id" />
        </TabPane>

        <TabPane v-if="fines" key="fines" tab="Tiền phạt">
          <p class="mb-4 text-sm">
            Bạn bị phạt tổng cộng {{ formatMoney(fines.total_fines) }}, đã nộp {{ formatMoney(fines.total_paid) }},
            <strong>còn nợ {{ formatMoney(fines.debt) }}</strong>. Nộp tiền phạt tại quầy thủ thư.
          </p>
          <Cards v-if="compact" v-slot="{ item }" :items="fines.fines" empty="Bạn chưa bị phạt lần nào." row-key="id">
            <div class="flex items-center gap-3">
              <div class="min-w-0 flex-1">
                <div class="text-base font-semibold">{{ fineReason[item.reason] }}</div>
                <div class="text-sm text-muted-foreground">{{ item.title }}, {{ formatDate(item.created_at) }}</div>
              </div>
              <div class="text-base font-semibold tabular-nums">{{ formatMoney(item.amount) }}</div>
            </div>
          </Cards>
          <Table v-else :columns="fineColumns" :data-source="fines.fines" :locale="{ emptyText: 'Bạn chưa bị phạt lần nào.' }" :pagination="false" row-key="id" />
          <template v-if="fines.payments.length > 0">
            <h3 class="mt-6 mb-3 font-medium">Đã nộp</h3>
            <Cards v-if="compact" v-slot="{ item }" :items="fines.payments" empty="" row-key="id">
              <div class="flex items-center gap-3">
                <div class="min-w-0 flex-1 text-sm text-muted-foreground">
                  <div>{{ formatDateTime(item.created_at) }}</div>
                  <div>{{ item.collected_by }} thu</div>
                </div>
                <div class="text-base font-semibold tabular-nums">{{ formatMoney(item.amount) }}</div>
              </div>
            </Cards>
            <Table v-else :columns="paymentColumns" :data-source="fines.payments" :pagination="false" row-key="id" size="small" />
          </template>
        </TabPane>

        <TabPane v-if="authStore.can('self:reserve')" key="reservations" tab="Đặt giữ">
          <p class="mb-4 text-sm text-muted-foreground">
            Đặt giữ từ trang chi tiết của sách đang hết.
            <RouterLink :to="{ name: 'Search' }">Tra cứu sách</RouterLink>
          </p>
          <Cards v-if="compact" v-slot="{ item }" :items="reservations" empty="Bạn chưa đặt giữ sách nào." row-key="id">
            <BookLine :title="item.title" :tone="item.category_id">
              <div>Đặt ngày {{ formatDate(item.created_at) }}</div>
              <div v-if="item.status === 'waiting'" class="text-foreground">Bạn xếp thứ {{ item.position }}</div>
              <div v-else-if="item.status === 'ready'" class="text-foreground">
                Đến lấy trước hết ngày {{ formatDate(item.expires_at) }}
              </div>
              <template #extra>
                <Tag :color="reservationStatus[item.status].color" class="!mr-0">{{ reservationStatus[item.status].label }}</Tag>
              </template>
            </BookLine>
            <Popconfirm
              v-if="isOpen(item)"
              :description="`Hủy lượt đặt giữ sách “${item.title}”.`"
              ok-text="Hủy đặt giữ"
              title="Hủy đặt giữ?"
              @confirm="cancel(item)"
            >
              <Button block class="mt-3" danger>Hủy đặt giữ</Button>
            </Popconfirm>
          </Cards>
          <Table v-else :columns="reservationColumns" :data-source="reservations" :locale="{ emptyText: 'Bạn chưa đặt giữ sách nào.' }" :pagination="false" row-key="id">
            <template #bodyCell="{ column, record }">
              <template v-if="column.key === 'status'">
                <Tag :color="reservationStatus[record.status as ReservationRow['status']].color">
                  {{ reservationStatus[record.status as ReservationRow['status']].label }}
                </Tag>
              </template>
              <template v-else-if="column.key === 'note'">
                <template v-if="record.status === 'waiting'">Bạn xếp thứ {{ record.position }}</template>
                <template v-else-if="record.status === 'ready'">Đến lấy trước hết ngày {{ formatDate(record.expires_at) }}</template>
              </template>
              <template v-else-if="column.key === 'action'">
                <Popconfirm
                  v-if="isOpen(record as ReservationRow)"
                  :description="`Hủy lượt đặt giữ sách “${record.title}”.`"
                  ok-text="Hủy đặt giữ"
                  title="Hủy đặt giữ?"
                  @confirm="cancel(record as ReservationRow)"
                >
                  <Button danger size="small" type="text">Hủy</Button>
                </Popconfirm>
              </template>
            </template>
          </Table>
        </TabPane>

        <TabPane key="card" tab="Thẻ">
          <Descriptions :column="1" bordered class="max-w-xl" size="small">
            <DescriptionsItem label="Họ tên">{{ card.full_name }}</DescriptionsItem>
            <DescriptionsItem label="Email">{{ card.email }}</DescriptionsItem>
            <DescriptionsItem label="Ngày sinh">{{ formatDate(card.date_of_birth) }}</DescriptionsItem>
            <DescriptionsItem label="Điện thoại">{{ card.phone ?? '—' }}</DescriptionsItem>
            <DescriptionsItem label="Ngày lập thẻ">{{ formatDate(card.card_issued_at) }}</DescriptionsItem>
            <DescriptionsItem label="Hạn thẻ">{{ formatDate(card.card_expires_at) }}</DescriptionsItem>
          </Descriptions>
          <Button class="mt-4" @click="router.push({ name: 'ChangePassword' })">Đổi mật khẩu</Button>
        </TabPane>
      </Tabs>
    </Card>
  </template>

  <Spin v-else class="mt-10 block" tip="Đang tải…" />
</template>

<style scoped>
/* Năm mục vừa một hàng trên điện thoại 360px */
.segments :deep(.ant-segmented-item-label) {
  padding-inline: 4px;
}
</style>

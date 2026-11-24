<script lang="ts" setup>
import type { TableColumnsType } from 'ant-design-vue';

import type { DebtInfo, FineRow, MyLoanItem, PaymentRow, ReaderRow, ReservationRow } from '#/types/models';

import { onMounted, ref } from 'vue';
import { RouterLink, useRouter } from 'vue-router';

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
  Spin,
  Statistic,
  Table,
  TabPane,
  Tabs,
  Tag,
} from 'ant-design-vue';

import { errorMessage, meApi } from '#/api';
import { useAuthStore } from '#/store';
import { fineReason, formatDate, formatDateTime, formatMoney, reservationStatus, returnCondition } from '#/utils/format';

defineOptions({ name: 'MyAccount' });

const router = useRouter();
const authStore = useAuthStore();
const card = ref<null | ReaderRow>(null);
const active = ref<MyLoanItem[]>([]);
const history = ref<MyLoanItem[]>([]);
const fines = ref<DebtInfo | null>(null);
const reservations = ref<ReservationRow[]>([]);
const error = ref('');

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

function renewHint(it: MyLoanItem): string {
  if (it.overdue) return 'Đã quá hạn';
  if (it.others_waiting > 0) return 'Có người đặt giữ';
  return 'Đã gia hạn tối đa';
}

onMounted(load);
</script>

<template>
  <h1 class="font-serif text-3xl font-semibold tracking-tight">Tài khoản của tôi</h1>
  <p class="mt-2 mb-8 text-sm text-muted-foreground">Sách đang mượn, hạn trả, tiền phạt và lượt đặt giữ của bạn.</p>

  <Alert v-if="error" :message="error" class="max-w-xl" show-icon type="error" />

  <template v-else-if="card">
    <Row :gutter="[16, 16]" class="mb-6">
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

    <Card>
      <Tabs>
        <TabPane key="loans" :tab="`Đang mượn (${active.length})`">
          <Table :columns="activeColumns" :data-source="active" :locale="{ emptyText: 'Bạn không mượn cuốn nào.' }" :pagination="false" row-key="item_id">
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
          <Table :columns="historyColumns" :data-source="history" :locale="{ emptyText: 'Chưa có lịch sử mượn.' }" row-key="item_id" />
        </TabPane>

        <TabPane v-if="fines" key="fines" tab="Tiền phạt">
          <p class="mb-4 text-sm">
            Bạn bị phạt tổng cộng {{ formatMoney(fines.total_fines) }}, đã nộp {{ formatMoney(fines.total_paid) }},
            <strong>còn nợ {{ formatMoney(fines.debt) }}</strong>. Nộp tiền phạt tại quầy thủ thư.
          </p>
          <Table :columns="fineColumns" :data-source="fines.fines" :locale="{ emptyText: 'Bạn chưa bị phạt lần nào.' }" :pagination="false" row-key="id" />
          <template v-if="fines.payments.length > 0">
            <h3 class="mt-6 mb-3 font-medium">Đã nộp</h3>
            <Table :columns="paymentColumns" :data-source="fines.payments" :pagination="false" row-key="id" size="small" />
          </template>
        </TabPane>

        <TabPane v-if="authStore.can('self:reserve')" key="reservations" tab="Đặt giữ">
          <p class="mb-4 text-sm text-muted-foreground">
            Đặt giữ từ trang chi tiết của sách đang hết.
            <RouterLink :to="{ name: 'Search' }">Tra cứu sách</RouterLink>
          </p>
          <Table :columns="reservationColumns" :data-source="reservations" :locale="{ emptyText: 'Bạn chưa đặt giữ sách nào.' }" :pagination="false" row-key="id">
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
                  v-if="record.status === 'waiting' || record.status === 'ready'"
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

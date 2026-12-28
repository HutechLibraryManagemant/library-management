<script lang="ts" setup>
import { computed } from 'vue';
import { useRoute } from 'vue-router';

import { Alert, Button, Card, Descriptions, DescriptionsItem } from 'ant-design-vue';

import { formatMoney } from '#/utils/format';

defineOptions({ name: 'PaymentMock' });

// Trang trả tiền giả lập thay cho trang VNPay khi demo (VNPAY_MOCK). Mã QR ở quầy mở trang này;
// bấm nút thì server ký kết quả rồi xử lý như VNPay báo về. Server kiểm chữ ký của đơn.
const route = useRoute();
const amount = computed(() => Number(route.query.vnp_Amount ?? 0) / 100); // VNPay tính theo 1/100 đồng
const query = window.location.search;
</script>

<template>
  <Card class="mx-auto max-w-md" title="Thanh toán phí mượn sách">
    <Alert message="VNPay giả lập để demo, không trừ tiền thật" show-icon type="warning" />
    <p class="mt-6 text-center text-3xl font-semibold">{{ formatMoney(amount) }}</p>
    <Descriptions :column="1" bordered class="mt-6" size="small">
      <DescriptionsItem label="Đơn vị nhận">Thư viện</DescriptionsItem>
      <DescriptionsItem label="Mã giao dịch">{{ route.query.vnp_TxnRef }}</DescriptionsItem>
    </Descriptions>
    <div class="mt-6 flex flex-col gap-3">
      <Button :href="`/api/v1/payments/vnpay/mock${query}&success=1`" block size="large" type="primary">Thanh toán</Button>
      <Button :href="`/api/v1/payments/vnpay/mock${query}`" block size="large">Hủy giao dịch</Button>
    </div>
  </Card>
</template>

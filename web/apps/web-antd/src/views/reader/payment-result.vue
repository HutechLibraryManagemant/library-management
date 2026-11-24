<script lang="ts" setup>
import { computed } from 'vue';
import { RouterLink, useRoute } from 'vue-router';

import { Result } from 'ant-design-vue';

import { formatMoney } from '#/utils/format';

defineOptions({ name: 'PaymentResult' });

// VNPay chuyển trình duyệt của độc giả về đây sau khi trả phí mượn (YC16).
// Server đã kiểm chữ ký và cập nhật phiếu trước khi chuyển; trang chỉ báo kết quả.
const route = useRoute();

const view = computed(() => {
  const amount = Number(route.query.amount ?? 0);
  switch (route.query.status) {
    case 'cancelled':
    case 'expired': {
      return {
        status: 'warning' as const,
        subTitle: 'Nếu tài khoản đã bị trừ tiền, báo thủ thư để được hoàn lại.',
        title: 'Phiếu mượn đã hết hạn hoặc bị hủy trước khi thanh toán xong',
      };
    }
    case 'failed': {
      return {
        status: 'error' as const,
        subTitle: 'Giao dịch chưa hoàn tất. Báo thủ thư để lập lại phiếu mượn.',
        title: 'Thanh toán không thành công',
      };
    }
    case 'paid': {
      return {
        status: 'success' as const,
        subTitle: 'Thủ thư sẽ giao sách cho bạn tại quầy. Hạn trả ghi trên phiếu mượn.',
        title: `Đã thanh toán ${formatMoney(amount)} phí mượn sách`,
      };
    }
    default: {
      return {
        status: 'warning' as const,
        subTitle: 'Báo thủ thư để kiểm tra phiếu mượn trên hệ thống.',
        title: 'Không xác nhận được kết quả thanh toán',
      };
    }
  }
});
</script>

<template>
  <Result v-bind="view" class="mx-auto max-w-xl">
    <template #extra>
      <RouterLink :to="{ name: 'Home' }">Về trang chủ thư viện</RouterLink>
    </template>
  </Result>
</template>

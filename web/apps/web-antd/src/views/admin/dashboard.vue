<script lang="ts" setup>
import type { WorkbenchQuickNavItem } from '@vben/common-ui';

import type { Permission } from '#/types/auth';
import type { DashboardStats } from '#/types/models';

import { computed, onMounted, ref } from 'vue';
import { useRouter } from 'vue-router';

import { Page, WorkbenchHeader, WorkbenchQuickNav } from '@vben/common-ui';
import { preferences } from '@vben/preferences';
import { useAccessStore, useUserStore } from '@vben/stores';

import { BookDown, BookUp, ChartColumn, IdCard, Wallet } from '@lucide/vue';
import { Card, Col, Row, Statistic, Tag } from 'ant-design-vue';

import { adminApi } from '#/api';
import { useAuthStore } from '#/store';
import { formatMoney } from '#/utils/format';

defineOptions({ name: 'AdminDashboard' });

const router = useRouter();
const userStore = useUserStore();
const accessStore = useAccessStore();
const authStore = useAuthStore();
const stats = ref<DashboardStats | null>(null);
const loading = ref(true);

const today = new Intl.DateTimeFormat('vi-VN', { day: 'numeric', month: 'long', weekday: 'long', year: 'numeric' }).format(
  new Date(),
);

// Việc thường làm ở quầy; chỉ hiện việc tài khoản có quyền
const actions: (WorkbenchQuickNavItem & { perm: Permission; to: string })[] = [
  { color: 'var(--cloth-1)', icon: BookUp, perm: 'loan:create', title: 'Cho mượn sách', to: 'AdminBorrow' },
  { color: 'var(--cloth-3)', icon: BookDown, perm: 'loan:return', title: 'Nhận trả sách', to: 'AdminReturn' },
  { color: 'var(--cloth-2)', icon: Wallet, perm: 'fine:collect', title: 'Thu tiền phạt', to: 'AdminPayments' },
  { color: 'var(--cloth-4)', icon: IdCard, perm: 'reader:create', title: 'Lập thẻ độc giả', to: 'AdminCreateCard' },
  { color: 'var(--cloth-5)', icon: ChartColumn, perm: 'report:view', title: 'Báo cáo', to: 'AdminReports' },
];
const myActions = computed(() => actions.filter((a) => authStore.can(a.perm)));
const permissions = computed(() => [...accessStore.accessCodes].sort());

/** Đỏ son cho quá hạn, tiền nợ: token --destructive của Vben (colorDestructive trong preferences.ts) */
const danger = 'hsl(var(--destructive))';

onMounted(async () => {
  try {
    stats.value = await adminApi.dashboard();
  } finally {
    loading.value = false;
  }
});
</script>

<template>
  <Page>
    <WorkbenchHeader :avatar="preferences.app.defaultAvatar">
      <template #title>
        <span class="font-serif">Xin chào, {{ userStore.userInfo?.realName }}</span>
      </template>
      <template #description>
        <span class="first-letter:uppercase">{{ today }}</span>
      </template>
      <template #actions>
        <div class="flex flex-wrap items-center justify-end gap-1">
          <Tag v-for="role in (userStore.userInfo?.desc ?? '').split(', ').filter(Boolean)" :key="role" color="green">
            {{ role }}
          </Tag>
        </div>
      </template>
    </WorkbenchHeader>

    <h2 class="mt-6 mb-3 font-medium">Lưu thông</h2>
    <Row :gutter="[16, 16]">
      <Col :lg="6" :sm="12" :xs="24">
        <Card :loading>
          <Statistic :value="stats?.active_loans ?? 0" title="Đang cho mượn" />
          <div class="mt-1 text-xs text-muted-foreground">Cuốn sách độc giả đang giữ</div>
        </Card>
      </Col>
      <Col :lg="6" :sm="12" :xs="24">
        <Card :loading>
          <Statistic
            :value="stats?.overdue_loans ?? 0"
            :value-style="stats?.overdue_loans ? { color: danger } : undefined"
            title="Quá hạn chưa trả"
          />
          <div class="mt-1 text-xs text-muted-foreground">Cần nhắc độc giả trả sách</div>
        </Card>
      </Col>
      <Col :lg="6" :sm="12" :xs="24">
        <Card :loading>
          <Statistic :value="stats?.waiting_reservations ?? 0" title="Đang chờ đặt giữ" />
          <div class="mt-1 text-xs text-muted-foreground">Lượt chờ sách về</div>
        </Card>
      </Col>
      <Col :lg="6" :sm="12" :xs="24">
        <Card :loading>
          <Statistic :value="stats?.ready_holds ?? 0" title="Đang giữ cho người đặt" />
          <div class="mt-1 text-xs text-muted-foreground">Sách đã về, chờ độc giả đến lấy</div>
        </Card>
      </Col>
    </Row>

    <h2 class="mt-6 mb-3 font-medium">Kho sách và độc giả</h2>
    <Row :gutter="[16, 16]">
      <Col :lg="6" :sm="12" :xs="24">
        <Card :loading>
          <Statistic :value="stats?.titles ?? 0" title="Đầu sách" />
          <div class="mt-1 text-xs text-muted-foreground">
            {{ stats?.copies ?? 0 }} cuốn, {{ stats?.available ?? 0 }} cuốn trên kệ
          </div>
        </Card>
      </Col>
      <Col :lg="6" :sm="12" :xs="24">
        <Card :loading>
          <Statistic :value="stats?.readers ?? 0" title="Độc giả" />
        </Card>
      </Col>
      <Col :lg="6" :sm="12" :xs="24">
        <Card :loading>
          <Statistic
            :value="formatMoney(stats?.total_debt ?? 0)"
            :value-style="stats?.total_debt ? { color: danger } : undefined"
            title="Tiền phạt chưa thu"
          />
        </Card>
      </Col>
    </Row>

    <div v-if="myActions.length" class="mt-6">
      <WorkbenchQuickNav :items="myActions" title="Việc ở quầy" @click="(item: any) => router.push({ name: item.to })" />
    </div>

    <Card class="mt-6" title="Quyền của tài khoản này">
      <p class="mb-3 text-sm text-muted-foreground">
        Menu bên trái chỉ hiện mục ứng với các mã quyền dưới đây.
      </p>
      <div class="flex flex-wrap gap-1.5">
        <Tag v-for="code in permissions" :key="code" class="font-mono">{{ code }}</Tag>
      </div>
    </Card>
  </Page>
</template>

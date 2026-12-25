<script lang="ts" setup>
import type { VxeTableGridOptions } from '#/adapter/vxe-table';
import type { RoleRow, StaffRow } from '#/types/models';

import { computed, h, onMounted, ref } from 'vue';

import { Page, useVbenModal } from '@vben/common-ui';
import { useUserStore } from '@vben/stores';

import { Plus } from '@lucide/vue';
import { createReusableTemplate } from '@vueuse/core';
import { Alert, Avatar, Button, CheckboxGroup, Empty, message, Popconfirm, Tag } from 'ant-design-vue';

import { useVbenForm, z } from '#/adapter/form';
import { useVbenVxeGrid } from '#/adapter/vxe-table';
import { adminApi, errorMessage } from '#/api';
import CardList from '#/components/card-list.vue';
import TopAction from '#/components/top-action.vue';
import { useCompact } from '#/composables/use-compact';
import { useAuthStore } from '#/store';
import { roleLabel } from '#/utils/format';

defineOptions({ name: 'AdminStaff' });

// YC11: tài khoản nhân viên; gán vai trò cần thêm role:manage (YC15).
const authStore = useAuthStore();
const userStore = useUserStore();
const canManageRoles = authStore.can('role:manage');
const roles = ref<RoleRow[]>([]);

const staffRoles = computed(() => roles.value.filter((r) => r.code !== 'reader'));
/** Lựa chọn vai trò: tên + mã */
const roleOptions = computed(() =>
  staffRoles.value.map((r) => ({
    label: h('span', [r.name, ' ', h('span', { class: 'font-mono text-xs text-muted-foreground' }, r.code)]),
    value: r.id,
  })),
);

const isMe = (s: StaffRow) => String(s.id) === userStore.userInfo?.userId;
const roleName = (code: string) => roleLabel[code] ?? roles.value.find((r) => r.code === code)?.name ?? code;

// ---------- Bảng nhân viên (màn hình hẹp: mỗi người một thẻ) ----------
const compact = useCompact();
const [DefineStaffActions, StaffActions] = createReusableTemplate<{ row: StaffRow }>();
const actionButton = computed(() => (compact.value ? { class: 'flex-1' } : ({ size: 'small', type: 'link' } as const)));
const list = ref<{ reload: () => Promise<void> }>();

async function queryStaff() {
  const rows = await adminApi.staff();
  return { items: rows, total: rows.length };
}

async function refresh() {
  await (compact.value ? list.value?.reload() : gridApi.reload());
}

/** "Phan Thị Thủy" → "PT" */
function initials(name: string) {
  const words = name.trim().split(/\s+/);
  return `${words[0]?.[0] ?? ''}${words.length > 1 ? words.at(-1)?.[0] : ''}`.toUpperCase();
}

const gridOptions: VxeTableGridOptions<StaffRow> = {
  columns: [
    { align: 'left', field: 'full_name', minWidth: 240, slots: { default: 'staff' }, title: 'Nhân viên' },
    { align: 'left', field: 'roles', minWidth: 200, slots: { default: 'roles' }, title: 'Vai trò' },
    { field: 'is_active', slots: { default: 'status' }, title: 'Trạng thái', width: 200 },
    { align: 'right', fixed: 'right', slots: { default: 'action' }, title: 'Thao tác', width: 300 },
  ],
  // API trả cả danh sách, không phân trang
  pagerConfig: { enabled: false },
  proxyConfig: {
    ajax: {
      query: queryStaff,
    },
  },
  // Hàng hai dòng (tên + email) cần cao hơn mặc định
  cellConfig: { height: 56 },
  rowConfig: { keyField: 'id' },
  toolbarConfig: { refresh: true },
};

const [Grid, gridApi] = useVbenVxeGrid<StaffRow>({ gridOptions });

// ---------- Mật khẩu tạm (chỉ hiện một lần) ----------
const secret = ref<null | { name: string; password: string }>(null);

const [SecretModal, secretModalApi] = useVbenModal({
  closeOnClickModal: false,
  confirmText: 'Đã ghi lại',
  description: 'Chỉ hiện một lần. Gửi cho nhân viên; họ phải đổi ở lần đăng nhập đầu.',
  fullscreenButton: false,
  onConfirm: (): void => {
    void secretModalApi.close();
  },
  showCancelButton: false,
});

function showSecret(name: string, password: string) {
  secret.value = { name, password };
  secretModalApi.setState({ title: `Mật khẩu tạm của ${name}` }).open();
}

// ---------- Thêm nhân viên ----------
const createError = ref('');

const [CreateForm, createFormApi] = useVbenForm({
  commonConfig: { componentProps: { class: 'w-full' } },
  layout: 'vertical',
  schema: [
    {
      component: 'Input',
      componentProps: { autocomplete: 'off' },
      defaultValue: '',
      fieldName: 'full_name',
      label: 'Họ tên',
      rules: 'required',
    },
    {
      component: 'Input',
      componentProps: { autocomplete: 'off', type: 'email' },
      defaultValue: '',
      fieldName: 'email',
      label: 'Email',
      rules: z.email({ message: 'Email không hợp lệ' }),
    },
    {
      component: 'CheckboxGroup',
      componentProps: () => ({ class: 'flex flex-col gap-2', options: roleOptions.value }),
      defaultValue: [],
      fieldName: 'role_ids',
      // Gán vai trò cần role:manage; không chọn thì server cho là Thủ thư
      hide: !canManageRoles,
      label: 'Vai trò',
    },
  ],
  showDefaultActions: false,
});

const [CreateModal, createModalApi] = useVbenModal({
  confirmText: 'Tạo tài khoản',
  description: 'Không chọn vai trò thì tài khoản là Thủ thư.',
  fullscreenButton: false,
  onConfirm: createStaff,
  onOpenChange: (open) => {
    if (open) createError.value = '';
  },
  title: 'Thêm nhân viên',
});

async function createStaff() {
  const { valid } = await createFormApi.validate();
  if (!valid) return;
  const values = await createFormApi.getValues();
  createError.value = '';
  createModalApi.lock();
  try {
    const res = await adminApi.createStaff({
      email: values.email,
      full_name: values.full_name,
      role_ids: values.role_ids ?? [],
    });
    await createModalApi.close();
    showSecret(res.staff.full_name, res.temp_password);
    await refresh();
  } catch (error) {
    createError.value = errorMessage(error);
  } finally {
    createModalApi.unlock();
  }
}

// ---------- Gán vai trò ----------
const rolesTarget = ref<null | StaffRow>(null);
const rolesSelected = ref<number[]>([]);

const [RolesModal, rolesModalApi] = useVbenModal({
  confirmText: 'Lưu',
  description: 'Quyền của tài khoản là hợp quyền của mọi vai trò được chọn (QĐ7).',
  fullscreenButton: false,
  onConfirm: saveRoles,
});

function openRoles(s: StaffRow) {
  rolesTarget.value = s;
  rolesSelected.value = [...s.role_ids];
  rolesModalApi.setState({ title: `Vai trò của ${s.full_name}` }).open();
}

async function saveRoles() {
  const target = rolesTarget.value;
  if (!target || rolesSelected.value.length === 0) return;
  rolesModalApi.lock();
  try {
    await adminApi.assignRoles(target.id, rolesSelected.value);
    message.success(`Đã cập nhật vai trò của ${target.full_name}`);
    await rolesModalApi.close();
    await refresh();
    // Quyền của chính mình có thể vừa đổi
    if (isMe(target)) await authStore.fetchUserInfo();
  } finally {
    rolesModalApi.unlock();
  }
}

// ---------- Đặt lại mật khẩu, khóa/mở ----------
async function resetPassword(s: StaffRow) {
  const res = await adminApi.updateStaff(s.id, { reset_password: true });
  showSecret(s.full_name, res.temp_password ?? '');
  await refresh();
}

async function setActive(s: StaffRow, active: boolean) {
  await adminApi.updateStaff(s.id, { is_active: active });
  message.success(active ? `Đã mở khóa ${s.full_name}` : `Đã khóa ${s.full_name}`);
  await refresh();
}

onMounted(async () => {
  if (canManageRoles) roles.value = await adminApi.roles();
});
</script>

<template>
  <!-- Nút thao tác: dùng cho cả hàng của bảng lẫn thẻ trên màn hình hẹp -->
  <DefineStaffActions v-slot="{ row }">
    <Button v-if="canManageRoles" v-bind="actionButton" @click="openRoles(row)">Vai trò</Button>
    <Popconfirm
      :description="`Tạo mật khẩu tạm mới cho ${row.full_name}; mật khẩu cũ hết hiệu lực.`"
      ok-text="Đặt lại"
      title="Đặt lại mật khẩu?"
      @confirm="resetPassword(row)"
    >
      <Button v-bind="actionButton">{{ compact ? 'Mật khẩu' : 'Đặt lại mật khẩu' }}</Button>
    </Popconfirm>
    <Popconfirm
      v-if="!isMe(row)"
      :description="
        row.is_active
          ? `${row.full_name} sẽ bị đăng xuất và không đăng nhập được.`
          : `${row.full_name} đăng nhập lại được.`
      "
      :ok-text="row.is_active ? 'Khóa' : 'Mở khóa'"
      :title="row.is_active ? 'Khóa tài khoản?' : 'Mở khóa tài khoản?'"
      @confirm="setActive(row, !row.is_active)"
    >
      <Button :danger="row.is_active" v-bind="actionButton">
        {{ row.is_active ? 'Khóa' : 'Mở khóa' }}
      </Button>
    </Popconfirm>
  </DefineStaffActions>

  <Page :auto-content-height="!compact">
    <template v-if="compact">
      <TopAction>
        <Button type="primary" @click="createModalApi.open()">
          <template #icon><Plus class="mr-1 inline size-4" /></template>
          Thêm
        </Button>
      </TopAction>
      <CardList ref="list" :query="queryStaff" empty="Chưa có nhân viên.">
        <template #default="{ item }">
          <div class="flex items-center gap-3">
            <Avatar :size="44" :style="{ background: `var(--cloth-${(item.id % 8) + 1})` }" class="shrink-0">
              {{ initials(item.full_name) }}
            </Avatar>
            <div class="min-w-0 flex-1">
              <div class="text-base font-semibold">{{ item.full_name }}{{ isMe(item) ? ' (bạn)' : '' }}</div>
              <div class="truncate text-sm text-muted-foreground">{{ item.email }}</div>
            </div>
            <Tag :color="item.is_active ? 'success' : 'error'" class="!mr-0">
              {{ item.is_active ? 'Hoạt động' : 'Đã khóa' }}
            </Tag>
          </div>
          <div class="mt-3 flex items-start justify-between gap-3">
            <span class="text-muted-foreground">Vai trò</span>
            <div class="flex flex-wrap justify-end gap-1.5">
              <Tag v-for="r in item.roles" :key="r" class="!mr-0">{{ roleName(r) }}</Tag>
              <Tag v-if="item.must_change_password" class="!mr-0" color="warning">Mật khẩu tạm</Tag>
            </div>
          </div>
          <div class="mt-3 flex gap-2 border-t border-border pt-3"><StaffActions :row="item" /></div>
        </template>
      </CardList>
    </template>

    <Grid
      v-else
      table-title="Nhân viên"
      table-title-help="Tài khoản thủ thư và quản trị viên. Tài khoản mới dùng mật khẩu tạm, phải đổi ở lần đăng nhập đầu."
    >
      <template #toolbar-tools>
        <Button type="primary" @click="createModalApi.open()">
          <template #icon><Plus class="mr-1 inline size-4" /></template>
          Thêm nhân viên
        </Button>
      </template>

      <template #staff="{ row }">
        <div class="font-medium">
          {{ row.full_name }}<span v-if="isMe(row)" class="font-normal text-muted-foreground"> (bạn)</span>
        </div>
        <div class="text-xs text-muted-foreground">{{ row.email }}</div>
      </template>

      <template #roles="{ row }">
        <Tag v-for="r in row.roles" :key="r">{{ roleName(r) }}</Tag>
      </template>

      <template #status="{ row }">
        <Tag :color="row.is_active ? 'success' : 'error'">{{ row.is_active ? 'Hoạt động' : 'Đã khóa' }}</Tag>
        <Tag v-if="row.must_change_password" color="warning">Mật khẩu tạm</Tag>
      </template>

      <template #action="{ row }"><StaffActions :row="row" /></template>

      <template #empty>
        <Empty :image="Empty.PRESENTED_IMAGE_SIMPLE" description="Chưa có nhân viên." />
      </template>
    </Grid>

    <CreateModal>
      <CreateForm />
      <Alert v-if="createError" :message="createError" show-icon type="error" />
    </CreateModal>

    <RolesModal :confirm-disabled="rolesSelected.length === 0">
      <CheckboxGroup v-model:value="rolesSelected" :options="roleOptions" class="flex flex-col gap-2" />
    </RolesModal>

    <SecretModal>
      <div class="rounded-md bg-muted p-4 text-center font-mono text-lg font-semibold">{{ secret?.password }}</div>
    </SecretModal>
  </Page>
</template>

<script lang="ts" setup>
import type { CreatedReader } from '#/types/models';

import { ref } from 'vue';
import { useRouter } from 'vue-router';

import { Page } from '@vben/common-ui';

import { Printer } from '@lucide/vue';
import { Alert, Button, Card, Descriptions, DescriptionsItem } from 'ant-design-vue';

import { useVbenForm, z } from '#/adapter/form';
import { adminApi, errorMessage } from '#/api';
import ActionBar from '#/components/action-bar.vue';
import { useCompact } from '#/composables/use-compact';
import { useAuthStore } from '#/store';
import { formatDate } from '#/utils/format';

defineOptions({ name: 'AdminCreateCard' });

// YC02: lập thẻ = tạo tài khoản (vai trò reader) + hồ sơ độc giả + thẻ; tuổi theo QĐ1.
const router = useRouter();
const authStore = useAuthStore();
const created = ref<CreatedReader | null>(null);
const error = ref('');
const saving = ref(false);
const compact = useCompact();

const [Form, formApi] = useVbenForm({
  commonConfig: { componentProps: { class: 'w-full' } },
  layout: 'vertical',
  schema: [
    {
      component: 'Input',
      componentProps: { maxlength: 100 },
      fieldName: 'full_name',
      formItemClass: 'sm:col-span-2',
      label: 'Họ tên',
      rules: 'required',
    },
    {
      component: 'Input',
      componentProps: { autocomplete: 'off', type: 'email' },
      description: 'Độc giả đăng nhập bằng email này.',
      fieldName: 'email',
      formItemClass: 'sm:col-span-2',
      label: 'Email',
      rules: z
        .string({ message: 'Vui lòng nhập Email' })
        .min(1, { message: 'Vui lòng nhập Email' })
        .email({ message: 'Email không hợp lệ' }),
    },
    {
      component: 'DatePicker',
      componentProps: { format: 'DD/MM/YYYY', placeholder: 'Chọn ngày sinh', valueFormat: 'YYYY-MM-DD' },
      fieldName: 'date_of_birth',
      label: 'Ngày sinh',
      rules: 'selectRequired',
    },
    {
      component: 'Select',
      componentProps: {
        allowClear: true,
        options: [
          { label: 'Nam', value: 'Nam' },
          { label: 'Nữ', value: 'Nữ' },
          { label: 'Khác', value: 'Khác' },
        ],
        placeholder: 'Không ghi',
      },
      fieldName: 'gender',
      label: 'Giới tính',
    },
    {
      component: 'Input',
      componentProps: { maxlength: 15 },
      fieldName: 'phone',
      label: 'Số điện thoại',
    },
    {
      component: 'Input',
      componentProps: { maxlength: 255 },
      fieldName: 'address',
      label: 'Địa chỉ',
    },
  ],
  showDefaultActions: false,
  wrapperClass: 'grid-cols-1 sm:grid-cols-2',
});

async function submit() {
  const { valid } = await formApi.validate();
  if (!valid) return;
  const v = await formApi.getValues();
  error.value = '';
  saving.value = true;
  try {
    created.value = await adminApi.createReader({
      address: v.address?.trim() || null,
      date_of_birth: v.date_of_birth,
      email: v.email,
      full_name: v.full_name,
      gender: v.gender ?? null,
      phone: v.phone?.trim() || null,
    });
  } catch (error_) {
    error.value = errorMessage(error_);
  } finally {
    saving.value = false;
  }
}

function again() {
  error.value = '';
  created.value = null;
}

function print() {
  window.print();
}

function toReaders() {
  router.push({ name: 'AdminReaders' });
}
</script>

<template>
  <Page
    description="Thẻ có hạn theo quy định QĐ1; độc giả đăng nhập bằng email và mật khẩu tạm in trên phiếu."
    title="Lập thẻ độc giả"
  >
    <Card v-if="created" :title="`Thẻ thư viện ${created.reader.card_no}`" class="max-w-md">
      <p class="mb-4 text-muted-foreground">{{ created.reader.full_name }}, {{ created.reader.email }}</p>
      <Descriptions :column="1" bordered size="small">
        <DescriptionsItem label="Ngày sinh">{{ formatDate(created.reader.date_of_birth) }}</DescriptionsItem>
        <DescriptionsItem label="Ngày lập">{{ formatDate(created.reader.card_issued_at) }}</DescriptionsItem>
        <DescriptionsItem label="Hạn thẻ">{{ formatDate(created.reader.card_expires_at) }}</DescriptionsItem>
        <DescriptionsItem label="Mật khẩu tạm">
          <span class="font-mono font-semibold">{{ created.temp_password }}</span>
        </DescriptionsItem>
      </Descriptions>
      <p class="mt-3 text-xs text-muted-foreground">
        Mật khẩu tạm chỉ hiện một lần. Độc giả phải đổi mật khẩu ở lần đăng nhập đầu.
      </p>
      <div class="mt-4 flex flex-wrap gap-2 print:hidden">
        <Button @click="print">
          <template #icon><Printer class="mr-1 inline size-4" /></template>
          In thẻ
        </Button>
        <Button type="primary" @click="again">Lập thẻ khác</Button>
        <Button v-if="authStore.can('reader:read')" type="link" @click="toReaders">Danh sách độc giả</Button>
      </div>
    </Card>

    <Card v-else class="max-w-xl">
      <Form />
      <Alert v-if="error" :message="error" class="mb-4" show-icon type="error" />
      <ActionBar class="flex gap-2">
        <Button :loading="saving" type="primary" @click="submit">
          {{ saving ? 'Đang lập thẻ…' : 'Lập thẻ' }}
        </Button>
        <Button v-if="!compact && authStore.can('reader:read')" type="text" @click="toReaders">Hủy</Button>
      </ActionBar>
    </Card>
  </Page>
</template>

<script lang="ts" setup>
import type { VbenFormSchema } from '#/adapter/form';
import type { SettingItem } from '#/types/models';

import { onMounted, ref, watch } from 'vue';

import { Page } from '@vben/common-ui';

import { Alert, Button, Card, message } from 'ant-design-vue';

import { useVbenForm } from '#/adapter/form';
import { adminApi, errorMessage } from '#/api';
import ActionBar from '#/components/action-bar.vue';
import { useCompact } from '#/composables/use-compact';
import { useAuthStore } from '#/store';
import { formatThousands, parseThousands } from '#/utils/format';

defineOptions({ name: 'AdminSettings' });

// YC10: thủ thư xem được quy định; chỉ tài khoản có setting:update mới sửa (QĐ6).
const authStore = useAuthStore();
const canUpdate = authStore.can('setting:update');
const items = ref<SettingItem[]>([]);
const saveError = ref('');
const loading = ref(true);
const saving = ref(false);
const compact = useCompact();

/** Màn hình hẹp chia quy định theo nhóm, nhãn ngắn bên trái và số bên phải */
const groups: Record<string, Record<string, string>> = {
  'Mượn sách (QĐ3)': {
    max_loans: 'Số cuốn mượn cùng lúc',
    loan_days: 'Số ngày mượn',
    max_renewals: 'Số lần gia hạn',
    renew_days: 'Số ngày mỗi lần gia hạn',
  },
  'Phí và tiền phạt (QĐ4, QĐ9)': { borrow_fee: 'Phí mượn mỗi cuốn (đồng)', fine_per_day: 'Phạt trễ mỗi ngày (đồng)' },
  'Độc giả và thẻ (QĐ1)': { reader_min_age: 'Tuổi tối thiểu', reader_max_age: 'Tuổi tối đa', card_valid_months: 'Hạn thẻ (tháng)' },
  'Kho sách và đặt giữ (QĐ2, QĐ8)': {
    max_book_age_years: 'Tuổi sách tối đa (năm)',
    hold_days: 'Số ngày giữ sách',
    max_reservations: 'Số lượt đặt tối đa',
  },
};

/** Ô nhập số hiện kiểu Việt Nam (15.000) */
const [Form, formApi] = useVbenForm({
  commonConfig: { disabled: !canUpdate },
  layout: 'vertical',
  schema: [],
  showDefaultActions: false,
  wrapperClass: 'grid-cols-1 sm:grid-cols-2',
});

/** Mỗi quy định một ô số: nhãn là mô tả, dưới ô là mã quy định */
function toSchema(list: SettingItem[]): VbenFormSchema[] {
  return list.map((s) => ({
    component: 'InputNumber',
    componentProps: {
      class: compact.value ? '[&_input]:!text-right' : '',
      formatter: formatThousands,
      min: 0,
      parser: parseThousands,
      precision: 0,
    },
    defaultValue: s.value,
    description: s.key,
    fieldName: s.key,
    label: s.description,
    rules: 'required',
  }));
}

/** Các ô như trên, xếp theo nhóm có tiêu đề */
function toGroupedSchema(list: SettingItem[]): VbenFormSchema[] {
  const fields = new Map(toSchema(list).map((f) => [f.fieldName, f]));
  return Object.entries(groups).flatMap(([title, labels]) => [
    {
      component: 'Divider',
      componentProps: { orientation: 'left', orientationMargin: 0 },
      fieldName: title,
      formItemClass: 'col-span-full',
      hideLabel: true,
      renderComponentContent: () => ({ default: () => title }),
    },
    ...Object.entries(labels).flatMap(([key, label]) => {
      const field = fields.get(key);
      return field ? [{ ...field, description: undefined, label }] : [];
    }),
  ]);
}

function applyLayout() {
  formApi.setState({
    commonConfig: { disabled: !canUpdate, labelClass: compact.value ? 'justify-start' : '', labelWidth: 200 },
    layout: compact.value ? 'horizontal' : 'vertical',
    schema: compact.value ? toGroupedSchema(items.value) : toSchema(items.value),
  });
}
watch(compact, applyLayout);

function apply(list: SettingItem[]) {
  items.value = list;
  applyLayout();
  if (formApi.isMounted) {
    void formApi.setValues(Object.fromEntries(list.map((s) => [s.key, s.value])));
  }
}

async function save() {
  const { valid } = await formApi.validate();
  if (!valid) return;
  const values = (await formApi.getValues()) as Record<string, number>;
  const changed = Object.fromEntries(
    items.value.filter((s) => values[s.key] !== s.value).map((s) => [s.key, values[s.key] ?? s.value] as const),
  );
  if (Object.keys(changed).length === 0) {
    message.info('Không có thay đổi');
    return;
  }
  saveError.value = '';
  saving.value = true;
  try {
    apply(await adminApi.saveSettings(changed));
    message.success('Đã lưu quy định');
  } catch (error) {
    saveError.value = errorMessage(error);
  } finally {
    saving.value = false;
  }
}

onMounted(async () => {
  try {
    apply(await adminApi.settings());
  } finally {
    loading.value = false;
  }
});
</script>

<template>
  <Page
    description="Các giá trị dùng cho QĐ1–QĐ4 và đặt giữ; thay đổi có hiệu lực ngay cho nghiệp vụ tiếp theo."
    title="Quy định"
  >
    <Card :loading="loading" class="max-w-3xl">
      <Form v-if="items.length" />
      <Alert v-if="saveError" :message="saveError" class="mb-4" show-icon type="error" />
      <ActionBar v-if="canUpdate">
        <Button :disabled="!items.length" :loading="saving" type="primary" @click="save">Lưu quy định</Button>
      </ActionBar>
      <p v-else class="text-muted-foreground">Bạn chỉ có quyền xem quy định.</p>
    </Card>
  </Page>
</template>

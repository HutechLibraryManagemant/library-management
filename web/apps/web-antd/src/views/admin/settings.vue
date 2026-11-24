<script lang="ts" setup>
import type { VbenFormSchema } from '#/adapter/form';
import type { SettingItem } from '#/types/models';

import { onMounted, ref } from 'vue';

import { Page } from '@vben/common-ui';

import { Alert, Button, Card, message } from 'ant-design-vue';

import { useVbenForm } from '#/adapter/form';
import { adminApi, errorMessage } from '#/api';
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
    componentProps: { formatter: formatThousands, min: 0, parser: parseThousands, precision: 0 },
    defaultValue: s.value,
    description: s.key,
    fieldName: s.key,
    label: s.description,
    rules: 'required',
  }));
}

function apply(list: SettingItem[]) {
  items.value = list;
  formApi.setState({ schema: toSchema(list) });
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
      <Button v-if="canUpdate" :disabled="!items.length" :loading="saving" type="primary" @click="save">
        Lưu quy định
      </Button>
      <p v-else class="text-muted-foreground">Bạn chỉ có quyền xem quy định.</p>
    </Card>
  </Page>
</template>

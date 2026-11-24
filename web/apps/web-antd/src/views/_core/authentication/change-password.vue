<script lang="ts" setup>
import { computed, ref } from 'vue';
import { useRouter } from 'vue-router';

import { useUserStore } from '@vben/stores';

import { Alert, Button, message } from 'ant-design-vue';

import { useVbenForm, z } from '#/adapter/form';
import { changePasswordApi, errorMessage } from '#/api';
import { useAuthStore } from '#/store';

defineOptions({ name: 'ChangePassword' });

const router = useRouter();
const userStore = useUserStore();
const authStore = useAuthStore();
const forced = computed(() => Boolean(userStore.userInfo?.mustChangePassword));
const saving = ref(false);

const [Form, formApi] = useVbenForm({
  commonConfig: { componentProps: { class: 'w-full' } },
  layout: 'vertical',
  schema: [
    {
      component: 'InputPassword',
      componentProps: { autocomplete: 'current-password' },
      fieldName: 'old',
      label: 'Mật khẩu hiện tại',
      rules: 'required',
    },
    {
      component: 'InputPassword',
      componentProps: { autocomplete: 'new-password' },
      fieldName: 'new',
      label: 'Mật khẩu mới',
      rules: z.string().min(8, { message: 'Mật khẩu mới có ít nhất 8 ký tự' }),
    },
    {
      component: 'InputPassword',
      componentProps: { autocomplete: 'new-password' },
      dependencies: {
        rules: (values) =>
          z
            .string()
            .min(1, { message: 'Nhập lại mật khẩu mới' })
            .refine((v) => v === values.new, { message: 'Hai lần nhập không khớp' }),
        triggerFields: ['new'],
      },
      fieldName: 'confirm',
      label: 'Nhập lại mật khẩu mới',
    },
  ],
  showDefaultActions: false,
});

async function submit() {
  const { valid } = await formApi.validate();
  if (!valid) return;
  const values = await formApi.getValues();
  saving.value = true;
  try {
    await changePasswordApi(values.old, values.new);
    const userInfo = await authStore.fetchUserInfo();
    message.success('Đã đổi mật khẩu');
    await router.replace(userInfo.homePath);
  } catch (error) {
    message.error(errorMessage(error));
  } finally {
    saving.value = false;
  }
}
</script>

<template>
  <div>
    <h1 class="mb-2 font-serif text-3xl font-semibold tracking-tight">Đổi mật khẩu</h1>
    <Alert
      v-if="forced"
      class="mb-6"
      message="Bạn đang dùng mật khẩu tạm do thư viện cấp. Đặt mật khẩu mới để tiếp tục."
      show-icon
      type="info"
    />
    <p v-else class="mb-6 text-sm text-muted-foreground">Mật khẩu mới có ít nhất 8 ký tự.</p>
    <Form />
    <Button :loading="saving" block class="mt-2" size="large" type="primary" @click="submit">Đổi mật khẩu</Button>
    <Button v-if="!forced" block class="mt-2" type="link" @click="router.back()">Quay lại</Button>
  </div>
</template>

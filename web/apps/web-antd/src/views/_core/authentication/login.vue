<script lang="ts" setup>
import type { VbenFormSchema } from '@vben/common-ui';

import { AuthenticationLogin, z } from '@vben/common-ui';

import { message } from 'ant-design-vue';

import { errorMessage } from '#/api';
import { useAuthStore } from '#/store';

defineOptions({ name: 'Login' });

const authStore = useAuthStore();

const formSchema: VbenFormSchema[] = [
  {
    component: 'VbenInput',
    componentProps: { autocomplete: 'username', placeholder: 'ten@thuvien.local', type: 'email' },
    fieldName: 'email',
    label: 'Email',
    rules: z.string().min(1, { message: 'Nhập email' }).email({ message: 'Email không hợp lệ' }),
  },
  {
    component: 'VbenInputPassword',
    componentProps: { autocomplete: 'current-password', placeholder: 'Mật khẩu' },
    fieldName: 'password',
    label: 'Mật khẩu',
    rules: z.string().min(1, { message: 'Nhập mật khẩu' }),
  },
];

async function onSubmit(values: Record<string, any>) {
  try {
    await authStore.authLogin({ email: values.email, password: values.password });
  } catch (error) {
    message.error(errorMessage(error));
  }
}
</script>

<template>
  <AuthenticationLogin
    :form-schema="formSchema"
    :loading="authStore.loginLoading"
    :show-code-login="false"
    :show-forget-password="false"
    :show-qrcode-login="false"
    :show-register="false"
    :show-remember-me="false"
    :show-third-party-login="false"
    sub-title="Dùng email và mật khẩu thư viện cấp cho bạn. Chưa có tài khoản? Đến quầy thủ thư để làm thẻ độc giả."
    submit-button-text="Đăng nhập"
    title="Đăng nhập"
    @submit="onSubmit"
  />
</template>

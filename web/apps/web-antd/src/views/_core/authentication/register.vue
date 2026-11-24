<script lang="ts" setup>
import type { VbenFormSchema } from '@vben/common-ui';

import type { LibraryInfo } from '#/types/models';

import { computed, onMounted, ref } from 'vue';

import { AuthenticationRegister, z } from '@vben/common-ui';

import { message } from 'ant-design-vue';

import { errorMessage, publicApi } from '#/api';
import { useAuthStore } from '#/store';

defineOptions({ name: 'Register' });

// YC17: độc giả tự đăng ký, thẻ cấp ngay; tuổi kiểm theo QĐ1 ở server.
const authStore = useAuthStore();
const rules = ref<LibraryInfo['rules']>();

onMounted(async () => {
  rules.value = (await publicApi.library()).rules;
});

const subTitle = computed(() =>
  rules.value
    ? `Dành cho độc giả từ ${rules.value.reader_min_age} đến ${rules.value.reader_max_age} tuổi. Đăng ký xong bạn có thẻ thư viện ngay, hạn ${rules.value.card_valid_months} tháng.`
    : 'Đăng ký xong bạn có thẻ thư viện ngay.',
);

const formSchema: VbenFormSchema[] = [
  {
    component: 'VbenInput',
    componentProps: { autocomplete: 'name', maxlength: 100, placeholder: 'Họ và tên' },
    fieldName: 'full_name',
    label: 'Họ tên',
    rules: z.string().trim().min(1, { message: 'Nhập họ tên' }),
  },
  {
    component: 'VbenInput',
    componentProps: { autocomplete: 'email', placeholder: 'Email, dùng để đăng nhập', type: 'email' },
    fieldName: 'email',
    label: 'Email',
    rules: z.string().min(1, { message: 'Nhập email' }).email({ message: 'Email không hợp lệ' }),
  },
  {
    component: 'DatePicker',
    componentProps: {
      class: 'w-full',
      format: 'DD/MM/YYYY',
      placeholder: 'Ngày sinh',
      size: 'large',
      valueFormat: 'YYYY-MM-DD',
    },
    fieldName: 'date_of_birth',
    label: 'Ngày sinh',
    rules: z.string({ message: 'Chọn ngày sinh' }).min(1, { message: 'Chọn ngày sinh' }),
  },
  {
    component: 'VbenInput',
    componentProps: { autocomplete: 'tel', maxlength: 15, placeholder: 'Số điện thoại (không bắt buộc)', type: 'tel' },
    fieldName: 'phone',
    label: 'Số điện thoại',
  },
  {
    component: 'VbenInputPassword',
    componentProps: { autocomplete: 'new-password', placeholder: 'Mật khẩu, ít nhất 8 ký tự' },
    fieldName: 'password',
    label: 'Mật khẩu',
    rules: z.string().min(8, { message: 'Mật khẩu có ít nhất 8 ký tự' }),
  },
  {
    component: 'VbenInputPassword',
    componentProps: { autocomplete: 'new-password', placeholder: 'Nhập lại mật khẩu' },
    dependencies: {
      rules: (values) =>
        z
          .string({ message: 'Nhập lại mật khẩu' })
          .min(1, { message: 'Nhập lại mật khẩu' })
          .refine((v) => v === values.password, { message: 'Hai lần nhập không khớp' }),
      triggerFields: ['password'],
    },
    fieldName: 'confirm',
    label: 'Nhập lại mật khẩu',
  },
];

async function onSubmit(v: Record<string, any>) {
  try {
    await authStore.authRegister({
      address: null,
      date_of_birth: v.date_of_birth,
      email: v.email,
      full_name: v.full_name.trim(),
      gender: null,
      password: v.password,
      phone: v.phone?.trim() || null,
    });
  } catch (error) {
    message.error(errorMessage(error));
  }
}
</script>

<template>
  <AuthenticationRegister
    :form-schema="formSchema"
    :loading="authStore.loginLoading"
    :sub-title="subTitle"
    submit-button-text="Đăng ký"
    @submit="onSubmit"
  >
    <template #title>Đăng ký độc giả</template>
  </AuthenticationRegister>
</template>

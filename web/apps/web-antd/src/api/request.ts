/**
 * Client gọi API Go (/api/v1). Phiên đăng nhập nằm trong cookie httpOnly do server đặt,
 * nên không gắn Bearer token; API trả JSON trực tiếp, lỗi dạng {"error": {"code", "message"}}.
 */
import { useAppConfig } from '@vben/hooks';
import {
  defaultResponseInterceptor,
  errorMessageResponseInterceptor,
  RequestClient,
} from '@vben/request';
import { useAccessStore } from '@vben/stores';

import { message } from 'ant-design-vue';

import { useAuthStore } from '#/store';

const { apiURL } = useAppConfig(import.meta.env, import.meta.env.PROD);

/** Lời gọi không tự hiện thông báo lỗi (trang tự hiện lỗi tại chỗ) */
export interface QuietConfig {
  /** true: không hiện message.error khi lỗi */
  silent?: boolean;
}

/** Lấy message tiếng Việt từ lỗi API */
export function errorMessage(err: unknown): string {
  const data = (err as any)?.response?.data;
  return data?.error?.message ?? (err as any)?.message ?? 'Có lỗi xảy ra';
}

/** Mã lỗi nghiệp vụ, ví dụ CARD_EXPIRED */
export function errorCode(err: unknown): string | undefined {
  return (err as any)?.response?.data?.error?.code;
}

function createRequestClient(baseURL: string) {
  const client = new RequestClient({
    baseURL,
    responseReturn: 'body',
    withCredentials: true,
  });

  // Trả thẳng body JSON của API
  client.addResponseInterceptor(defaultResponseInterceptor({}));

  // 401 ngoài lúc đăng nhập: phiên hết hạn hoặc tài khoản bị khóa → về trang đăng nhập
  client.addResponseInterceptor({
    rejected: async (error) => {
      const url: string = error?.config?.url ?? '';
      if (error?.response?.status === 401 && !url.startsWith('/auth/login') && useAccessStore().accessToken) {
        await useAuthStore().expireSession();
      }
      throw error;
    },
  });

  // Hiện lỗi chung bằng message, trừ khi lời gọi xin im lặng
  client.addResponseInterceptor(
    errorMessageResponseInterceptor((msg: string, error) => {
      if (error?.config?.silent) return;
      if (error?.response?.status === 401) return;
      message.error(error?.response?.data?.error?.message || msg);
    }),
  );

  return client;
}

export const requestClient = createRequestClient(apiURL);

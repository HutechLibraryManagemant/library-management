import type { MeResponse, User } from '#/types/auth';
import type { ReaderInput, ReaderRow } from '#/types/models';

import { requestClient } from './request';

/** Đăng nhập: server đặt cookie phiên httpOnly */
export function loginApi(data: { email: string; password: string }) {
  return requestClient.post<{ user: User }>('/auth/login', data, { silent: true } as any);
}

/** Độc giả tự đăng ký (YC17): server lập thẻ rồi đặt cookie phiên luôn */
export function registerApi(data: ReaderInput & { password: string }) {
  return requestClient.post<{ reader: ReaderRow }>('/auth/register', data, { silent: true } as any);
}

export function logoutApi() {
  return requestClient.post('/auth/logout', undefined, { silent: true } as any);
}

/** Tài khoản, vai trò và mã quyền của phiên hiện tại */
export function getMeApi() {
  return requestClient.get<MeResponse>('/auth/me', { silent: true } as any);
}

export function changePasswordApi(oldPassword: string, newPassword: string) {
  return requestClient.put('/auth/password', { new_password: newPassword, old_password: oldPassword }, { silent: true } as any);
}

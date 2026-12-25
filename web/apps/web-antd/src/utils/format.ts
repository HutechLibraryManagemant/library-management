import type { CopyStatus, ReservationStatus, ReturnCondition } from '#/types/models';

/** "2026-11-14" hoặc ISO datetime → "14/11/2026" */
export function formatDate(value: null | string | undefined): string {
  if (!value) return '—';
  const [y, m, d] = value.slice(0, 10).split('-');
  return `${d}/${m}/${y}`;
}

/** ISO datetime → "14/11/2026 10:05" theo giờ máy người xem */
export function formatDateTime(value: null | string | undefined): string {
  if (!value) return '—';
  const d = new Date(value);
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${pad(d.getDate())}/${pad(d.getMonth() + 1)}/${d.getFullYear()} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

export function formatMoney(value: number): string {
  return `${value.toLocaleString('vi-VN')} đ`;
}

/** formatter/parser cho InputNumber của antd: hiện số kiểu Việt Nam (15000 → "15.000") */
export const formatThousands = (value: number | string) => `${value}`.replaceAll(/\B(?=(\d{3})+(?!\d))/g, '.');
export const parseThousands = (text: string) => text.replaceAll('.', '');

/** Ngày hôm nay dạng "YYYY-MM-DD" theo giờ máy */
export function todayISO(): string {
  const d = new Date();
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
}

/** Số ngày từ hôm nay đến ngày "YYYY-MM-DD"; âm nếu ngày đó đã qua */
export function daysUntil(date: string): number {
  return Math.round((Date.parse(date.slice(0, 10)) - Date.parse(todayISO())) / 86_400_000);
}

/** Nhãn + màu Tag (Ant Design) cho trạng thái */
interface StatusTag {
  color: string;
  label: string;
}

export const copyStatus: Record<CopyStatus, StatusTag> = {
  available: { color: 'success', label: 'Sẵn sàng' },
  borrowed: { color: 'processing', label: 'Đang mượn' },
  damaged: { color: 'error', label: 'Hư' },
  lost: { color: 'error', label: 'Mất' },
  reserved: { color: 'warning', label: 'Đang giữ' },
};

export const reservationStatus: Record<ReservationStatus, StatusTag> = {
  cancelled: { color: 'default', label: 'Đã hủy' },
  expired: { color: 'error', label: 'Quá hạn giữ' },
  fulfilled: { color: 'default', label: 'Đã mượn' },
  ready: { color: 'success', label: 'Sách đã về' },
  waiting: { color: 'processing', label: 'Đang chờ' },
};

export const fineReason: Record<'damaged' | 'late' | 'lost', string> = {
  damaged: 'Làm hư sách',
  late: 'Trả trễ',
  lost: 'Làm mất sách',
};

export const returnCondition: Record<ReturnCondition, string> = {
  damaged: 'Hư',
  lost: 'Mất',
  normal: 'Bình thường',
};

export const roleLabel: Record<string, string> = {
  admin: 'Quản trị viên',
  librarian: 'Thủ thư',
  reader: 'Độc giả',
};

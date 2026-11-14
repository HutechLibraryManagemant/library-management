import type { CopyStatus, ReservationStatus, ReturnCondition } from '@/types/models'

/** "2026-11-14" hoặc ISO datetime → "14/11/2026" */
export function formatDate(value: string | null | undefined): string {
  if (!value) return '—'
  const [y, m, d] = value.slice(0, 10).split('-')
  return `${d}/${m}/${y}`
}

/** ISO datetime → "14/11/2026 10:05" theo giờ máy người xem */
export function formatDateTime(value: string | null | undefined): string {
  if (!value) return '—'
  const d = new Date(value)
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${pad(d.getDate())}/${pad(d.getMonth() + 1)}/${d.getFullYear()} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

export function formatMoney(value: number): string {
  return `${value.toLocaleString('vi-VN')} đ`
}

/** Ngày hôm nay dạng "YYYY-MM-DD" theo giờ máy */
export function todayISO(): string {
  const d = new Date()
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
}

type Variant = 'default' | 'secondary' | 'destructive' | 'outline'

export const copyStatus: Record<CopyStatus, { label: string; variant: Variant }> = {
  available: { label: 'Sẵn sàng', variant: 'default' },
  borrowed: { label: 'Đang mượn', variant: 'secondary' },
  reserved: { label: 'Đang giữ', variant: 'outline' },
  damaged: { label: 'Hư', variant: 'destructive' },
  lost: { label: 'Mất', variant: 'destructive' },
}

export const reservationStatus: Record<ReservationStatus, { label: string; variant: Variant }> = {
  waiting: { label: 'Đang chờ', variant: 'secondary' },
  ready: { label: 'Sách đã về', variant: 'default' },
  fulfilled: { label: 'Đã mượn', variant: 'outline' },
  cancelled: { label: 'Đã hủy', variant: 'outline' },
  expired: { label: 'Quá hạn giữ', variant: 'destructive' },
}

export const fineReason: Record<'late' | 'damaged' | 'lost', string> = {
  late: 'Trả trễ',
  damaged: 'Làm hư sách',
  lost: 'Làm mất sách',
}

export const returnCondition: Record<ReturnCondition, string> = {
  normal: 'Bình thường',
  damaged: 'Hư',
  lost: 'Mất',
}

export const roleLabel: Record<string, string> = {
  admin: 'Quản trị viên',
  librarian: 'Thủ thư',
  reader: 'Độc giả',
}

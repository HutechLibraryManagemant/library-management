import { http } from './http'
import type {
  BookDetail, BookInput, BookSummary, CategoryLoanRow, CopyInfo, CopyRow, CreatedReader, DashboardStats, DebtInfo,
  Eligibility, LoanResult, MyLoanItem, NamedItem, OpenLoanItem, OverdueRow, PageResult, PaymentRow, PermissionRow,
  ReaderInput, ReaderRow, ReservationRow, ReturnCondition, ReturnResult, RoleRow, SettingItem, StaffRow,
} from '@/types/models'

const data = <T>(p: Promise<{ data: T }>) => p.then(r => r.data)

export type CatalogKind = 'categories' | 'authors' | 'publishers'

export interface BookQuery {
  q?: string
  category_id?: number
  page?: number
  page_size?: number
}

// ---------- Công khai ----------
export const publicApi = {
  searchBooks: (params: BookQuery) => data(http.get<PageResult<BookSummary>>('/books', { params })),
  getBook: (id: number) => data(http.get<BookDetail>(`/books/${id}`)),
  categories: () => data(http.get<NamedItem[]>('/categories')),
}

// ---------- Độc giả tự phục vụ ----------
export const meApi = {
  card: () => data(http.get<ReaderRow>('/me/card')),
  loans: (status: 'active' | 'history') => data(http.get<MyLoanItem[]>('/me/loans', { params: { status } })),
  renew: (itemId: number) => data(http.post<MyLoanItem>(`/me/loans/${itemId}/renew`)),
  fines: () => data(http.get<DebtInfo>('/me/fines')),
  reservations: () => data(http.get<ReservationRow[]>('/me/reservations')),
  reserve: (bookId: number) => data(http.post<ReservationRow>('/me/reservations', { book_id: bookId })),
  cancelReservation: (id: number) => http.delete(`/me/reservations/${id}`),
  changePassword: (oldPassword: string, newPassword: string) =>
    http.put('/auth/password', { old_password: oldPassword, new_password: newPassword }),
}

// ---------- Khu quản trị ----------
export const adminApi = {
  dashboard: () => data(http.get<DashboardStats>('/admin/dashboard')),

  books: (params: BookQuery) => data(http.get<PageResult<BookSummary>>('/admin/books', { params })),
  book: (id: number) => data(http.get<BookDetail>(`/admin/books/${id}`)),
  createBook: (input: BookInput) => data(http.post<BookDetail>('/admin/books', input)),
  updateBook: (id: number, input: BookInput) => data(http.put<BookDetail>(`/admin/books/${id}`, input)),
  deleteBook: (id: number) => http.delete(`/admin/books/${id}`),
  copies: (bookId: number) => data(http.get<CopyRow[]>(`/admin/books/${bookId}/copies`)),
  addCopies: (bookId: number, count: number) => data(http.post<CopyRow[]>(`/admin/books/${bookId}/copies`, { count })),

  listNamed: (kind: CatalogKind) => data(http.get<NamedItem[]>(`/admin/${kind}`)),
  saveNamed: (kind: CatalogKind, item: { id?: number; name: string; address?: string | null }) =>
    item.id
      ? data(http.put<NamedItem>(`/admin/${kind}/${item.id}`, item))
      : data(http.post<NamedItem>(`/admin/${kind}`, item)),

  readers: (params: { q?: string; page?: number; page_size?: number }) =>
    data(http.get<PageResult<ReaderRow>>('/admin/readers', { params })),
  createReader: (input: ReaderInput) => data(http.post<CreatedReader>('/admin/readers', input)),
  renewCard: (readerId: number) => data(http.post<ReaderRow>(`/admin/readers/${readerId}/card/renew`)),
  setCardStatus: (cardId: number, status: 'active' | 'locked') =>
    data(http.patch<ReaderRow>(`/admin/cards/${cardId}`, { status })),

  checkCard: (cardNo: string) => data(http.get<Eligibility>('/admin/loans/check', { params: { card_no: cardNo } })),
  lookupCopy: (barcode: string) => data(http.get<CopyInfo>('/admin/loans/copy', { params: { barcode } })),
  borrow: (cardNo: string, barcodes: string[]) =>
    data(http.post<LoanResult>('/admin/loans', { card_no: cardNo, barcodes })),
  returnLookup: (barcode: string) => data(http.get<OpenLoanItem>('/admin/returns/lookup', { params: { barcode } })),
  returnBooks: (items: { barcode: string; condition: ReturnCondition; damage_fee: number }[]) =>
    data(http.post<ReturnResult>('/admin/returns', { items })),

  debtByCard: (cardNo: string) => data(http.get<DebtInfo>('/admin/payments/debt', { params: { card_no: cardNo } })),
  payments: (page = 1) => data(http.get<PageResult<PaymentRow>>('/admin/payments', { params: { page } })),
  collect: (readerId: number, amount: number) =>
    data(http.post<DebtInfo>('/admin/payments', { reader_id: readerId, amount })),
  reservations: (status = '') => data(http.get<ReservationRow[]>('/admin/reservations', { params: { status } })),

  loansByCategory: (from: string, to: string) =>
    data(http.get<{ from: string; to: string; rows: CategoryLoanRow[] }>('/admin/reports/loans-by-category',
      { params: { from, to } })),
  overdue: () => data(http.get<{ rows: OverdueRow[] }>('/admin/reports/overdue')),
  debtors: () => data(http.get<{ rows: ReaderRow[] }>('/admin/reports/debtors')),

  settings: () => data(http.get<SettingItem[]>('/admin/settings')),
  saveSettings: (values: Record<string, number>) => data(http.put<SettingItem[]>('/admin/settings', { values })),

  staff: () => data(http.get<StaffRow[]>('/admin/staff')),
  createStaff: (input: { email: string; full_name: string; role_ids: number[] }) =>
    data(http.post<{ staff: StaffRow; temp_password: string }>('/admin/staff', input)),
  updateStaff: (id: number, input: { full_name?: string; is_active?: boolean; reset_password?: boolean }) =>
    data(http.patch<{ staff: StaffRow; temp_password?: string }>(`/admin/staff/${id}`, input)),
  assignRoles: (id: number, roleIds: number[]) =>
    data(http.put<StaffRow>(`/admin/staff/${id}/roles`, { role_ids: roleIds })),

  permissions: () => data(http.get<PermissionRow[]>('/admin/permissions')),
  roles: () => data(http.get<RoleRow[]>('/admin/roles')),
  saveRole: (id: number | null, input: { code?: string; name: string; description: string | null; permissions: string[] }) =>
    id ? data(http.put<RoleRow>(`/admin/roles/${id}`, input)) : data(http.post<RoleRow>('/admin/roles', input)),
  deleteRole: (id: number) => http.delete(`/admin/roles/${id}`),
}

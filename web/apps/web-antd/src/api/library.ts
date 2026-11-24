import type {
  BookDetail,
  BookInput,
  BookSummary,
  BorrowPayment,
  CategoryLoanRow,
  CopyInfo,
  CopyRow,
  CreatedReader,
  DashboardStats,
  DebtInfo,
  Eligibility,
  LibraryInfo,
  LoanResult,
  MyLoanItem,
  NamedItem,
  OpenLoanItem,
  OverdueRow,
  PageResult,
  PaymentRow,
  PermissionRow,
  ReaderInput,
  ReaderRow,
  ReservationRow,
  ReturnCondition,
  ReturnResult,
  RoleRow,
  SettingItem,
  StaffRow,
} from '#/types/models';

import { requestClient as http } from './request';

/** Lời gọi tự hiện lỗi tại chỗ, không bật message.error chung */
const quiet = { silent: true } as any;

export type CatalogKind = 'authors' | 'categories' | 'publishers';

export interface BookQuery {
  category_id?: number;
  page?: number;
  page_size?: number;
  q?: string;
  /** 'new': sách nhập gần nhất lên trước */
  sort?: 'new';
}

// ---------- Công khai ----------
export const publicApi = {
  categories: () => http.get<NamedItem[]>('/categories'),
  getBook: (id: number) => http.get<BookDetail>(`/books/${id}`),
  library: () => http.get<LibraryInfo>('/library'),
  searchBooks: (params: BookQuery) => http.get<PageResult<BookSummary>>('/books', { params }),
};

// ---------- Độc giả tự phục vụ ----------
export const meApi = {
  cancelReservation: (id: number) => http.delete(`/me/reservations/${id}`),
  card: () => http.get<ReaderRow>('/me/card', quiet),
  fines: () => http.get<DebtInfo>('/me/fines', quiet),
  loans: (status: 'active' | 'history') => http.get<MyLoanItem[]>('/me/loans', { params: { status } }),
  renew: (itemId: number) => http.post<MyLoanItem>(`/me/loans/${itemId}/renew`),
  reservations: () => http.get<ReservationRow[]>('/me/reservations'),
  reserve: (bookId: number) => http.post<ReservationRow>('/me/reservations', { book_id: bookId }),
};

// ---------- Khu quản trị ----------
export const adminApi = {
  dashboard: () => http.get<DashboardStats>('/admin/dashboard'),

  addCopies: (bookId: number, count: number) => http.post<CopyRow[]>(`/admin/books/${bookId}/copies`, { count }),
  book: (id: number) => http.get<BookDetail>(`/admin/books/${id}`),
  books: (params: BookQuery) => http.get<PageResult<BookSummary>>('/admin/books', { params }),
  copies: (bookId: number) => http.get<CopyRow[]>(`/admin/books/${bookId}/copies`),
  createBook: (input: BookInput) => http.post<BookDetail>('/admin/books', input, quiet),
  deleteBook: (id: number) => http.delete(`/admin/books/${id}`),
  updateBook: (id: number, input: BookInput) => http.put<BookDetail>(`/admin/books/${id}`, input, quiet),

  listNamed: (kind: CatalogKind) => http.get<NamedItem[]>(`/admin/${kind}`),
  saveNamed: (kind: CatalogKind, item: { address?: null | string; id?: number; name: string }) =>
    item.id
      ? http.put<NamedItem>(`/admin/${kind}/${item.id}`, item, quiet)
      : http.post<NamedItem>(`/admin/${kind}`, item, quiet),

  createReader: (input: ReaderInput) => http.post<CreatedReader>('/admin/readers', input, quiet),
  readers: (params: { page?: number; page_size?: number; q?: string }) =>
    http.get<PageResult<ReaderRow>>('/admin/readers', { params }),
  renewCard: (readerId: number) => http.post<ReaderRow>(`/admin/readers/${readerId}/card/renew`),
  setCardStatus: (cardId: number, status: 'active' | 'locked') =>
    http.request<ReaderRow>(`/admin/cards/${cardId}`, { data: { status }, method: 'PATCH' }),

  borrow: (cardNo: string, barcodes: string[]) => http.post<LoanResult>('/admin/loans', { barcodes, card_no: cardNo }),
  borrowPayment: (id: number) => http.get<BorrowPayment>(`/admin/borrow-payments/${id}`, quiet),
  cancelBorrowPayment: (id: number) => http.post<void>(`/admin/borrow-payments/${id}/cancel`),
  checkCard: (cardNo: string) => http.get<Eligibility>('/admin/loans/check', { params: { card_no: cardNo }, ...quiet }),
  lookupCopy: (barcode: string) => http.get<CopyInfo>('/admin/loans/copy', { params: { barcode }, ...quiet }),
  returnBooks: (items: { barcode: string; condition: ReturnCondition; damage_fee: number }[]) =>
    http.post<ReturnResult>('/admin/returns', { items }),
  returnLookup: (barcode: string) =>
    http.get<OpenLoanItem>('/admin/returns/lookup', { params: { barcode }, ...quiet }),

  collect: (readerId: number, amount: number) => http.post<DebtInfo>('/admin/payments', { amount, reader_id: readerId }),
  debtByCard: (cardNo: string) =>
    http.get<DebtInfo>('/admin/payments/debt', { params: { card_no: cardNo }, ...quiet }),
  payments: (page = 1, pageSize = 10) =>
    http.get<PageResult<PaymentRow>>('/admin/payments', { params: { page, page_size: pageSize } }),
  reservations: (status = '') => http.get<ReservationRow[]>('/admin/reservations', { params: { status } }),

  debtors: () => http.get<{ rows: ReaderRow[] }>('/admin/reports/debtors'),
  loansByCategory: (from: string, to: string) =>
    http.get<{ from: string; rows: CategoryLoanRow[]; to: string }>('/admin/reports/loans-by-category', {
      params: { from, to },
    }),
  overdue: () => http.get<{ rows: OverdueRow[] }>('/admin/reports/overdue'),

  saveSettings: (values: Record<string, number>) => http.put<SettingItem[]>('/admin/settings', { values }, quiet),
  settings: () => http.get<SettingItem[]>('/admin/settings'),

  assignRoles: (id: number, roleIds: number[]) => http.put<StaffRow>(`/admin/staff/${id}/roles`, { role_ids: roleIds }),
  createStaff: (input: { email: string; full_name: string; role_ids: number[] }) =>
    http.post<{ staff: StaffRow; temp_password: string }>('/admin/staff', input, quiet),
  staff: () => http.get<StaffRow[]>('/admin/staff'),
  updateStaff: (id: number, input: { full_name?: string; is_active?: boolean; reset_password?: boolean }) =>
    http.request<{ staff: StaffRow; temp_password?: string }>(`/admin/staff/${id}`, { data: input, method: 'PATCH' }),

  deleteRole: (id: number) => http.delete(`/admin/roles/${id}`),
  permissions: () => http.get<PermissionRow[]>('/admin/permissions'),
  roles: () => http.get<RoleRow[]>('/admin/roles'),
  saveRole: (id: null | number, input: { code?: string; description: null | string; name: string; permissions: string[] }) =>
    id ? http.put<RoleRow>(`/admin/roles/${id}`, input, quiet) : http.post<RoleRow>('/admin/roles', input, quiet),
};

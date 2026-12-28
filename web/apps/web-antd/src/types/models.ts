// Kiểu dữ liệu khớp DTO của API Go (api/internal/service). Ngày dạng "YYYY-MM-DD".

export interface PageResult<T> {
  data: T[]
  meta: { page: number; page_size: number; total: number }
}

export interface NamedItem {
  id: number
  name: string
  address?: string | null
}

export interface BookSummary {
  id: number
  title: string
  isbn: string | null
  publish_year: number
  price: number
  category_id: number
  category_name: string
  publisher_id: number | null
  publisher_name: string | null
  authors: string
  total_copies: number
  available_copies: number
}

export interface BookDetail extends BookSummary {
  pages: number | null
  description: string | null
  author_ids: number[]
  waiting_reservations: number
}

export interface BookInput {
  title: string
  isbn: string | null
  category_id: number
  publisher_id: number | null
  publish_year: number
  pages: number | null
  price: number
  description: string | null
  author_ids: number[]
}

export type CopyStatus = 'available' | 'borrowed' | 'reserved' | 'damaged' | 'lost'

export interface CopyRow {
  id: number
  barcode: string
  status: CopyStatus
  received_at: string
  borrower_name: string | null
  due_date: string | null
  held_for: string | null
}

export interface ReaderRow {
  id: number
  user_id: number
  full_name: string
  email: string
  phone: string | null
  date_of_birth: string
  gender: string | null
  address: string | null
  card_id: number | null
  card_no: string | null
  card_status: 'active' | 'locked' | 'replaced' | null
  card_issued_at: string | null
  card_expires_at: string | null
  active_loans: number
  overdue_loans: number
  debt: number
}

export interface ReaderInput {
  full_name: string
  email: string
  date_of_birth: string
  gender: string | null
  phone: string | null
  address: string | null
}

export interface CreatedReader {
  reader: ReaderRow
  temp_password: string
}

export interface Eligibility {
  reader: ReaderRow
  max_loans: number
  /** QĐ9: phí mượn mỗi cuốn, 0 = không thu */
  borrow_fee: number
  /** hạn trả nếu lập phiếu hôm nay */
  due_date: string
  problems: string[]
}

export interface CopyInfo {
  id: number
  barcode: string
  status: CopyStatus
  book_id: number
  category_id: number
  title: string
  price: number
  held_for_reader_id: number | null
  held_for: string | null
}

export interface LoanResult {
  loan_id: number
  reader_name: string
  card_no: string
  borrowed_at: string
  items: { item_id: number; barcode: string; title: string; due_date: string }[]
  /** Có khi phải thu phí mượn: phiếu mượn chỉ lập sau khi độc giả trả qua VNPay */
  payment?: BorrowPayment
}

export type BorrowPaymentStatus = 'cancelled' | 'expired' | 'failed' | 'paid' | 'pending'

export interface BorrowPayment {
  id: number
  status: BorrowPaymentStatus
  amount: number
  pay_url: string
  expires_at: string
  /** cổng VNPay giả lập để demo, không thu tiền thật */
  mock: boolean
  /** phiếu mượn, có khi đã trả */
  loan?: LoanResult
}

export interface OpenLoanItem {
  item_id: number
  barcode: string
  title: string
  price: number
  reader_id: number
  reader_name: string
  card_no: string
  borrowed_at: string
  due_date: string
  days_late: number
  late_fine: number
}

export type ReturnCondition = 'normal' | 'damaged' | 'lost'

export interface ReturnResult {
  items: {
    barcode: string
    title: string
    reader_name: string
    days_late: number
    fines: number
    condition: ReturnCondition
    held_for: string | null
  }[]
  total_fines: number
}

export interface FineRow {
  id: number
  reason: 'late' | 'damaged' | 'lost'
  amount: number
  created_at: string
  title: string
  barcode: string
}

export interface PaymentRow {
  id: number
  amount: number
  created_at: string
  collected_by: string
  reader_name: string
  card_no: string
}

export interface DebtInfo {
  reader: ReaderRow
  fines: FineRow[]
  payments: PaymentRow[]
  total_fines: number
  total_paid: number
  debt: number
}

export interface MyLoanItem {
  item_id: number
  book_id: number
  category_id: number
  title: string
  barcode: string
  borrowed_at: string
  due_date: string
  returned_at: string | null
  renew_count: number
  return_condition: ReturnCondition | null
  overdue: boolean
  can_renew: boolean
  others_waiting: number
}

export type ReservationStatus = 'waiting' | 'ready' | 'fulfilled' | 'cancelled' | 'expired'

export interface ReservationRow {
  id: number
  book_id: number
  category_id: number
  title: string
  status: ReservationStatus
  created_at: string
  ready_at: string | null
  expires_at: string | null
  barcode: string | null
  position: number
  reader_name: string
  card_no: string
}

export interface DashboardStats {
  titles: number
  copies: number
  available: number
  readers: number
  active_loans: number
  overdue_loans: number
  total_debt: number
  waiting_reservations: number
  ready_holds: number
}

export interface CategoryLoanRow {
  category: string
  loans: number
  readers: number
}

export interface OverdueRow {
  reader_name: string
  card_no: string
  phone: string | null
  title: string
  barcode: string
  due_date: string
  days_late: number
  late_fine: number
}

export interface SettingItem {
  key: string
  value: number
  description: string
}

export interface StaffRow {
  id: number
  email: string
  full_name: string
  is_active: boolean
  must_change_password: boolean
  created_at: string
  roles: string[]
  role_ids: number[]
}

export interface PermissionRow {
  id: number
  code: string
  name: string
  module: string
}

export interface RoleRow {
  id: number
  code: string
  name: string
  description: string | null
  is_system: boolean
  user_count: number
  permissions: string[]
}

/** GET /library: số liệu công khai và quy định mượn cho trang giới thiệu */
export interface LibraryInfo {
  stats: { titles: number; copies: number; available: number; readers: number }
  rules: {
    reader_min_age: number
    reader_max_age: number
    card_valid_months: number
    max_loans: number
    loan_days: number
    max_renewals: number
    renew_days: number
    fine_per_day: number
    hold_days: number
    max_reservations: number
    /** QĐ9: phí mượn mỗi cuốn, 0 = không thu */
    borrow_fee: number
  }
  categories: { id: number; name: string; titles: number }[]
}


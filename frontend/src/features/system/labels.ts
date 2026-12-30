/**
 * Nhãn tiếng Việt cho nhật ký hệ thống: mã hành động, tên bảng, tên cột.
 * Mã nào chưa có nhãn thì hiện nguyên mã (không lỗi), nên thêm bảng mới chỉ cần bổ sung nhãn ở đây.
 */

export const ACTION_LABELS: Record<string, string> = {
  INSERT: 'Thêm mới',
  UPDATE: 'Cập nhật',
  LOGIN: 'Đăng nhập',
  LOGOUT: 'Đăng xuất',
  CHANGE_PASSWORD: 'Đổi mật khẩu',
  APPROVE_USER: 'Duyệt tài khoản',
  REJECT_USER: 'Từ chối đăng ký',
  LOCK_USER: 'Khoá tài khoản',
  UNLOCK_USER: 'Mở khoá tài khoản',
  RESET_PASSWORD: 'Đặt lại mật khẩu',
  DELETE_USER: 'Xoá tài khoản',
  PRINT: 'In phiếu',
  EXPORT: 'Xuất file',
  RESTORE: 'Khôi phục',
}

/** Màu nhãn hành động: thêm = xanh lá, xoá / khoá = đỏ, đăng nhập = xám... */
export function actionTone(action: string): 'green' | 'blue' | 'red' | 'amber' | 'gray' {
  if (action === 'INSERT' || action === 'RESTORE' || action === 'APPROVE_USER' || action === 'UNLOCK_USER') return 'green'
  if (action === 'UPDATE') return 'blue'
  if (action === 'DELETE_USER' || action === 'LOCK_USER' || action === 'REJECT_USER') return 'red'
  if (action === 'CHANGE_PASSWORD' || action === 'RESET_PASSWORD') return 'amber'
  return 'gray'
}

export const ENTITY_LABELS: Record<string, string> = {
  users: 'Người dùng',
  roles: 'Vai trò',
  permissions: 'Quyền',
  role_permissions: 'Quyền của vai trò',
  user_roles: 'Vai trò của người dùng',
  user_permission_overrides: 'Quyền riêng của người dùng',
  password_reset_requests: 'Yêu cầu đặt lại mật khẩu',
  system_settings: 'Cấu hình hệ thống',
  locations: 'Chi nhánh / trung tâm',
  suppliers: 'Nhà cung cấp',
  product_categories: 'Loại hàng',
  units: 'Quy cách đơn vị',
  products: 'Hàng hoá',
  product_price_history: 'Lịch sử giá',
  relationship_types: 'Quan hệ với người TGTG',
  orders: 'Phiếu bán hàng',
  order_senders: 'Người gửi (phiếu)',
  order_detainees: 'Người nhận (phiếu)',
  order_items: 'Dòng hàng (phiếu)',
  order_revisions: 'Phiên bản phiếu',
  order_sequences: 'Bộ đếm số phiếu',
}

/** Tên cột hay gặp. Cột không có ở đây hiện nguyên tên kỹ thuật. */
export const FIELD_LABELS: Record<string, string> = {
  id: 'Mã bản ghi (id)',
  code: 'Mã',
  name: 'Tên',
  key: 'Khoá cấu hình',
  value: 'Giá trị',
  description: 'Mô tả',
  username: 'Tên đăng nhập',
  full_name: 'Họ tên',
  rank: 'Cấp bậc',
  position: 'Chức vụ',
  phone: 'Điện thoại',
  address: 'Địa chỉ',
  status: 'Trạng thái',
  type: 'Loại',
  is_active: 'Đang dùng',
  is_deleted: 'Đã xoá',
  is_system: 'Mặc định của hệ thống',
  deleted_at: 'Xoá lúc',
  deleted_by: 'Người xoá (id)',
  delete_reason: 'Lý do xoá',
  created_at: 'Tạo lúc',
  created_by: 'Người tạo (id)',
  updated_at: 'Sửa lúc',
  updated_by: 'Người sửa (id)',
  parent_id: 'Cấp trên / nhóm cha (id)',
  location_id: 'Đơn vị (id)',
  category_id: 'Loại hàng (id)',
  unit_id: 'Quy cách (id)',
  default_supplier_id: 'Nơi mua mặc định (id)',
  unit_price: 'Đơn giá',
  sort_order: 'Thứ tự',
  small_unit: 'Đơn vị nhỏ',
  large_unit: 'Đơn vị lớn',
  conversion_rate: 'Tỉ lệ quy đổi',
  display_name: 'Tên hiển thị',
  order_no: 'Số phiếu',
  order_type: 'Loại phiếu',
  order_date: 'Ngày mua',
  total_amount: 'Tổng tiền',
  cancel_reason: 'Lý do huỷ',
  cancelled_at: 'Huỷ lúc',
  version: 'Phiên bản',
  must_change_password: 'Bắt đổi mật khẩu',
  failed_login_count: 'Số lần sai mật khẩu',
  locked_until: 'Khoá đến',
  last_login_at: 'Đăng nhập gần nhất',
  password_changed_at: 'Đổi mật khẩu lúc',
  password_hash: 'Mật khẩu (đã ẩn)',
}

export const actionLabel = (a: string) => ACTION_LABELS[a] ?? a
export const entityLabel = (t: string | null | undefined) => (t ? (ENTITY_LABELS[t] ?? t) : '')
export const fieldLabel = (f: string) => FIELD_LABELS[f] ?? f

/** Hiển thị 1 giá trị trong dữ liệu cũ / mới: null = "—", true/false = Có/Không, object = JSON gọn. */
export function formatValue(v: unknown): string {
  if (v === null || v === undefined || v === '') return '—'
  if (typeof v === 'boolean') return v ? 'Có' : 'Không'
  if (typeof v === 'object') return JSON.stringify(v)
  if (typeof v === 'string' && ISO_DATETIME.test(v)) return formatTimestamp(v)
  return String(v)
}

const ISO_DATETIME = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?(Z|[+-]\d{2}:\d{2})$/

/** Thời điểm trong dữ liệu nhật ký (ISO, giờ UTC) => "13:15:24 27/12/2026" giờ máy. */
function formatTimestamp(iso: string): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  const p = (n: number) => String(n).padStart(2, '0')
  return `${p(d.getHours())}:${p(d.getMinutes())}:${p(d.getSeconds())} ${p(d.getDate())}/${p(d.getMonth() + 1)}/${d.getFullYear()}`
}

export type DiffRow = { field: string; label: string; old: string; new: string; changed: boolean }

/**
 * Bảng so sánh trước / sau của 1 dòng nhật ký.
 * all = false: chỉ các cột đã đổi (với UPDATE); INSERT hoặc không có changed_fields thì hiện mọi cột.
 */
export function diffRows(
  d: { old_data: Record<string, unknown> | null; new_data: Record<string, unknown> | null; changed_fields: string[] },
  all = false,
): DiffRow[] {
  const oldD = d.old_data ?? {}
  const newD = d.new_data ?? {}
  const changed = new Set(d.changed_fields)
  const keys = [...new Set([...Object.keys(newD), ...Object.keys(oldD), ...d.changed_fields])]
  const onlyChanged = !all && changed.size > 0 && d.old_data !== null
  return keys
    .filter((k) => !onlyChanged || changed.has(k))
    .map((k) => ({
      field: k,
      label: fieldLabel(k),
      old: d.old_data === null ? '' : formatValue(oldD[k]),
      new: k in newD ? formatValue(newD[k]) : changed.has(k) ? '(đã ẩn)' : '—',
      changed: changed.has(k),
    }))
}

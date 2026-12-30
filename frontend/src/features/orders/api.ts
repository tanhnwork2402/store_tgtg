import { api, queryString } from '@/lib/api'

import type { OrderType } from '../catalog/api'

export type { OrderType }
export type OrderStatus = 'COMPLETED' | 'CANCELLED'
export type Gender = 'MALE' | 'FEMALE' | 'OTHER'
export type IdDocType = 'CCCD' | 'CMND' | 'PASSPORT' | 'OTHER'

export const GENDER_LABEL: Record<Gender, string> = {
  MALE: 'Nam',
  FEMALE: 'Nữ',
  OTHER: 'Khác',
}
export const ID_DOC_LABEL: Record<IdDocType, string> = {
  CCCD: 'CCCD / Căn cước',
  CMND: 'CMND',
  PASSPORT: 'Hộ chiếu',
  OTHER: 'Giấy tờ khác',
}
export const STATUS_LABEL: Record<OrderStatus, string> = {
  COMPLETED: 'Đã lập',
  CANCELLED: 'Đã huỷ',
}
export const ORDER_TITLE: Record<OrderType, string> = {
  GENERAL: 'Phiếu bán hàng tổng hợp',
  COOKED_FOOD: 'Phiếu bán thực phẩm nấu chín',
}
/** Đường dẫn trang lập phiếu theo loại. */
export const NEW_PATH: Record<OrderType, string> = {
  GENERAL: '/orders/general/new',
  COOKED_FOOD: '/orders/cooked/new',
}

export type Sender = {
  full_name: string
  birth_date: string | null
  birth_year: number | null
  gender: Gender | null
  id_doc_type: IdDocType | null
  id_number: string | null
  id_issue_date: string | null
  id_issue_year: number | null
  id_issue_place: string | null
  permanent_address: string | null
  relationship_type_id: number | null
  relationship_text: string
}

export type Detainee = {
  full_name: string
  alias: string | null
  birth_date: string | null
  birth_year: number | null
  gender: Gender | null
  permanent_address: string | null
  offense: string | null
  detention_no: string | null
  cell_no: string | null
  zone: string | null
}

export type OrderItem = {
  id: number
  line_no: number
  product_id: number
  category_id: number
  category_name: string
  product_name: string
  small_unit_name: string
  large_unit_name: string | null
  conversion_rate: number
  quantity: number
  unit_price: number
  line_amount: number
  supplier_id: number | null
  supplier_name: string | null
}

export type Order = {
  id: number
  order_no: string
  order_type: OrderType
  location_id: number
  location_code: string
  location_name: string
  order_date: string
  status: OrderStatus
  total_quantity: number
  total_amount: number
  note: string | null
  editable_until: string
  editable: boolean
  version: number
  cancelled_at: string | null
  cancel_reason: string | null
  cancelled_by_name: string
  printed_count: number
  created_at: string
  created_by: number
  created_by_name: string
  updated_at: string
  updated_by_name: string
  sender: Sender
  detainee: Detainee
  items: OrderItem[]
}

export type OrderListItem = {
  id: number
  order_no: string
  order_type: OrderType
  order_date: string
  status: OrderStatus
  total_quantity: number
  total_amount: number
  location_id: number
  location_code: string
  location_name: string
  sender_name: string
  relationship_text: string
  detainee_name: string
  detention_no: string | null
  item_count: number
  printed_count: number
  editable: boolean
  created_at: string
  created_by_name: string
}

export type OrderList = {
  items: OrderListItem[]
  total: number
  page: number
  page_size: number
  sum_amount: number
}

export type Revision = {
  id: number
  revision_no: number
  action: 'CREATE' | 'UPDATE' | 'CANCEL'
  reason: string | null
  changed_at: string
  changed_by_name: string
  snapshot: Order
}

export type OrderInput = {
  order_type?: OrderType
  location_id?: number
  order_date: string
  note: string
  version?: number
  reason?: string
  sender: {
    full_name: string
    birth_date: string
    birth_year: number | null
    gender: string
    id_doc_type: string
    id_number: string
    id_issue_date: string
    id_issue_year: number | null
    id_issue_place: string
    permanent_address: string
    relationship_type_id: number | null
  }
  detainee: {
    full_name: string
    alias: string
    birth_date: string
    birth_year: number | null
    gender: string
    permanent_address: string
    offense: string
    detention_no: string
    cell_no: string
    zone: string
  }
  items: {
    id?: number
    product_id: number
    quantity: number
    supplier_id: number | null
  }[]
}

export type OrderFilter = {
  q?: string
  type?: OrderType
  status?: OrderStatus
  location_id?: number
  from?: string
  to?: string
  mine?: 1
  page?: number
  page_size?: number
}

export const orderKeys = {
  all: ['orders'] as const,
  list: (f: OrderFilter) => ['orders', 'list', f] as const,
  detail: (id: number) => ['orders', 'detail', id] as const,
  revisions: (id: number) => ['orders', 'revisions', id] as const,
}

export const ordersApi = {
  list: (f: OrderFilter) => api.get<OrderList>(`/orders${queryString(f)}`),
  get: (id: number) => api.get<Order>(`/orders/${id}`),
  create: (input: OrderInput) => api.post<Order>('/orders', input),
  update: (id: number, input: OrderInput) => api.put<Order>(`/orders/${id}`, input),
  cancel: (id: number, reason: string, version: number) => api.post<Order>(`/orders/${id}/cancel`, { reason, version }),
  revisions: (id: number) => api.get<{ items: Revision[] }>(`/orders/${id}/revisions`).then((r) => r.items),
  printed: (id: number) => api.post<void>(`/orders/${id}/print`),
}

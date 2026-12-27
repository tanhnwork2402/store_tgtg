import { useQuery } from '@tanstack/react-query'

import { api, queryString, type Paged } from '@/lib/api'

type Meta = { is_active: boolean; created_at: string; updated_at: string }

export type LocationType = 'CENTER' | 'BRANCH'
export type Location = Meta & {
  id: number
  code: string
  name: string
  type: LocationType
  parent_id: number | null
  address: string | null
  phone: string | null
}

export type Supplier = Meta & {
  id: number
  code: string | null
  name: string
  address: string | null
  phone: string | null
  note: string | null
  sort_order: number
  product_count: number
}

export type OrderType = 'GENERAL' | 'COOKED_FOOD'
export type Category = Meta & {
  id: number
  parent_id: number | null
  code: string
  name: string
  order_type: OrderType
  sort_order: number
  product_count: number
  is_system: boolean
  is_leaf: boolean
}

export type Unit = Meta & {
  id: number
  small_unit: string
  large_unit: string | null
  conversion_rate: number
  display_name: string
  product_count: number
}

export type Relationship = Meta & { id: number; name: string; sort_order: number }

export type Product = Meta & {
  id: number
  code: string
  name: string
  category_id: number
  unit_id: number
  unit_price: number
  default_supplier_id: number | null
  description: string | null
  category_name: string
  order_type: OrderType
  unit_name: string
  small_unit: string
  large_unit: string | null
  conversion_rate: number
  supplier_name: string | null
  sort_order: number
}

export type PriceChange = {
  id: number
  old_price: number | null
  new_price: number
  reason: string | null
  changed_at: string
  changed_by_name: string | null
}

export const ORDER_TYPE_LABEL: Record<OrderType, string> = {
  GENERAL: 'Hàng tổng hợp',
  COOKED_FOOD: 'Thực phẩm nấu chín',
}
export const LOCATION_TYPE_LABEL: Record<LocationType, string> = { CENTER: 'Trung tâm', BRANCH: 'Chi nhánh' }

/**
 * Các danh mục đơn giản dùng chung 1 kiểu API: GET (?active=1), POST, PUT /{id}, POST /{id}/active, POST /{id}/delete.
 * path = đường dẫn API, key = khoá cache TanStack Query.
 */
export type CatalogResource = { path: string; key: readonly string[]; label: string }

export const RES = {
  locations: { path: '/locations', key: ['catalog', 'locations'], label: 'địa điểm' },
  suppliers: { path: '/suppliers', key: ['catalog', 'suppliers'], label: 'nhà cung cấp' },
  categories: { path: '/product-categories', key: ['catalog', 'categories'], label: 'loại hàng' },
  units: { path: '/units', key: ['catalog', 'units'], label: 'quy cách' },
  relationships: { path: '/relationship-types', key: ['catalog', 'relationships'], label: 'quan hệ' },
  products: { path: '/products', key: ['catalog', 'products'], label: 'hàng hoá' },
} as const satisfies Record<string, CatalogResource>

export const catalogApi = {
  list: <T>(res: CatalogResource, activeOnly = false) =>
    api.get<{ items: T[] }>(res.path + (activeOnly ? '?active=1' : '')).then((r) => r.items),
  create: <T>(res: CatalogResource, input: unknown) => api.post<T>(res.path, input),
  update: <T>(res: CatalogResource, id: number, input: unknown) => api.put<T>(`${res.path}/${id}`, input),
  setActive: (res: CatalogResource, id: number, is_active: boolean) => api.post<void>(`${res.path}/${id}/active`, { is_active }),
  remove: (res: CatalogResource, id: number, reason: string) => api.post<void>(`${res.path}/${id}/delete`, { reason }),

  products: (p: {
    q?: string
    category_id?: number
    order_type?: OrderType
    active?: number
    page?: number
    page_size?: number
  }) => api.get<Paged<Product>>(`/products${queryString(p)}`),
  changePrice: (id: number, unit_price: number, reason: string) =>
    api.post<Product>(`/products/${id}/price`, { unit_price, reason }),
  priceHistory: (id: number) => api.get<{ items: PriceChange[] }>(`/products/${id}/price-history`).then((r) => r.items),
}

/** Danh sách 1 danh mục (activeOnly = chỉ mục đang dùng, cho ô chọn). */
export function useCatalog<T>(res: CatalogResource, activeOnly = false) {
  return useQuery({
    queryKey: [...res.key, activeOnly ? 'active' : 'all'],
    queryFn: () => catalogApi.list<T>(res, activeOnly),
    staleTime: 60_000,
  })
}

// ---------------------------------------------------------------- tiện ích hiển thị

/** 35000 => "35.000 ₫" */
export function formatMoney(v: number | null | undefined): string {
  if (v === null || v === undefined) return '—'
  return v.toLocaleString('vi-VN') + ' ₫'
}

/** Số lượng theo đơn vị nhỏ => "2 thùng 5 gói" (khớp catalog.FormatQuantity ở backend). */
export function formatQuantity(qty: number, small: string, large: string | null, rate: number): string {
  const s = small.toLowerCase()
  if (!large || rate <= 1 || qty < rate) return `${qty} ${s}`
  const big = Math.floor(qty / rate)
  const rest = qty % rate
  return `${big} ${large.toLowerCase()}` + (rest > 0 ? ` ${rest} ${s}` : '')
}

/** Sắp danh sách cây (có parent_id) theo thứ tự cha trước con, kèm độ sâu để thụt lề. */
export function flattenTree<T extends { id: number; parent_id: number | null }>(items: T[]): (T & { depth: number })[] {
  const ids = new Set(items.map((i) => i.id))
  const children = new Map<number | null, T[]>()
  for (const it of items) {
    // cha đã bị xoá/không có trong danh sách => coi như gốc
    const p = it.parent_id !== null && ids.has(it.parent_id) ? it.parent_id : null
    children.set(p, [...(children.get(p) ?? []), it])
  }
  const out: (T & { depth: number })[] = []
  const walk = (parent: number | null, depth: number) => {
    for (const c of children.get(parent) ?? []) {
      out.push({ ...c, depth })
      walk(c.id, depth + 1)
    }
  }
  walk(null, 0)
  return out
}

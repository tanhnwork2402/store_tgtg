import { api, ApiError, queryString } from '@/lib/api'

// ---------------------------------------------------------------- Văn bản in (khớp backend internal/report/doc.go)

export type Align = 'left' | 'center' | 'right'
export type Line = { text: string; bold?: boolean; italic?: boolean; underline?: boolean; align?: Align; size?: number }
export type Field = { label: string; value: string; width: number }
export type Cell = { text: string; num?: number; span?: number; align?: Align; bold?: boolean; italic?: boolean }
export type Row = { cells: Cell[]; kind?: 'group' | 'total' }
export type Table = {
  cols: { width: number; align?: Align }[]
  head: Cell[][]
  rows: Row[] | null
  font_size?: number
  head_italic?: boolean
}
export type SignCol = { title: string[] | null; note?: string; name?: string }
export type Header = {
  left: Line[] | null
  center?: Line[] | null
  right: Line[] | null
  rule_left?: boolean
  rule_right?: boolean
}
export type Block = {
  type: 'header' | 'text' | 'fields' | 'table' | 'signatures' | 'split' | 'spacer'
  header?: Header
  lines?: Line[]
  fields?: Field[][]
  table?: Table
  signatures?: { cols: SignCol[]; gap: number }
  split?: { width: number; blocks: Block[] }[]
  space?: number
}
export type ReportDoc = {
  key: string
  title: string
  page: { size: 'A4' | 'A5'; landscape: boolean; two_up: boolean; copy_labels?: string[] }
  blocks: Block[]
  page_numbers: boolean
}

// ---------------------------------------------------------------- Các báo cáo

export type ReportKey = 'goods-summary' | 'price-list' | 'purchase-proposal' | 'delivery-list' | 'cooked-stats' | 'revenue'
export type ReportParams = {
  from?: string
  to?: string
  location_id?: number | null
  type?: string
  date?: string
  hide_zero?: boolean
  period?: 'month' | 'quarter' | 'year'
  year?: number
  month?: number
  quarter?: number
  detail?: boolean
}

/** Tham số gửi lên (bỏ giá trị rỗng). */
export function reportQuery(p: ReportParams, format?: 'pdf' | 'xlsx'): string {
  return queryString({
    from: p.from,
    to: p.to,
    location_id: p.location_id ?? undefined,
    type: p.type,
    date: p.date,
    hide_zero: p.hide_zero ? 1 : undefined,
    period: p.period,
    year: p.year,
    month: p.month,
    quarter: p.quarter,
    detail: p.detail ? 1 : undefined,
    format,
  })
}

// ---------------------------------------------------------------- Cấu hình in

export type Signer = { title: string; note: string; name: string; auto: boolean }
export type ReportConfig = {
  agency: string
  unit: string
  team: string
  place: string
  form_code: string
  zones: string[]
  signers: Record<string, Signer[]>
}

export const reportKeys = {
  all: ['reports'] as const,
  doc: (key: string, q: string) => ['reports', 'doc', key, q] as const,
  order: (id: number) => ['reports', 'order', id] as const,
  config: ['reports', 'config'] as const,
}

export const reportsApi = {
  doc: (key: ReportKey, p: ReportParams) => api.get<ReportDoc>(`/reports/${key}${reportQuery(p)}`),
  order: (id: number) => api.get<ReportDoc>(`/reports/orders/${id}`),
  config: () => api.get<ReportConfig>('/reports/config'),
  saveConfig: (c: ReportConfig) => api.put<ReportConfig>('/reports/config', c),
}

// ---------------------------------------------------------------- Tải file PDF / Excel

/** Lấy tên file từ Content-Disposition (ưu tiên filename*=UTF-8''... có dấu). */
export function fileNameFrom(header: string | null, fallback: string): string {
  if (!header) return fallback
  const star = /filename\*=UTF-8''([^;]+)/i.exec(header)
  if (star) {
    try {
      return decodeURIComponent(star[1])
    } catch {
      /* tên hỏng: dùng tên không dấu */
    }
  }
  const plain = /filename="([^"]+)"/i.exec(header)
  return plain ? plain[1] : fallback
}

/** Tải file từ API (cookie đăng nhập) rồi lưu về máy. Lỗi => ném ApiError như api.get. */
export async function downloadFile(path: string, fallbackName: string): Promise<string> {
  let res: Response
  try {
    res = await fetch(`/api${path}`, { credentials: 'same-origin', headers: { 'X-Requested-With': 'XMLHttpRequest' } })
  } catch {
    throw new ApiError(0, 'NETWORK_ERROR', 'Không kết nối được máy chủ ứng dụng')
  }
  if (!res.ok) {
    const data = (await res.json().catch(() => null)) as { error?: { code?: string; message?: string } } | null
    throw new ApiError(
      res.status,
      data?.error?.code ?? 'HTTP_' + res.status,
      data?.error?.message ?? `Lỗi máy chủ (${res.status})`,
    )
  }
  const blob = await res.blob()
  const name = fileNameFrom(res.headers.get('Content-Disposition'), fallbackName)
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = name
  document.body.appendChild(a)
  a.click()
  a.remove()
  setTimeout(() => URL.revokeObjectURL(url), 1000)
  return name
}

import type { ReportKey, ReportParams } from './api'

/** Bộ lọc mỗi báo cáo cần. */
export type ParamKind =
  'range' | 'location' | 'location-required' | 'order-type' | 'price-type' | 'date' | 'hide-zero' | 'period' | 'detail'

export type ReportDef = {
  key: ReportKey
  title: string
  sample: string
  description: string
  params: ParamKind[]
}

export const REPORTS: ReportDef[] = [
  {
    key: 'revenue',
    title: 'Báo cáo doanh thu theo kỳ',
    sample: 'Tháng / quý / năm',
    description:
      'Doanh thu, số phiếu theo ngày (tháng), theo tháng (quý), theo tháng và quý (năm); theo đơn vị, loại hàng; tuỳ chọn chi tiết từng mặt hàng.',
    params: ['period', 'location', 'price-type', 'detail'],
  },
  {
    key: 'goods-summary',
    title: 'Bảng kê hàng hoá căn tin',
    sample: 'Mẫu 1, 2',
    description:
      'Số lượng hàng tổng hợp đã bán theo nhà cung cấp, có quy đổi (thùng, lốc...). Chọn tất cả đơn vị = "Phiếu tổng hợp hàng hoá căn tin".',
    params: ['range', 'location', 'hide-zero'],
  },
  {
    key: 'price-list',
    title: 'Bảng niêm yết giá bán',
    sample: 'Mẫu 3',
    description: 'Giá bán đang áp dụng tại ngày lập, chia nhóm I, II, III theo loại hàng.',
    params: ['date', 'price-type'],
  },
  {
    key: 'purchase-proposal',
    title: 'Báo cáo đề xuất mua hàng hộ',
    sample: 'Mẫu 4',
    description: 'Tổng hợp số lượng bán hàng phiếu tổng hợp, giá mua, thành tiền và số tiền bằng chữ.',
    params: ['range', 'location'],
  },
  {
    key: 'delivery-list',
    title: 'Bảng kê giao hàng phiếu',
    sample: 'Mẫu 6, 7, 9, 10',
    description: 'Danh sách phiếu để giao quà và ký nhận. Trung tâm có cột Khu và bảng đếm phiếu theo khu (điền tay).',
    params: ['range', 'location-required', 'order-type'],
  },
  {
    key: 'cooked-stats',
    title: 'Thống kê thực phẩm nấu chín đã bán',
    sample: 'Mẫu 11',
    description: 'Món đã bán theo từng quán: số lượng, đơn giá, thành tiền, cộng từng quán, tổng số phiếu.',
    params: ['range', 'location', 'hide-zero'],
  },
]

export const reportDef = (key: string | null | undefined) => REPORTS.find((r) => r.key === key)

/** Đọc tham số báo cáo từ URL (?from=&to=&location_id=&type=&date=&hide_zero=1). */
export function paramsFromSearch(sp: URLSearchParams, today: string): ReportParams {
  const loc = Number(sp.get('location_id'))
  return {
    from: sp.get('from') || today,
    to: sp.get('to') || today,
    location_id: Number.isInteger(loc) && loc > 0 ? loc : null,
    type: sp.get('type') || undefined,
    date: sp.get('date') || today,
    hide_zero: sp.get('hide_zero') === '1',
    period: (['month', 'quarter', 'year'] as const).find((x) => x === sp.get('period')) ?? 'month',
    year: intIn(sp.get('year'), 2000, 2100) ?? Number(today.slice(0, 4)),
    month: intIn(sp.get('month'), 1, 12) ?? Number(today.slice(5, 7)),
    quarter: intIn(sp.get('quarter'), 1, 4) ?? Math.floor((Number(today.slice(5, 7)) - 1) / 3) + 1,
    detail: sp.get('detail') === '1',
  }
}

function intIn(v: string | null, lo: number, hi: number): number | undefined {
  const n = Number(v)
  return v && Number.isInteger(n) && n >= lo && n <= hi ? n : undefined
}

/** Chỉ giữ tham số báo cáo dùng tới (để URL và tên file gọn). */
export function paramsFor(def: ReportDef, p: ReportParams): ReportParams {
  const has = (k: ParamKind) => def.params.includes(k)
  return {
    from: has('range') ? p.from : undefined,
    to: has('range') ? p.to : undefined,
    location_id: has('location') || has('location-required') ? p.location_id : undefined,
    type:
      has('order-type') || (has('price-type') && def.key !== 'revenue')
        ? p.type || 'TH'
        : has('price-type')
          ? p.type || 'ALL'
          : undefined,
    date: has('date') ? p.date : undefined,
    hide_zero: has('hide-zero') ? p.hide_zero : undefined,
    period: has('period') ? p.period : undefined,
    year: has('period') ? p.year : undefined,
    month: has('period') && p.period === 'month' ? p.month : undefined,
    quarter: has('period') && p.period === 'quarter' ? p.quarter : undefined,
    detail: has('detail') ? p.detail : undefined,
  }
}

/** Lỗi bộ lọc phía máy khách (backend vẫn kiểm tra lại). */
export function paramsError(def: ReportDef, p: ReportParams): string | null {
  const iso = /^\d{4}-\d{2}-\d{2}$/
  if (def.params.includes('range')) {
    if (!p.from || !iso.test(p.from) || !p.to || !iso.test(p.to)) return 'Chọn từ ngày, đến ngày'
    if (p.from > p.to) return 'Đến ngày phải sau hoặc bằng từ ngày'
  }
  if (def.params.includes('date') && (!p.date || !iso.test(p.date))) return 'Chọn ngày lập'
  if (def.params.includes('location-required') && !p.location_id) return 'Chọn chi nhánh / trung tâm'
  return null
}

/** Khoảng ngày nhanh: tháng của ngày `today` (ISO), offset = -1 là tháng trước. Trả [từ, đến] (đến ≤ hôm nay). */
export function monthRange(today: string, offset = 0): [string, string] {
  const [y, m] = today.split('-').map(Number)
  const first = new Date(Date.UTC(y, m - 1 + offset, 1))
  const last = new Date(Date.UTC(y, m + offset, 0))
  const iso = (d: Date) => d.toISOString().slice(0, 10)
  const end = iso(last) > today ? today : iso(last)
  return [iso(first), end]
}

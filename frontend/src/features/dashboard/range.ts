/** Khoảng ngày nhanh cho bảng điều khiển. Ngày dạng ISO "YYYY-MM-DD" (giờ VN), đến ngày không vượt hôm nay. */

export type PresetKey = 'today' | 'yesterday' | '7d' | '30d' | 'month' | 'last-month' | 'quarter' | 'year' | 'last-year'

export const PRESETS: { key: PresetKey; label: string }[] = [
  { key: 'today', label: 'Hôm nay' },
  { key: 'yesterday', label: 'Hôm qua' },
  { key: '7d', label: '7 ngày' },
  { key: '30d', label: '30 ngày' },
  { key: 'month', label: 'Tháng này' },
  { key: 'last-month', label: 'Tháng trước' },
  { key: 'quarter', label: 'Quý này' },
  { key: 'year', label: 'Năm nay' },
  { key: 'last-year', label: 'Năm trước' },
]

const iso = (d: Date) => d.toISOString().slice(0, 10)
const utc = (y: number, m: number, d: number) => new Date(Date.UTC(y, m, d))

export function presetRange(key: PresetKey, today: string): [string, string] {
  const [y, m, d] = today.split('-').map(Number)
  const t = utc(y, m - 1, d)
  const shift = (days: number) => iso(new Date(t.getTime() + days * 86400000))
  switch (key) {
    case 'today':
      return [today, today]
    case 'yesterday':
      return [shift(-1), shift(-1)]
    case '7d':
      return [shift(-6), today]
    case '30d':
      return [shift(-29), today]
    case 'month':
      return [iso(utc(y, m - 1, 1)), today]
    case 'last-month':
      return [iso(utc(y, m - 2, 1)), iso(utc(y, m - 1, 0))]
    case 'quarter':
      return [iso(utc(y, Math.floor((m - 1) / 3) * 3, 1)), today]
    case 'year':
      return [iso(utc(y, 0, 1)), today]
    case 'last-year':
      return [iso(utc(y - 1, 0, 1)), iso(utc(y - 1, 11, 31))]
  }
}

/** Preset nào khớp khoảng đang chọn (để tô nút). */
export function matchPreset(from: string, to: string, today: string): PresetKey | null {
  return (
    PRESETS.find((p) => {
      const [f, t] = presetRange(p.key, today)
      return f === from && t === to
    })?.key ?? null
  )
}

/** Tiền gọn cho trục biểu đồ: 1.250.000 => "1,25tr"; 35.000 => "35k". */
export function compactMoney(v: number): string {
  const abs = Math.abs(v)
  const fmt = (n: number) => n.toLocaleString('vi-VN', { maximumFractionDigits: 2 })
  if (abs >= 1e9) return fmt(v / 1e9) + 'tỷ'
  if (abs >= 1e6) return fmt(v / 1e6) + 'tr'
  if (abs >= 1e3) return fmt(v / 1e3) + 'k'
  return String(v)
}

/** % thay đổi so với kỳ trước; null khi kỳ trước = 0. */
export function changePct(cur: number, prev: number): number | null {
  if (!prev) return null
  return ((cur - prev) / prev) * 100
}

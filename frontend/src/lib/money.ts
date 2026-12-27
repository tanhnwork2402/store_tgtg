/** Giá lớn nhất cho phép nhập (12 chữ số). */
export const MAX_MONEY = 999_999_999_999

const MULTIPLIER: Record<string, number> = {
  k: 1_000,
  n: 1_000,
  ng: 1_000,
  nghìn: 1_000,
  ngàn: 1_000,
  tr: 1_000_000,
  m: 1_000_000,
  triệu: 1_000_000,
}

/**
 * Đọc giá gõ tắt (đơn vị đồng). Trả về null nếu không hiểu.
 * - "35.000", "35000"      => 35.000 (dấu . , là phân cách hàng nghìn)
 * - "35" (số < 1000)        => 35.000 (gõ nhanh theo nghìn đồng)
 * - "35k", "35n", "35 nghìn" => 35.000; "35k5" => 35.500; "2,5k" => 2.500
 * - "1tr2", "1.2tr", "1,2 triệu", "1m2" => 1.200.000
 * - "500đ", "500d"          => 500 (giữ nguyên, dùng khi giá thật sự dưới 1.000 đồng)
 */
export function parseMoney(input: string): number | null {
  const t = input.trim().toLowerCase().replace(/\s+/g, '')
  if (t === '') return 0

  // Giá nguyên văn: có hậu tố đ/d
  const exact = /^([\d.,]+)(đ|d|vnd|vnđ)$/.exec(t)
  if (exact) return capped(Number(exact[1].replace(/[.,]/g, '')))

  // Số + hậu tố nhân (k, tr...) + phần lẻ viết liền sau (1tr2 = 1,2 triệu)
  const short = /^(\d+(?:[.,]\d+)?)(nghìn|ngàn|triệu|ng|tr|k|n|m)(\d*)$/.exec(t)
  if (short) {
    const mul = MULTIPLIER[short[2]]
    const tail = short[3]
    if (tail && /[.,]/.test(short[1])) return null // "1.2tr5" mơ hồ
    const num = Number(short[1].replace(',', '.') + (tail ? `.${tail}` : ''))
    return capped(Math.round(num * mul))
  }

  // Số trơn: . và , là dấu phân cách hàng nghìn
  if (/^\d{1,3}([.,]\d{3})+$/.test(t) || /^\d+$/.test(t)) {
    const n = Number(t.replace(/[.,]/g, ''))
    // chỉ tự nhân 1000 khi gõ trơn (không có dấu phân cách), ví dụ "35" => 35.000
    return capped(/^\d+$/.test(t) && n > 0 && n < 1000 ? n * 1000 : n)
  }
  return null
}

function capped(n: number): number | null {
  return Number.isFinite(n) && n >= 0 && n <= MAX_MONEY ? n : null
}

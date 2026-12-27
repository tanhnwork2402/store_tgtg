// Tiện ích cho phiếu: đọc số tiền bằng chữ, ngày tháng, ngày sinh, quy đổi số lượng.

const DIGITS = ['không', 'một', 'hai', 'ba', 'bốn', 'năm', 'sáu', 'bảy', 'tám', 'chín']
const GROUPS = ['', ' nghìn', ' triệu', ' tỷ']

/** Đọc 1 nhóm 3 chữ số. full = đọc đủ "không trăm" (nhóm không đứng đầu). */
function readGroup(n: number, full: boolean): string {
  const h = Math.floor(n / 100)
  const t = Math.floor((n % 100) / 10)
  const u = n % 10
  const parts: string[] = []
  if (h > 0 || full) parts.push(`${DIGITS[h]} trăm`)
  if (t === 0) {
    if (u > 0 && (h > 0 || full)) parts.push('lẻ')
  } else if (t === 1) {
    parts.push('mười')
  } else {
    parts.push(`${DIGITS[t]} mươi`)
  }
  if (u > 0) {
    if (u === 1 && t >= 2) parts.push('mốt')
    else if (u === 5 && t >= 1) parts.push('lăm')
    else parts.push(DIGITS[u])
  }
  return parts.join(' ')
}

/** 322500 => "Ba trăm hai mươi hai nghìn năm trăm đồng". Dùng in "Số tiền bằng chữ". */
export function moneyToWords(amount: number): string {
  let n = Math.floor(Math.abs(amount))
  if (n === 0) return 'Không đồng'
  const groups: number[] = []
  while (n > 0) {
    groups.push(n % 1000)
    n = Math.floor(n / 1000)
  }
  const words: string[] = []
  for (let i = groups.length - 1; i >= 0; i--) {
    const g = groups[i]
    if (g === 0) {
      // nhóm tỷ vẫn phải đọc khi số rất lớn (1.000.000.000.000 = "một nghìn tỷ")
      if (i % 3 === 0 && i > 0 && words.length > 0) words.push('tỷ')
      continue
    }
    const unit = i === 0 ? '' : i % 3 === 0 ? ' tỷ' : GROUPS[i % 3]
    words.push(readGroup(g, i < groups.length - 1) + unit)
  }
  const s = words.join(' ').replace(/\s+/g, ' ').trim() + ' đồng'
  return s.charAt(0).toUpperCase() + s.slice(1)
}

/** "2026-12-10" => "10/12/2026". */
export function formatDate(iso: string | null | undefined): string {
  if (!iso) return '—'
  const [y, m, d] = iso.slice(0, 10).split('-')
  return d && m && y ? `${d}/${m}/${y}` : '—'
}

/** Ngày hôm nay theo giờ Việt Nam, dạng YYYY-MM-DD (khớp order.Today ở backend). */
export function todayISO(now = new Date()): string {
  const vn = new Date(now.getTime() + 7 * 3600_000)
  return vn.toISOString().slice(0, 10)
}

/**
 * Ô "ngày sinh" nhận cả ngày đầy đủ (12/3/1990, 12-03-1990) lẫn chỉ năm (1990).
 * Trả về null nếu không đọc được.
 */
/** "12/3/2026" (hoặc 12-3-2026, 12.3.2026) => "2026-03-12"; sai => null. */
export function parseDateVi(text: string): string | null {
  const m = text.trim().match(/^(\d{1,2})[/.-](\d{1,2})[/.-](\d{4})$/)
  if (!m) return null
  const [d, mo, y] = [Number(m[1]), Number(m[2]), Number(m[3])]
  const dt = new Date(Date.UTC(y, mo - 1, d))
  if (dt.getUTCFullYear() !== y || dt.getUTCMonth() !== mo - 1 || dt.getUTCDate() !== d) return null
  return `${y}-${String(mo).padStart(2, '0')}-${String(d).padStart(2, '0')}`
}

export function parseBirth(text: string): { birth_date: string; birth_year: number | null } | null {
  const s = text.trim()
  if (s === '') return { birth_date: '', birth_year: null }
  if (/^\d{4}$/.test(s)) return { birth_date: '', birth_year: Number(s) }
  const iso = parseDateVi(s)
  return iso ? { birth_date: iso, birth_year: Number(iso.slice(0, 4)) } : null
}

/** Hiển thị ngày sinh: có ngày đầy đủ thì dd/mm/yyyy, không thì năm sinh. */
export function formatBirth(date: string | null | undefined, year: number | null | undefined): string {
  if (date) return formatDate(date)
  return year ? String(year) : ''
}

/** Tách số lượng (đơn vị nhỏ) thành đơn vị lớn + phần lẻ: 65 gói, thùng 30 => [2, 5]. */
export function splitQuantity(qty: number, rate: number): [number, number] {
  if (rate <= 1) return [0, qty]
  return [Math.floor(qty / rate), qty % rate]
}

const LIST_SEARCH_KEY = 'tgtg.orders.listSearch'

/** Ghi nhớ bộ lọc danh sách phiếu (trong phiên trình duyệt) để nút "Quay lại" giữ nguyên bộ lọc. */
export function rememberOrdersList(search: string) {
  try {
    sessionStorage.setItem(LIST_SEARCH_KEY, search)
  } catch {
    // trình duyệt chặn sessionStorage: bỏ qua, quay lại danh sách không lọc
  }
}

/** Đường dẫn danh sách phiếu kèm bộ lọc lần trước. */
export function ordersListPath(): string {
  let s = ''
  try {
    s = sessionStorage.getItem(LIST_SEARCH_KEY) ?? ''
  } catch {
    // như trên
  }
  return s ? `/orders?${s}` : '/orders'
}

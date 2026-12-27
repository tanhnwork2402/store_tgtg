/** Định dạng ngày giờ kiểu Việt Nam: 10/12/2026 14:05. */
export function formatDateTime(iso: string | null | undefined): string {
  if (!iso) return '—'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return '—'
  return d.toLocaleString('vi-VN', { day: '2-digit', month: '2-digit', year: 'numeric', hour: '2-digit', minute: '2-digit' })
}

/** Lấy 2 chữ cái đầu của họ tên để làm avatar: "Nguyễn Văn An" => "VA". */
export function initials(name: string): string {
  const parts = name.trim().split(/\s+/)
  return ((parts.at(-2)?.[0] ?? '') + (parts.at(-1)?.[0] ?? '')).toUpperCase()
}

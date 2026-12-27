/** Bộ màu nhấn cho icon/thẻ (nền nhạt + chữ đậm cùng tông). */
export const TONES = {
  blue: 'bg-blue-50 text-blue-600',
  emerald: 'bg-emerald-50 text-emerald-600',
  amber: 'bg-amber-50 text-amber-600',
  rose: 'bg-rose-50 text-rose-600',
  violet: 'bg-violet-50 text-violet-600',
} as const

export type Tone = keyof typeof TONES

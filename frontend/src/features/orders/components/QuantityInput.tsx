import { Input } from '@/components/ui/input'
import { cn } from '@/lib/utils'

import { splitQuantity } from '../helpers'

/**
 * Nhập số lượng. Hàng có đơn vị lớn (Thùng 30 gói) => 2 ô "thùng" + "gói"; giá trị luôn là tổng theo đơn vị nhỏ.
 * Ô đơn vị nhỏ có id `${id}-small`.
 */
export function QuantityInput({
  id,
  value,
  onChange,
  small,
  large,
  rate,
  invalid,
}: {
  id?: string
  value: number
  onChange: (v: number) => void
  small: string
  large: string | null
  rate: number
  invalid?: boolean
}) {
  const num = (s: string) => Math.min(Number(s.replace(/\D/g, '').slice(0, 7) || 0), 1_000_000)
  const box = (v: number, set: (n: number) => void, unit: string, boxId?: string) => (
    <label className="flex items-center gap-1">
      <Input
        id={boxId}
        inputMode="numeric"
        value={v || ''}
        placeholder="0"
        onChange={(e) => set(num(e.target.value))}
        onFocus={(e) => e.target.select()}
        aria-invalid={invalid || undefined}
        className={cn('h-8 w-16 px-2 text-right tabular-nums')}
      />
      <span className="text-xs whitespace-nowrap text-muted-foreground">{unit.toLowerCase()}</span>
    </label>
  )
  if (!large || rate <= 1) return box(value, onChange, small, id)
  const [big, rest] = splitQuantity(value, rate)
  return (
    <div className="flex items-center gap-2">
      {box(big, (b) => onChange(b * rate + rest), large, id)}
      {box(rest, (r) => onChange(big * rate + r), small, id && `${id}-small`)}
    </div>
  )
}

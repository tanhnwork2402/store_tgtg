import { useState } from 'react'

import { Input } from '@/components/ui/input'
import { parseMoney } from '@/lib/money'
import { cn } from '@/lib/utils'

const fmt = (v: number) => (v ? v.toLocaleString('vi-VN') : '')

/**
 * Ô nhập tiền, giá trị là số nguyên (đồng). Hỗ trợ gõ tắt (xem `parseMoney`): 35 / 35k => 35.000,
 * 1tr2 => 1.200.000, 500đ => 500. Khi đang gõ hiện dòng "= 35.000 ₫" để người dùng thấy giá sẽ lưu;
 * rời ô thì hiện lại giá đã hiểu (gõ sai thì quay về giá trước đó).
 */
export function MoneyInput({
  value,
  onChange,
  id,
  disabled,
  autoFocus,
  invalid,
}: {
  value: number
  onChange: (v: number) => void
  id?: string
  disabled?: boolean
  autoFocus?: boolean
  invalid?: boolean
}) {
  const [text, setText] = useState<string | null>(null) // null = không đang gõ, hiện theo value
  const parsed = text === null ? value : parseMoney(text)
  const shorthand = text !== null && text.trim() !== '' && (parsed === null || text.trim() !== fmt(parsed))

  return (
    <div className="grid gap-1">
      <div className="relative">
        <Input
          id={id}
          inputMode="decimal"
          autoComplete="off"
          disabled={disabled}
          autoFocus={autoFocus}
          aria-invalid={invalid || (text !== null && parsed === null) || undefined}
          className="pr-8 text-right tabular-nums"
          value={text ?? fmt(value)}
          placeholder="VD 35k, 1tr2"
          onFocus={(e) => {
            setText(fmt(value))
            e.target.select()
          }}
          onChange={(e) => {
            const t = e.target.value.slice(0, 24)
            setText(t)
            const v = parseMoney(t)
            if (v !== null) onChange(v)
          }}
          onBlur={() => setText(null)}
        />
        <span className="pointer-events-none absolute top-1/2 right-3 -translate-y-1/2 text-sm text-muted-foreground">₫</span>
      </div>
      {shorthand && (
        <p aria-live="polite" className={cn('text-right text-xs', parsed === null ? 'text-destructive' : 'text-primary')}>
          {parsed === null ? 'Không hiểu giá này (VD: 35000, 35k, 1tr2, 500đ)' : `= ${parsed.toLocaleString('vi-VN')} ₫`}
        </p>
      )}
    </div>
  )
}

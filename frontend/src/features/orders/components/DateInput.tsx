import { useState } from 'react'
import { CalendarDays } from 'lucide-react'
import { vi } from 'react-day-picker/locale'

import { Button } from '@/components/ui/button'
import { Calendar } from '@/components/ui/calendar'
import { Input } from '@/components/ui/input'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { cn } from '@/lib/utils'

import { formatDate, parseDateVi } from '../helpers'

/** Giá trị form khi người dùng gõ ngày chưa hợp lệ (schema báo lỗi "dd/mm/yyyy"). */
export const INVALID_DATE = 'invalid'

/** Giới hạn tháng/năm trong ô chọn của lịch. */
const FIRST_MONTH = new Date(1900, 0)
const LAST_MONTH = new Date(2100, 11)

/** "YYYY-MM-DD" -> Date theo giờ máy (00:00), không qua UTC để khỏi lệch 1 ngày. */
function isoToDate(iso: string): Date | undefined {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(iso)
  return m ? new Date(Number(m[1]), Number(m[2]) - 1, Number(m[3])) : undefined
}

function dateToIso(d: Date): string {
  const p = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`
}

/**
 * Ô ngày kiểu Việt Nam dd/mm/yyyy: gõ trực tiếp hoặc bấm nút lịch để chọn (ô ngày gốc của trình duyệt hiện
 * mm/dd/yyyy nếu Windows/Chrome để tiếng Anh => dễ nhầm ngày với tháng).
 * Giá trị ra: "YYYY-MM-DD", "" (trống) hoặc INVALID_DATE. `max` (ISO) khoá các ngày sau đó trên lịch.
 */
export function DateInput({
  id,
  value,
  onChange,
  invalid,
  max,
  className,
}: {
  id?: string
  value: string
  onChange: (iso: string) => void
  invalid?: boolean
  max?: string
  className?: string
}) {
  const shown = value && value !== INVALID_DATE ? formatDate(value) : ''
  const [text, setText] = useState(shown)
  const [open, setOpen] = useState(false)
  // giá trị đổi từ bên ngoài (đặt lại form, chọn bộ lọc) => hiện theo
  const [lastValue, setLastValue] = useState(value)
  if (value !== lastValue) {
    setLastValue(value)
    if (value !== INVALID_DATE && parseDateVi(text) !== value) setText(shown)
  }

  const emit = (next: string, t: string) => {
    setText(t)
    setLastValue(next)
    onChange(next)
  }

  const selected = isoToDate(value)
  const maxDate = max ? isoToDate(max) : undefined
  return (
    <div className={cn('relative', className)}>
      <Input
        id={id}
        value={text}
        inputMode="numeric"
        placeholder="dd/mm/yyyy"
        autoComplete="off"
        aria-invalid={invalid || undefined}
        className="pr-9 tabular-nums"
        onChange={(e) => {
          const t = e.target.value
          const iso = parseDateVi(t)
          emit(iso ?? (t.trim() === '' ? '' : INVALID_DATE), t)
        }}
      />
      <Popover open={open} onOpenChange={setOpen}>
        <PopoverTrigger asChild>
          <Button
            type="button"
            variant="ghost"
            size="icon"
            className="absolute top-1/2 right-0.5 size-8 -translate-y-1/2 text-muted-foreground"
            aria-label="Chọn ngày trên lịch"
            tabIndex={-1}
          >
            <CalendarDays className="size-4" />
          </Button>
        </PopoverTrigger>
        <PopoverContent className="w-auto p-0" align="end">
          <Calendar
            mode="single"
            locale={vi}
            captionLayout="dropdown"
            formatters={{ formatWeekdayName: (d) => (d.getDay() === 0 ? 'CN' : `T${d.getDay() + 1}`) }}
            selected={selected}
            defaultMonth={selected ?? maxDate}
            startMonth={FIRST_MONTH}
            endMonth={maxDate ?? LAST_MONTH}
            disabled={maxDate ? { after: maxDate } : undefined}
            onSelect={(d) => {
              if (!d) return
              const iso = dateToIso(d)
              emit(iso, formatDate(iso))
              setOpen(false)
            }}
            autoFocus
          />
        </PopoverContent>
      </Popover>
    </div>
  )
}

/**
 * Ô "ngày đầy đủ HOẶC chỉ năm" (ngày sinh, ngày cấp giấy tờ): gõ "1/12/2002" hoặc "2002", hay bấm nút lịch để chọn ngày.
 * Giá trị là đúng chữ người dùng gõ (schema đọc bằng parseBirth); chọn trên lịch thì điền dd/mm/yyyy.
 * Chỉ có năm thì lịch mở sẵn ở tháng 1 của năm đó.
 */
export function DateOrYearInput({
  id,
  value,
  onChange,
  onBlur,
  invalid,
  max,
  placeholder = 'dd/mm/yyyy hoặc yyyy',
  className,
}: {
  id?: string
  value: string
  onChange: (text: string) => void
  onBlur?: () => void
  invalid?: boolean
  max?: string
  placeholder?: string
  className?: string
}) {
  const [open, setOpen] = useState(false)
  const t = value.trim()
  const iso = parseDateVi(t)
  const selected = iso ? isoToDate(iso) : undefined
  const yearOnly = /^\d{4}$/.test(t) ? Number(t) : null
  const maxDate = max ? isoToDate(max) : undefined
  const month = selected ?? (yearOnly && yearOnly >= 1900 && yearOnly <= 2100 ? new Date(yearOnly, 0) : maxDate)
  return (
    <div className={cn('relative', className)}>
      <Input
        id={id}
        value={value}
        inputMode="numeric"
        placeholder={placeholder}
        autoComplete="off"
        aria-invalid={invalid || undefined}
        className="pr-9 tabular-nums"
        onChange={(e) => onChange(e.target.value)}
        onBlur={onBlur}
      />
      <Popover open={open} onOpenChange={setOpen}>
        <PopoverTrigger asChild>
          <Button
            type="button"
            variant="ghost"
            size="icon"
            className="absolute top-1/2 right-0.5 size-8 -translate-y-1/2 text-muted-foreground"
            aria-label="Chọn ngày trên lịch"
            tabIndex={-1}
          >
            <CalendarDays className="size-4" />
          </Button>
        </PopoverTrigger>
        <PopoverContent className="w-auto p-0" align="end">
          <Calendar
            mode="single"
            locale={vi}
            captionLayout="dropdown"
            formatters={{ formatWeekdayName: (d) => (d.getDay() === 0 ? 'CN' : `T${d.getDay() + 1}`) }}
            selected={selected}
            defaultMonth={month}
            startMonth={FIRST_MONTH}
            endMonth={maxDate ?? LAST_MONTH}
            disabled={maxDate ? { after: maxDate } : undefined}
            onSelect={(d) => {
              if (!d) return
              onChange(formatDate(dateToIso(d)))
              setOpen(false)
            }}
            autoFocus
          />
        </PopoverContent>
      </Popover>
    </div>
  )
}

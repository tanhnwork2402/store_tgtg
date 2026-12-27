import type { ReactNode } from 'react'
import type { LucideIcon } from 'lucide-react'

import { Card } from '@/components/ui/card'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { RES, useCatalog, type Relationship, type Supplier } from '@/features/catalog/api'
import { cn } from '@/lib/utils'

import { GENDER_LABEL, ID_DOC_LABEL } from '../api'

/** Khối nội dung trên form phiếu: tiêu đề có icon + lưới các ô nhập. */
export function Section({
  title,
  icon: Icon,
  aside,
  className,
  children,
}: {
  title: string
  icon: LucideIcon
  aside?: ReactNode
  className?: string
  children: ReactNode
}) {
  return (
    <Card className={cn('gap-0 overflow-visible py-0', className)}>
      <div className="flex items-center justify-between gap-2 border-b px-4 py-3">
        <h2 className="flex items-center gap-2 text-sm font-semibold">
          <Icon className="size-4 text-primary" /> {title}
        </h2>
        {aside}
      </div>
      <div className="p-4">{children}</div>
    </Card>
  )
}

type SelectProps = { id?: string; value: string; onChange: (v: string) => void; invalid?: boolean; placeholder?: string }

function EnumSelect({
  id,
  value,
  onChange,
  invalid,
  placeholder = 'Chọn',
  options,
}: SelectProps & { options: Record<string, string> }) {
  return (
    <Select value={value || ''} onValueChange={onChange}>
      <SelectTrigger id={id} className="w-full" aria-invalid={invalid || undefined}>
        <SelectValue placeholder={placeholder} />
      </SelectTrigger>
      <SelectContent>
        {Object.entries(options).map(([k, label]) => (
          <SelectItem key={k} value={k}>
            {label}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  )
}

export const GenderSelect = (p: SelectProps) => <EnumSelect {...p} options={GENDER_LABEL} />
export const DocTypeSelect = (p: SelectProps) => <EnumSelect {...p} options={ID_DOC_LABEL} />

/** Chọn quan hệ với người TGTG (danh mục đang dùng; giữ mục đang chọn dù đã ẩn). */
export function RelationshipSelect({
  id,
  value,
  onChange,
  invalid,
}: {
  id?: string
  value: number | null
  onChange: (v: number) => void
  invalid?: boolean
}) {
  const list = useCatalog<Relationship>(RES.relationships)
  const items = (list.data ?? []).filter((r) => r.is_active || r.id === value)
  return (
    <Select value={value === null ? '' : String(value)} onValueChange={(v) => onChange(Number(v))}>
      <SelectTrigger id={id} className="w-full" aria-invalid={invalid || undefined}>
        <SelectValue placeholder="Chọn quan hệ" />
      </SelectTrigger>
      <SelectContent>
        {items.map((r) => (
          <SelectItem key={r.id} value={String(r.id)}>
            {r.name}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  )
}

const NONE = '__none'

/** Chọn nơi mua cho 1 dòng hàng. */
export function SupplierSelect({
  value,
  onChange,
  invalid,
  allowNone,
}: {
  value: number | null
  onChange: (v: number | null) => void
  invalid?: boolean
  allowNone?: boolean
}) {
  const list = useCatalog<Supplier>(RES.suppliers)
  const items = (list.data ?? []).filter((s) => s.is_active || s.id === value)
  return (
    <Select
      value={value === null ? (allowNone ? NONE : undefined) : String(value)}
      onValueChange={(v) => onChange(v === NONE ? null : Number(v))}
    >
      <SelectTrigger className="h-8 w-full min-w-36" aria-invalid={invalid || undefined} aria-label="Nơi mua">
        <SelectValue placeholder="Chọn nơi mua" />
      </SelectTrigger>
      <SelectContent>
        {allowNone && <SelectItem value={NONE}>— Không ghi —</SelectItem>}
        {items.map((s) => (
          <SelectItem key={s.id} value={String(s.id)}>
            {s.name}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  )
}

import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'

import { flattenTree } from '../api'

const NONE = '__none'

/** Ô chọn mục cha trong cây (thụt lề theo cấp). excludeId: không cho chọn chính nó và con cháu của nó. */
export function ParentSelect<T extends { id: number; parent_id: number | null; name: string }>({
  id,
  items,
  value,
  onChange,
  excludeId,
  noneLabel,
  disabled,
  isDisabled,
  label = (x) => x.name,
}: {
  id?: string
  items: T[]
  value: number | null
  onChange: (v: number | null) => void
  excludeId?: number
  noneLabel: string
  disabled?: boolean
  isDisabled?: (item: T) => boolean
  label?: (item: T) => string
}) {
  const tree = flattenTree(items)
  // bỏ chính nó và toàn bộ nhánh con
  const blocked = new Set<number>()
  if (excludeId !== undefined) {
    blocked.add(excludeId)
    for (const it of tree) if (it.parent_id !== null && blocked.has(it.parent_id)) blocked.add(it.id)
  }
  const selected = value === null ? undefined : items.find((it) => it.id === value)
  // đang tải danh sách (chưa tìm thấy mục đã chọn) thì để trống, tránh nháy chữ "chưa chọn"
  const selectedLabel = selected ? label(selected) : value === null ? noneLabel : ''
  return (
    <Select
      value={value === null ? NONE : String(value)}
      onValueChange={(v) => onChange(v === NONE ? null : Number(v))}
      disabled={disabled}
    >
      {/* Tên dài: cắt bằng "…" trong ô (không tràn đè ô bên cạnh), rê chuột hiện đầy đủ. */}
      <SelectTrigger id={id} className="w-full min-w-0" title={selectedLabel}>
        <SelectValue className="min-w-0">
          <span className="min-w-0 truncate">{selectedLabel}</span>
        </SelectValue>
      </SelectTrigger>
      <SelectContent>
        <SelectItem value={NONE}>{noneLabel}</SelectItem>
        {tree
          .filter((it) => !blocked.has(it.id))
          .map((it) => (
            <SelectItem key={it.id} value={String(it.id)} disabled={isDisabled?.(it)}>
              <span style={{ paddingLeft: it.depth * 14 }}>{label(it)}</span>
            </SelectItem>
          ))}
      </SelectContent>
    </Select>
  )
}

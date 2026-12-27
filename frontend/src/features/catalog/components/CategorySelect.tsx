import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'

import { flattenTree, type Category } from '../api'

const ALL = '__all'

/**
 * Chọn loại hàng (cây, thụt lề).
 * - leafOnly: chỉ chọn được nhóm lá (khi gán cho hàng hoá); nhóm cha hiện mờ để thấy cấu trúc.
 * - allLabel: có mục "tất cả" (dùng làm bộ lọc), value = null.
 */
export function CategorySelect({
  id,
  categories,
  value,
  onChange,
  leafOnly,
  allLabel,
  className,
}: {
  id?: string
  categories: Category[]
  value: number | null
  onChange: (v: number | null) => void
  leafOnly?: boolean
  allLabel?: string
  className?: string
}) {
  const tree = flattenTree(categories.filter((c) => c.is_active || c.id === value))
  return (
    <Select value={value === null ? (allLabel ? ALL : '') : String(value)} onValueChange={(v) => onChange(v === ALL ? null : Number(v))}>
      <SelectTrigger id={id} className={className ?? 'w-full'}>
        <SelectValue placeholder="Chọn loại hàng" />
      </SelectTrigger>
      <SelectContent>
        {allLabel && <SelectItem value={ALL}>{allLabel}</SelectItem>}
        {tree.map((c) => (
          <SelectItem key={c.id} value={String(c.id)} disabled={leafOnly && !c.is_leaf}>
            <span style={{ paddingLeft: c.depth * 14 }} className={c.depth === 0 ? 'font-medium' : undefined}>
              {c.name}
            </span>
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  )
}

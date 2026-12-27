import { useState, type Ref } from 'react'
import { useQuery } from '@tanstack/react-query'
import { PackageSearch, Search } from 'lucide-react'

import { Input } from '@/components/ui/input'
import { catalogApi, formatMoney, type OrderType, type Product } from '@/features/catalog/api'
import { cn } from '@/lib/utils'
import { useDebounce } from '@/lib/useDebounce'

/**
 * Ô tìm hàng để thêm vào phiếu: gõ tên không dấu hoặc mã hàng, dùng ↑ ↓ để chọn, Enter để thêm.
 * Chỉ hiện hàng đang bán thuộc đúng loại phiếu.
 */
export function ProductPicker({
  orderType,
  onPick,
  ref,
}: {
  orderType: OrderType
  onPick: (p: Product) => void
  ref?: Ref<HTMLInputElement>
}) {
  {
    const [q, setQ] = useState('')
    const [open, setOpen] = useState(false)
    const [active, setActive] = useState(0)
    const query = useDebounce(q.trim(), 200)
    const list = useQuery({
      queryKey: ['catalog', 'products', 'picker', orderType, query],
      queryFn: () =>
        catalogApi.products({
          q: query,
          order_type: orderType,
          active: 1,
          page_size: 8,
        }),
      enabled: open,
      staleTime: 30_000,
    })
    const items = list.data?.items ?? []

    const pick = (p: Product | undefined) => {
      if (!p) return
      onPick(p)
      setQ('')
      setActive(0)
    }

    return (
      <div className="relative">
        <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground" />
        <Input
          ref={ref}
          value={q}
          onChange={(e) => {
            setQ(e.target.value)
            setActive(0)
            setOpen(true)
          }}
          onFocus={() => setOpen(true)}
          onBlur={() => setTimeout(() => setOpen(false), 150)}
          onKeyDown={(e) => {
            if (e.key === 'ArrowDown') {
              e.preventDefault()
              setOpen(true)
              setActive((a) => Math.min(a + 1, items.length - 1))
            } else if (e.key === 'ArrowUp') {
              e.preventDefault()
              setActive((a) => Math.max(a - 1, 0))
            } else if (e.key === 'Enter') {
              e.preventDefault()
              pick(items[active])
            } else if (e.key === 'Escape') {
              setOpen(false)
            }
          }}
          placeholder="Tìm hàng: tên không dấu, chữ cái đầu (nrc = Nước rửa chén) hoặc mã — phím F2"
          className="h-10 pl-9"
          aria-label="Tìm hàng để thêm vào phiếu"
          role="combobox"
          aria-expanded={open}
          autoComplete="off"
        />
        {open && (
          <div className="absolute top-full right-0 left-0 z-30 mt-1 overflow-hidden rounded-lg border bg-popover shadow-lg">
            {list.isPending ? (
              <p className="p-3 text-sm text-muted-foreground">Đang tìm…</p>
            ) : items.length === 0 ? (
              <p className="flex items-center gap-2 p-3 text-sm text-muted-foreground">
                <PackageSearch className="size-4" /> Không có hàng phù hợp
              </p>
            ) : (
              <ul role="listbox">
                {items.map((p, i) => (
                  <li
                    key={p.id}
                    role="option"
                    aria-selected={i === active}
                    onMouseDown={(e) => {
                      e.preventDefault()
                      pick(p)
                    }}
                    onMouseEnter={() => setActive(i)}
                    className={cn(
                      'flex cursor-pointer items-center justify-between gap-3 px-3 py-2 text-sm',
                      i === active && 'bg-accent text-accent-foreground',
                    )}
                  >
                    <div className="min-w-0">
                      <div className="truncate font-medium">{p.name}</div>
                      <div className="text-xs text-muted-foreground">
                        {p.code} · {p.unit_name} · {p.category_name}
                      </div>
                    </div>
                    <div className="shrink-0 text-right tabular-nums">
                      <div className="font-medium">{formatMoney(p.unit_price)}</div>
                      <div className="text-xs text-muted-foreground">/ {p.small_unit.toLowerCase()}</div>
                    </div>
                  </li>
                ))}
              </ul>
            )}
          </div>
        )}
      </div>
    )
  }
}

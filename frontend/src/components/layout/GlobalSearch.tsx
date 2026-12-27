import { useEffect, useMemo, useRef, useState } from 'react'
import { Search } from 'lucide-react'
import { useNavigate } from 'react-router'

import { cn } from '@/lib/utils'

import { normalizeVi } from './nav'
import { useNav } from './useNav'

/**
 * Ô tìm nhanh chức năng (gõ không dấu cũng được). Phím tắt: Ctrl+K.
 * Mũi tên lên/xuống để chọn, Enter để mở, Esc để đóng.
 */
export function GlobalSearch() {
  const navigate = useNavigate()
  const inputRef = useRef<HTMLInputElement>(null)
  const [query, setQuery] = useState('')
  const [open, setOpen] = useState(false)
  const [active, setActive] = useState(0)
  const { entries } = useNav()

  const results = useMemo(() => {
    const q = normalizeVi(query)
    const list = q
      ? entries.filter((e) => normalizeVi(`${e.title} ${e.group}`).includes(q))
      : entries.filter((e) => !e.soon)
    return list.slice(0, 8)
  }, [query, entries])

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault()
        inputRef.current?.focus()
      }
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [])

  const go = (i: number) => {
    const r = results[i]
    if (!r || r.soon) return
    navigate(r.to)
    setQuery('')
    setOpen(false)
    inputRef.current?.blur()
  }

  return (
    <div className="relative w-full max-w-md">
      <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground" />
      <input
        ref={inputRef}
        value={query}
        onChange={(e) => {
          setQuery(e.target.value)
          setActive(0)
          setOpen(true)
        }}
        onFocus={() => setOpen(true)}
        onBlur={() => setTimeout(() => setOpen(false), 150)}
        onKeyDown={(e) => {
          if (e.key === 'ArrowDown') {
            e.preventDefault()
            setActive((a) => Math.min(a + 1, results.length - 1))
          } else if (e.key === 'ArrowUp') {
            e.preventDefault()
            setActive((a) => Math.max(a - 1, 0))
          } else if (e.key === 'Enter') {
            go(active)
          } else if (e.key === 'Escape') {
            setOpen(false)
            inputRef.current?.blur()
          }
        }}
        placeholder="Tìm chức năng…"
        aria-label="Tìm chức năng"
        className="h-9 w-full rounded-lg border border-transparent bg-muted pr-14 pl-9 text-sm outline-none placeholder:text-muted-foreground focus:border-ring focus:bg-background focus:ring-3 focus:ring-ring/20"
      />
      <kbd className="pointer-events-none absolute top-1/2 right-2 hidden -translate-y-1/2 rounded border bg-background px-1.5 text-[10px] text-muted-foreground sm:block">
        Ctrl K
      </kbd>

      {open && (
        <div className="absolute top-full right-0 left-0 z-50 mt-1.5 overflow-hidden rounded-lg border bg-popover py-1 shadow-lg">
          {results.length === 0 ? (
            <p className="px-3 py-6 text-center text-sm text-muted-foreground">Không tìm thấy chức năng phù hợp</p>
          ) : (
            results.map((r, i) => (
              <button
                key={r.to}
                type="button"
                onMouseDown={(e) => e.preventDefault()}
                onMouseEnter={() => setActive(i)}
                onClick={() => go(i)}
                disabled={r.soon}
                className={cn(
                  'flex w-full items-center gap-3 px-3 py-2 text-left text-sm',
                  i === active && !r.soon && 'bg-accent text-accent-foreground',
                  r.soon && 'cursor-not-allowed opacity-50',
                )}
              >
                <r.icon className="size-4 shrink-0 text-muted-foreground" />
                <span className="flex-1">
                  <span className="block">{r.title}</span>
                  <span className="block text-xs text-muted-foreground">{r.group}</span>
                </span>
                {r.soon && <span className="text-[10px] text-muted-foreground">Sắp có</span>}
              </button>
            ))
          )}
        </div>
      )}
    </div>
  )
}

import type { ReactNode } from 'react'
import { Search } from 'lucide-react'

import { Input } from '@/components/ui/input'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'

export type ActiveFilter = 'all' | 'active' | 'hidden'

/** Thanh lọc phía trên bảng danh mục: Tất cả / Đang dùng / Đã ẩn + ô tìm kiếm. */
export function ListToolbar({
  filter,
  onFilter,
  query,
  onQuery,
  placeholder = 'Tìm kiếm…',
  children,
}: {
  filter: ActiveFilter
  onFilter: (f: ActiveFilter) => void
  query: string
  onQuery: (q: string) => void
  placeholder?: string
  children?: ReactNode
}) {
  return (
    <div className="flex flex-wrap items-center justify-between gap-3 border-b p-4">
      <div className="flex flex-wrap items-center gap-2">
        <Tabs value={filter} onValueChange={(v) => onFilter(v as ActiveFilter)}>
          <TabsList>
            <TabsTrigger value="all">Tất cả</TabsTrigger>
            <TabsTrigger value="active">Đang dùng</TabsTrigger>
            <TabsTrigger value="hidden">Đã ẩn</TabsTrigger>
          </TabsList>
        </Tabs>
        {children}
      </div>
      <div className="relative w-full sm:w-72">
        <Search className="pointer-events-none absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground" />
        <Input value={query} onChange={(e) => onQuery(e.target.value)} placeholder={placeholder} className="pl-8" aria-label="Tìm kiếm" />
      </div>
    </div>
  )
}

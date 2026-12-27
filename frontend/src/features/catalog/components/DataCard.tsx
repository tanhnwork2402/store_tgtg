import type { ReactNode } from 'react'
import type { LucideIcon } from 'lucide-react'

import { EmptyState } from '@/components/common/EmptyState'
import { Card } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { errorMessage } from '@/lib/api'

/** Khung thẻ chứa bảng danh mục: thanh lọc + bảng + trạng thái đang tải / lỗi / rỗng. */
export function DataCard({
  toolbar,
  loading,
  error,
  empty,
  emptyIcon,
  emptyTitle,
  emptyDescription,
  children,
  footer,
}: {
  toolbar?: ReactNode
  loading?: boolean
  error?: unknown
  empty?: boolean
  emptyIcon: LucideIcon
  emptyTitle: string
  emptyDescription?: string
  children: ReactNode
  footer?: ReactNode
}) {
  return (
    <Card className="gap-0 overflow-hidden py-0">
      {toolbar}
      {loading ? (
        <div className="grid gap-2 p-4">
          {Array.from({ length: 4 }, (_, i) => (
            <Skeleton key={i} className="h-9 w-full" />
          ))}
        </div>
      ) : error ? (
        <p className="p-4 text-sm text-destructive">{errorMessage(error)}</p>
      ) : (
        <>
          {children}
          {empty && <EmptyState icon={emptyIcon} title={emptyTitle} description={emptyDescription} />}
        </>
      )}
      {footer}
    </Card>
  )
}

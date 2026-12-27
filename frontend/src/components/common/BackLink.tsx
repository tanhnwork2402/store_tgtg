import type { ReactNode } from 'react'
import { ArrowLeft } from 'lucide-react'
import { Link } from 'react-router'

import { Button } from '@/components/ui/button'

/** Nút "quay lại" nhỏ đặt phía trên tiêu đề trang con (chi tiết, sửa...). */
export function BackLink({ to, children }: { to: string; children: ReactNode }) {
  return (
    <Button variant="ghost" size="sm" asChild className="mb-3 -ml-2 text-muted-foreground print:hidden">
      <Link to={to}>
        <ArrowLeft /> {children}
      </Link>
    </Button>
  )
}

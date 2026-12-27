import { ShieldX } from 'lucide-react'
import { Link } from 'react-router'

import { Button } from '@/components/ui/button'

export default function ForbiddenPage() {
  return (
    <div className="flex min-h-[60svh] flex-col items-center justify-center gap-3 text-center">
      <div className="flex size-14 items-center justify-center rounded-full bg-rose-50">
        <ShieldX className="size-7 text-rose-600" />
      </div>
      <p className="text-lg font-semibold">Bạn không có quyền truy cập chức năng này</p>
      <p className="max-w-sm text-sm text-muted-foreground">
        Liên hệ quản trị viên nếu bạn cần được cấp quyền.
      </p>
      <Button asChild variant="outline">
        <Link to="/">Về trang chủ</Link>
      </Button>
    </div>
  )
}

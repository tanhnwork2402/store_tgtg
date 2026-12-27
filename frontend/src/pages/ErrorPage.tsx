import { useRouteError } from 'react-router'

import { Button } from '@/components/ui/button'

/** Hiện khi 1 trang bị lỗi lập trình (thay vì màn hình trắng). */
export default function ErrorPage() {
  const error = useRouteError()
  console.error(error)
  return (
    <div className="flex min-h-svh flex-col items-center justify-center gap-3 p-6 text-center">
      <p className="text-lg font-semibold">Đã xảy ra lỗi khi hiển thị trang</p>
      <p className="max-w-md text-sm text-muted-foreground">
        Vui lòng tải lại trang. Nếu lỗi lặp lại, hãy báo quản trị viên.
      </p>
      <Button onClick={() => window.location.assign('/')}>Tải lại</Button>
    </div>
  )
}

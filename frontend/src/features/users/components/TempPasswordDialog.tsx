import { useState } from 'react'
import { Check, Copy, KeyRound } from 'lucide-react'

import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'

/**
 * Hiện mật khẩu tạm cho admin đọc / chép để báo trực tiếp cho người dùng (hệ thống offline, không gửi email).
 * Mật khẩu chỉ hiện 1 lần: đóng hộp thoại là không xem lại được.
 */
export function TempPasswordDialog({
  data,
  onClose,
}: {
  data: { username: string; fullName: string; password: string; title: string } | null
  onClose: () => void
}) {
  const [copied, setCopied] = useState(false)
  const copy = async () => {
    if (!data) return
    try {
      await navigator.clipboard.writeText(data.password)
      setCopied(true)
      setTimeout(() => setCopied(false), 2000)
    } catch {
      /* trình duyệt chặn clipboard: admin tự đọc mật khẩu */
    }
  }
  return (
    <Dialog
      open={!!data}
      onOpenChange={(o) => {
        if (!o) {
          setCopied(false)
          onClose()
        }
      }}
    >
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <KeyRound className="size-5 text-primary" />
            {data?.title}
          </DialogTitle>
          <DialogDescription>
            Báo mật khẩu tạm cho <b className="text-foreground">{data?.fullName}</b> (tên đăng nhập{' '}
            <b className="text-foreground">{data?.username}</b>). Người dùng sẽ phải đổi mật khẩu ở lần đăng nhập đầu tiên.
          </DialogDescription>
        </DialogHeader>
        <div className="flex items-center gap-2 rounded-lg border bg-muted/40 p-3">
          <code className="flex-1 font-mono text-xl font-semibold tracking-widest select-all">{data?.password}</code>
          <Button variant="outline" size="sm" onClick={copy}>
            {copied ? <Check /> : <Copy />}
            {copied ? 'Đã chép' : 'Chép'}
          </Button>
        </div>
        <p className="text-xs text-amber-700">
          Mật khẩu này chỉ hiển thị 1 lần. Hãy ghi lại trước khi đóng.
        </p>
        <DialogFooter>
          <Button onClick={onClose}>Đã ghi lại, đóng</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

import type { ReactNode } from 'react'

import { FormAlert } from '@/components/common/FormAlert'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { cn } from '@/lib/utils'

/**
 * Khung hộp thoại chứa form: tiêu đề, lỗi chung, nội dung form, nút Huỷ / Lưu.
 * Nút Lưu submit form có id = formId (form nằm trong children).
 */
export function FormDialog({
  open,
  onOpenChange,
  title,
  description,
  formId,
  pending,
  error,
  submitLabel = 'Lưu',
  className,
  children,
}: {
  open: boolean
  onOpenChange: (o: boolean) => void
  title: string
  description?: ReactNode
  formId: string
  pending?: boolean
  error?: string
  submitLabel?: string
  className?: string
  children: ReactNode
}) {
  return (
    <Dialog open={open} onOpenChange={(o) => !pending && onOpenChange(o)}>
      <DialogContent className={cn('max-h-[90svh] overflow-y-auto sm:max-w-lg', className)}>
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
          {description && <DialogDescription>{description}</DialogDescription>}
        </DialogHeader>
        <FormAlert message={error} />
        {children}
        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)} disabled={pending}>
            Huỷ
          </Button>
          <Button type="submit" form={formId} disabled={pending}>
            {pending ? 'Đang lưu…' : submitLabel}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

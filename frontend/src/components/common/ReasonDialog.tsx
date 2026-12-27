import { useState, type ReactNode } from 'react'

import { FormAlert } from '@/components/common/FormAlert'
import { FormField } from '@/components/common/FormField'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Textarea } from '@/components/ui/textarea'
import { ApiError, errorMessage } from '@/lib/api'

type Props = {
  open: boolean
  onOpenChange: (open: boolean) => void
  title: string
  description?: ReactNode
  confirmLabel: string
  destructive?: boolean
  /** Bắt buộc nhập lý do (mặc định có). */
  requireReason?: boolean
  reasonLabel?: string
  onConfirm: (reason: string) => Promise<unknown>
}

/** Hộp xác nhận thao tác quan trọng (khoá, xoá, từ chối...) kèm ô nhập lý do. */
export function ReasonDialog({
  open,
  onOpenChange,
  title,
  description,
  confirmLabel,
  destructive,
  requireReason = true,
  reasonLabel = 'Lý do',
  onConfirm,
}: Props) {
  const [reason, setReason] = useState('')
  const [error, setError] = useState('')
  const [fieldError, setFieldError] = useState('')
  const [pending, setPending] = useState(false)

  const close = (o: boolean) => {
    if (pending) return
    if (!o) {
      setReason('')
      setError('')
      setFieldError('')
    }
    onOpenChange(o)
  }

  const submit = async () => {
    if (requireReason && !reason.trim()) {
      setFieldError('Vui lòng nhập lý do')
      return
    }
    setPending(true)
    setError('')
    try {
      await onConfirm(reason.trim())
      setPending(false)
      close(false)
    } catch (e) {
      setPending(false)
      if (e instanceof ApiError && e.fields.reason) setFieldError(e.fields.reason)
      else setError(errorMessage(e))
    }
  }

  return (
    <Dialog open={open} onOpenChange={close}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
          {description && <DialogDescription>{description}</DialogDescription>}
        </DialogHeader>
        <div className="grid gap-3">
          <FormAlert message={error} />
          {requireReason && (
            <FormField id="reason" label={reasonLabel} required error={fieldError}>
              <Textarea
                id="reason"
                autoFocus
                rows={3}
                maxLength={255}
                value={reason}
                onChange={(e) => {
                  setReason(e.target.value)
                  setFieldError('')
                }}
              />
            </FormField>
          )}
        </div>
        <DialogFooter>
          <Button variant="outline" onClick={() => close(false)} disabled={pending}>
            Huỷ
          </Button>
          <Button variant={destructive ? 'destructive' : 'default'} onClick={submit} disabled={pending}>
            {pending ? 'Đang xử lý…' : confirmLabel}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

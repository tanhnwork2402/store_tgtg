import { AlertCircle, CheckCircle2 } from 'lucide-react'

import { Alert, AlertDescription } from '@/components/ui/alert'

/** Thông báo phía trên form: lỗi (đỏ) hoặc thành công (xanh). */
export function FormAlert({ message, variant = 'error' }: { message?: string; variant?: 'error' | 'success' }) {
  if (!message) return null
  return variant === 'error' ? (
    <Alert variant="destructive">
      <AlertCircle />
      <AlertDescription>{message}</AlertDescription>
    </Alert>
  ) : (
    <Alert>
      <CheckCircle2 className="text-emerald-600" />
      <AlertDescription>{message}</AlertDescription>
    </Alert>
  )
}

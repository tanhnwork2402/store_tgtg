import { cn } from '@/lib/utils'

import { isTempLocked, type UserItem } from '../api'

const STYLES = {
  PENDING: ['Chờ duyệt', 'bg-amber-50 text-amber-700 ring-amber-200'],
  ACTIVE: ['Hoạt động', 'bg-emerald-50 text-emerald-700 ring-emerald-200'],
  LOCKED: ['Đã khoá', 'bg-rose-50 text-rose-700 ring-rose-200'],
  DISABLED: ['Ngừng sử dụng', 'bg-slate-100 text-slate-600 ring-slate-200'],
  TEMP: ['Khoá tạm', 'bg-orange-50 text-orange-700 ring-orange-200'],
} as const

/** Nhãn trạng thái tài khoản (có trạng thái "Khoá tạm" khi nhập sai mật khẩu nhiều lần). */
export function StatusBadge({ user, className }: { user: Pick<UserItem, 'status' | 'locked_until'>; className?: string }) {
  const key = user.status === 'ACTIVE' && isTempLocked(user) ? 'TEMP' : user.status
  const [label, style] = STYLES[key]
  return (
    <span className={cn('inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium ring-1 ring-inset', style, className)}>
      {label}
    </span>
  )
}

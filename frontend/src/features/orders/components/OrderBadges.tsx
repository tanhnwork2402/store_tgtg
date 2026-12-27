import { cn } from '@/lib/utils'

import { STATUS_LABEL, type OrderStatus, type OrderType } from '../api'

const pill = 'inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium ring-1 ring-inset whitespace-nowrap'

export function StatusBadge({ status, editable }: { status: OrderStatus; editable?: boolean }) {
  if (status === 'CANCELLED')
    return <span className={cn(pill, 'bg-red-50 text-red-700 ring-red-200')}>{STATUS_LABEL.CANCELLED}</span>
  return (
    <span
      className={cn(pill, 'bg-emerald-50 text-emerald-700 ring-emerald-200')}
      title={editable ? 'Còn sửa được trong hôm nay' : undefined}
    >
      {STATUS_LABEL.COMPLETED}
      {editable && <span className="ml-1 size-1.5 rounded-full bg-emerald-500" />}
    </span>
  )
}

export function TypeBadge({ type }: { type: OrderType }) {
  return type === 'COOKED_FOOD' ? (
    <span className={cn(pill, 'bg-amber-50 text-amber-700 ring-amber-200')}>TP chín</span>
  ) : (
    <span className={cn(pill, 'bg-blue-50 text-blue-700 ring-blue-200')}>Tổng hợp</span>
  )
}

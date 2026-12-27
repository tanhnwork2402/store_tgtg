import { cn } from '@/lib/utils'

export function ActiveBadge({ active, className }: { active: boolean; className?: string }) {
  return (
    <span
      className={cn(
        'inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium ring-1 ring-inset',
        active ? 'bg-emerald-50 text-emerald-700 ring-emerald-200' : 'bg-slate-100 text-slate-600 ring-slate-200',
        className,
      )}
    >
      {active ? 'Đang dùng' : 'Đã ẩn'}
    </span>
  )
}

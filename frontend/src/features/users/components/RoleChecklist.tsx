import { ShieldCheck } from 'lucide-react'

import { Checkbox } from '@/components/ui/checkbox'
import { Skeleton } from '@/components/ui/skeleton'
import { useRoles } from '@/features/roles/api'
import { cn } from '@/lib/utils'

/** Danh sách vai trò có ô chọn (dùng khi tạo / duyệt / đổi vai trò người dùng). */
export function RoleChecklist({
  value,
  onChange,
  disabled,
}: {
  value: number[]
  onChange: (ids: number[]) => void
  disabled?: boolean
}) {
  const { data: roles, isPending } = useRoles()
  if (isPending) return <Skeleton className="h-24 w-full" />
  const active = (roles ?? []).filter((r) => r.is_active || value.includes(r.id))
  const toggle = (id: number, on: boolean) => onChange(on ? [...value, id] : value.filter((x) => x !== id))

  return (
    <div className="grid gap-2">
      {active.map((r) => {
        const checked = value.includes(r.id)
        return (
          <label
            key={r.id}
            className={cn(
              'flex cursor-pointer items-start gap-3 rounded-lg border p-3 transition-colors hover:bg-muted/50',
              checked && 'border-primary/50 bg-primary/5',
              disabled && 'cursor-not-allowed opacity-60',
            )}
          >
            <Checkbox checked={checked} disabled={disabled} onCheckedChange={(c) => toggle(r.id, c === true)} className="mt-0.5" />
            <div className="grid gap-0.5">
              <span className="flex items-center gap-1.5 text-sm font-medium">
                {r.name}
                {r.code === 'ADMIN' && <ShieldCheck className="size-3.5 text-primary" />}
              </span>
              {r.description && <span className="text-xs text-muted-foreground">{r.description}</span>}
            </div>
          </label>
        )
      })}
    </div>
  )
}

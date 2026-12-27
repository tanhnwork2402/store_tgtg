import type { ReactNode } from 'react'
import { Check, Minus, X } from 'lucide-react'

import { groupByModule, type Permission } from '@/features/roles/api'
import { cn } from '@/lib/utils'

import { effective, type OverrideEffect } from '../api'

export type OverrideMap = Record<number, OverrideEffect | undefined>

const OPTIONS: { value: OverrideEffect | undefined; label: string; active: string }[] = [
  { value: undefined, label: 'Theo vai trò', active: 'bg-background text-foreground shadow-sm' },
  { value: 'ALLOW', label: 'Cho phép', active: 'bg-emerald-600 text-white shadow-sm' },
  { value: 'DENY', label: 'Từ chối', active: 'bg-rose-600 text-white shadow-sm' },
]

/**
 * Bảng ngoại lệ quyền của 1 người: mỗi quyền chọn "Theo vai trò" / "Cho phép" / "Từ chối".
 * Cột cuối cho thấy kết quả cuối cùng. Quyền mà người thao tác không có thì không sửa được (chống leo thang).
 */
export function OverrideMatrix({
  permissions,
  rolePermissions,
  value,
  onChange,
  canEdit,
  readOnly,
}: {
  permissions: Permission[]
  rolePermissions: string[]
  value: OverrideMap
  onChange: (v: OverrideMap) => void
  canEdit: (code: string) => boolean
  readOnly?: boolean
}) {
  return (
    <div className="overflow-x-auto rounded-lg border">
      <table className="w-full text-sm">
        <thead>
          <tr className="bg-muted/40 text-left text-xs text-muted-foreground">
            <th className="px-4 py-2 font-medium">Quyền</th>
            <th className="w-24 px-2 py-2 text-center font-medium">Từ vai trò</th>
            <th className="w-72 px-2 py-2 font-medium">Ngoại lệ</th>
            <th className="w-20 px-4 py-2 text-center font-medium">Kết quả</th>
          </tr>
        </thead>
        <tbody>
          {groupByModule(permissions).map((g) => (
            <GroupRows key={g.module} module={g.module}>
              {g.items.map((p) => {
                const fromRole = rolePermissions.includes(p.code)
                const o = value[p.id]
                const final = effective(fromRole, o)
                const editable = !readOnly && canEdit(p.code)
                return (
                  <tr key={p.id} className="border-t">
                    <td className="px-4 py-2">
                      <div className="font-medium">{p.name}</div>
                      <div className="text-xs text-muted-foreground">{p.code}</div>
                    </td>
                    <td className="px-2 py-2 text-center">
                      {fromRole ? <Check className="mx-auto size-4 text-emerald-600" /> : <Minus className="mx-auto size-4 text-muted-foreground/50" />}
                    </td>
                    <td className="px-2 py-2">
                      <div
                        role="radiogroup"
                        aria-label={`Ngoại lệ quyền ${p.name}`}
                        className={cn('inline-flex rounded-md bg-muted p-0.5', !editable && 'opacity-50')}
                      >
                        {OPTIONS.map((opt) => (
                          <button
                            key={opt.label}
                            type="button"
                            role="radio"
                            aria-checked={o === opt.value}
                            disabled={!editable}
                            onClick={() => onChange({ ...value, [p.id]: opt.value })}
                            className={cn(
                              'rounded px-2.5 py-1 text-xs font-medium text-muted-foreground transition-colors disabled:cursor-not-allowed',
                              o === opt.value ? opt.active : 'hover:text-foreground',
                            )}
                          >
                            {opt.label}
                          </button>
                        ))}
                      </div>
                    </td>
                    <td className="px-4 py-2 text-center">
                      {final ? (
                        <span className="inline-flex size-6 items-center justify-center rounded-full bg-emerald-50">
                          <Check className="size-4 text-emerald-600" />
                        </span>
                      ) : (
                        <span className="inline-flex size-6 items-center justify-center rounded-full bg-muted">
                          <X className="size-3.5 text-muted-foreground" />
                        </span>
                      )}
                    </td>
                  </tr>
                )
              })}
            </GroupRows>
          ))}
        </tbody>
      </table>
    </div>
  )
}

function GroupRows({ module, children }: { module: string; children: ReactNode }) {
  return (
    <>
      <tr className="border-t bg-muted/20">
        <td colSpan={4} className="px-4 py-1.5 text-xs font-semibold tracking-wide text-primary uppercase">
          {module}
        </td>
      </tr>
      {children}
    </>
  )
}

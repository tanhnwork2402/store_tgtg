import { useState, type KeyboardEvent } from 'react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { Check, X } from 'lucide-react'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { errorMessage } from '@/lib/api'

import { catalogApi, RES, type Unit } from '../api'

const same = (a: string | null, b: string) => (a ?? '').trim().toLowerCase() === b.trim().toLowerCase()

/**
 * Tạo nhanh quy cách ngay trong form hàng hoá: "1 [Thùng] = [30] [Gói]". Bỏ trống đơn vị lớn nếu chỉ bán lẻ.
 * Nếu quy cách đó đã có thì chọn luôn, không tạo trùng.
 */
export function QuickUnit({ units, onDone, onCancel }: { units: Unit[]; onDone: (u: Unit) => void; onCancel: () => void }) {
  const qc = useQueryClient()
  const [large, setLarge] = useState('')
  const [rate, setRate] = useState('')
  const [small, setSmall] = useState('')
  const [error, setError] = useState('')

  const create = useMutation({
    mutationFn: (input: { small_unit: string; large_unit: string; conversion_rate: number }) =>
      catalogApi.create<Unit>(RES.units, input),
    onSuccess: (u) => {
      toast.success(`Đã thêm quy cách ${u.display_name}`)
      void qc.invalidateQueries({ queryKey: RES.units.key })
      onDone(u)
    },
    onError: (e) => setError(errorMessage(e)),
  })

  const submit = () => {
    const s = small.trim()
    const l = large.trim()
    const r = l ? Number(rate) : 1
    if (!s) return setError('Nhập đơn vị nhỏ (VD: Gói)')
    if (l && (!Number.isInteger(r) || r < 2 || r > 100000)) return setError('Số lượng quy đổi từ 2 đến 100.000')
    if (l && same(l, s)) return setError('Đơn vị lớn phải khác đơn vị nhỏ')
    const found = units.find((u) => same(u.small_unit, s) && same(u.large_unit, l) && u.conversion_rate === r)
    if (found) {
      if (!found.is_active)
        return setError(`Quy cách ${found.display_name} đã có nhưng đang ẩn, hãy hiện lại ở trang Quy cách đơn vị`)
      toast.info(`Quy cách ${found.display_name} đã có, đã chọn sẵn`)
      return onDone(found)
    }
    setError('')
    create.mutate({ small_unit: s, large_unit: l, conversion_rate: r })
  }

  // Enter trong các ô này = tạo quy cách (không lưu cả form hàng hoá).
  const onKey = (e: KeyboardEvent) => {
    if (e.key === 'Enter') {
      e.preventDefault()
      e.stopPropagation()
      submit()
    }
  }

  return (
    <div className="grid gap-2 rounded-lg border border-dashed bg-muted/30 p-3" onKeyDown={onKey}>
      <div className="text-xs font-medium text-muted-foreground">Quy cách mới (bỏ trống đơn vị lớn nếu chỉ bán lẻ)</div>
      <div className="flex flex-wrap items-center gap-2 text-sm">
        <span>1</span>
        <Input
          autoFocus
          aria-label="Đơn vị lớn"
          placeholder="Thùng"
          className="h-8 w-28"
          value={large}
          onChange={(e) => setLarge(e.target.value)}
          maxLength={30}
        />
        <span>=</span>
        <Input
          aria-label="Số lượng quy đổi"
          inputMode="numeric"
          placeholder="30"
          className="h-8 w-20 text-right tabular-nums"
          disabled={!large.trim()}
          value={rate}
          onChange={(e) => setRate(e.target.value.replace(/\D/g, '').slice(0, 6))}
        />
        <Input
          aria-label="Đơn vị nhỏ"
          placeholder="Gói"
          className="h-8 w-28"
          value={small}
          onChange={(e) => setSmall(e.target.value)}
          maxLength={30}
        />
        <Button type="button" size="sm" onClick={submit} disabled={create.isPending}>
          <Check /> {create.isPending ? 'Đang tạo…' : 'Tạo'}
        </Button>
        <Button type="button" size="sm" variant="ghost" onClick={onCancel} aria-label="Huỷ tạo quy cách">
          <X />
        </Button>
      </div>
      {error && (
        <p role="alert" className="text-xs text-destructive">
          {error}
        </p>
      )}
    </div>
  )
}

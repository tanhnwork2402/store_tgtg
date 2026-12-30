import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { LocationSelect } from '@/features/catalog/components/LocationSelect'
import { DateInput } from '@/features/orders/components/DateInput'

import type { ReportParams } from '../api'
import { monthRange, type ReportDef } from '../defs'

type Props = {
  def: ReportDef
  value: ReportParams
  onChange: (patch: Partial<ReportParams>) => void
  today: string
}

/** Bộ lọc của 1 báo cáo (chỉ hiện ô báo cáo đó cần). */
export function ReportFilters({ def, value: p, onChange, today }: Props) {
  const has = (k: ReportDef['params'][number]) => def.params.includes(k)
  return (
    <div className="grid gap-4 sm:grid-cols-2">
      {has('range') && (
        <>
          <div className="grid gap-1.5">
            <Label htmlFor="r-from">Từ ngày (ngày mua)</Label>
            <DateInput id="r-from" value={p.from ?? ''} max={today} onChange={(v) => onChange({ from: v })} />
          </div>
          <div className="grid gap-1.5">
            <Label htmlFor="r-to">Đến ngày</Label>
            <DateInput id="r-to" value={p.to ?? ''} max={today} onChange={(v) => onChange({ to: v })} />
          </div>
          <div className="flex flex-wrap gap-2 sm:col-span-2">
            <Button type="button" variant="secondary" size="sm" onClick={() => onChange({ from: today, to: today })}>
              Hôm nay
            </Button>
            {[
              ['Tháng này', 0],
              ['Tháng trước', -1],
            ].map(([label, off]) => (
              <Button
                key={label}
                type="button"
                variant="secondary"
                size="sm"
                onClick={() => {
                  const [from, to] = monthRange(today, off as number)
                  onChange({ from, to })
                }}
              >
                {label}
              </Button>
            ))}
          </div>
        </>
      )}
      {has('period') && <PeriodFilter value={p} onChange={onChange} today={today} />}
      {has('date') && (
        <div className="grid gap-1.5">
          <Label htmlFor="r-date">Ngày lập (giá tại ngày này)</Label>
          <DateInput id="r-date" value={p.date ?? ''} onChange={(v) => onChange({ date: v })} />
        </div>
      )}
      {(has('location') || has('location-required')) && (
        <div className="grid gap-1.5">
          <Label htmlFor="r-loc">
            Chi nhánh / trung tâm{has('location-required') && <span className="text-destructive"> *</span>}
          </Label>
          <LocationSelect
            id="r-loc"
            value={p.location_id ?? null}
            onChange={(v) => onChange({ location_id: v })}
            noneLabel={has('location-required') ? '— Chọn đơn vị —' : 'Tất cả đơn vị'}
          />
        </div>
      )}
      {(has('order-type') || has('price-type')) && (
        <div className="grid gap-1.5">
          <Label htmlFor="r-type">{has('price-type') && def.key === 'price-list' ? 'Bảng giá' : 'Loại phiếu'}</Label>
          <Select value={p.type || (def.key === 'revenue' ? 'ALL' : 'TH')} onValueChange={(v) => onChange({ type: v })}>
            <SelectTrigger id="r-type" className="w-full">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="TH">Hàng tổng hợp</SelectItem>
              <SelectItem value="TPC">Thực phẩm nấu chín</SelectItem>
              {has('price-type') && <SelectItem value="ALL">Tất cả (tổng hợp + nấu chín)</SelectItem>}
            </SelectContent>
          </Select>
        </div>
      )}
      {has('hide-zero') && (
        <label className="flex items-center gap-2 self-end pb-2 text-sm">
          <Checkbox checked={!!p.hide_zero} onCheckedChange={(v) => onChange({ hide_zero: v === true })} />
          Ẩn hàng không bán được
        </label>
      )}
      {has('detail') && (
        <label className="flex items-center gap-2 self-end pb-2 text-sm">
          <Checkbox checked={!!p.detail} onCheckedChange={(v) => onChange({ detail: v === true })} />
          Kèm chi tiết từng mặt hàng
        </label>
      )}
    </div>
  )
}

const ROMAN = ['I', 'II', 'III', 'IV']

/** Chọn kỳ: tháng / quý / năm + năm, tháng hoặc quý. */
function PeriodFilter({ value: p, onChange, today }: Omit<Props, 'def'>) {
  const thisYear = Number(today.slice(0, 4))
  const years = Array.from({ length: 8 }, (_, i) => thisYear - i)
  return (
    <>
      <div className="grid gap-1.5">
        <Label htmlFor="r-period">Kỳ báo cáo</Label>
        <Select value={p.period ?? 'month'} onValueChange={(v) => onChange({ period: v as ReportParams['period'] })}>
          <SelectTrigger id="r-period" className="w-full">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="month">Theo tháng</SelectItem>
            <SelectItem value="quarter">Theo quý</SelectItem>
            <SelectItem value="year">Theo năm</SelectItem>
          </SelectContent>
        </Select>
      </div>
      <div className="grid grid-cols-2 gap-2">
        <div className="grid gap-1.5">
          <Label htmlFor="r-year">Năm</Label>
          <Select value={String(p.year ?? thisYear)} onValueChange={(v) => onChange({ year: Number(v) })}>
            <SelectTrigger id="r-year" className="w-full">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {years.map((y) => (
                <SelectItem key={y} value={String(y)}>
                  {y}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
        {p.period === 'quarter' ? (
          <div className="grid gap-1.5">
            <Label htmlFor="r-quarter">Quý</Label>
            <Select value={String(p.quarter ?? 1)} onValueChange={(v) => onChange({ quarter: Number(v) })}>
              <SelectTrigger id="r-quarter" className="w-full">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {ROMAN.map((r, i) => (
                  <SelectItem key={r} value={String(i + 1)}>
                    Quý {r}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
        ) : p.period !== 'year' ? (
          <div className="grid gap-1.5">
            <Label htmlFor="r-month">Tháng</Label>
            <Select value={String(p.month ?? 1)} onValueChange={(v) => onChange({ month: Number(v) })}>
              <SelectTrigger id="r-month" className="w-full">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {Array.from({ length: 12 }, (_, i) => (
                  <SelectItem key={i} value={String(i + 1)}>
                    Tháng {i + 1}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
        ) : null}
      </div>
    </>
  )
}

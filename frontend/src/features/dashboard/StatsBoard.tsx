import { useState, type ReactNode } from 'react'
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import {
  ArrowDownRight,
  ArrowUpRight,
  Ban,
  Banknote,
  FileBarChart2,
  PackageSearch,
  ReceiptText,
  ShoppingBag,
  Users,
  Wallet,
  type LucideIcon,
} from 'lucide-react'
import { Link, useSearchParams } from 'react-router'
import { Bar, BarChart, CartesianGrid, Cell, Pie, PieChart, XAxis, YAxis } from 'recharts'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardAction, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import {
  ChartContainer,
  ChartLegend,
  ChartLegendContent,
  ChartTooltip,
  ChartTooltipContent,
  type ChartConfig,
} from '@/components/ui/chart'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Skeleton } from '@/components/ui/skeleton'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { formatMoney } from '@/features/catalog/api'
import { LocationSelect } from '@/features/catalog/components/LocationSelect'
import { DateInput } from '@/features/orders/components/DateInput'
import { formatDate, todayISO } from '@/features/orders/helpers'
import { errorMessage } from '@/lib/api'
import { TONES, type Tone } from '@/lib/tones'
import { cn } from '@/lib/utils'

import { dashboardApi, dashboardKeys, type DashFilter, type Dashboard, type DashNamed, type DashProduct } from './api'
import { changePct, compactMoney, matchPreset, presetRange, PRESETS } from './range'

const COLORS = ['var(--chart-1)', 'var(--chart-2)', 'var(--chart-3)', 'var(--chart-4)', 'var(--chart-5)']
const ISO = /^\d{4}-\d{2}-\d{2}$/

/** Thống kê bán hàng trên bảng điều khiển (cần quyền xem báo cáo). Bộ lọc nằm trên URL. */
export function StatsBoard() {
  const today = todayISO()
  const [sp, setSp] = useSearchParams()
  const [defFrom, defTo] = presetRange('month', today)
  const filter: DashFilter = {
    from: ISO.test(sp.get('from') ?? '') ? sp.get('from')! : defFrom,
    to: ISO.test(sp.get('to') ?? '') ? sp.get('to')! : defTo,
    location_id: Number(sp.get('location_id')) > 0 ? Number(sp.get('location_id')) : null,
    type: (['TH', 'TPC'] as const).find((t) => t === sp.get('type')) ?? 'ALL',
  }
  const invalid = filter.from > filter.to ? 'Đến ngày phải sau hoặc bằng từ ngày' : null
  const stats = useQuery({
    queryKey: dashboardKeys.stats(filter),
    queryFn: () => dashboardApi.stats(filter),
    enabled: !invalid,
    placeholderData: keepPreviousData,
  })
  const set = (patch: Partial<Record<keyof DashFilter, string | number | null>>) => {
    const next = new URLSearchParams(sp)
    for (const [k, v] of Object.entries(patch)) {
      if (v === null || v === '' || v === 'ALL') next.delete(k)
      else next.set(k, String(v))
    }
    setSp(next, { replace: true })
  }
  const preset = matchPreset(filter.from, filter.to, today)

  return (
    <div className="grid gap-4">
      <Card className="gap-3 py-4">
        <CardContent className="grid gap-3 px-4">
          <div className="flex flex-wrap gap-1.5">
            {PRESETS.map((p) => (
              <Button
                key={p.key}
                size="sm"
                variant={preset === p.key ? 'default' : 'outline'}
                onClick={() => {
                  const [from, to] = presetRange(p.key, today)
                  set({ from, to })
                }}
              >
                {p.label}
              </Button>
            ))}
          </div>
          <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
            <FilterField id="d-from" label="Từ ngày">
              <DateInput id="d-from" value={filter.from} max={today} onChange={(v) => ISO.test(v) && set({ from: v })} />
            </FilterField>
            <FilterField id="d-to" label="Đến ngày">
              <DateInput id="d-to" value={filter.to} max={today} onChange={(v) => ISO.test(v) && set({ to: v })} />
            </FilterField>
            <FilterField id="d-loc" label="Chi nhánh / trung tâm">
              <LocationSelect
                id="d-loc"
                value={filter.location_id}
                onChange={(v) => set({ location_id: v })}
                noneLabel="Tất cả đơn vị"
              />
            </FilterField>
            <FilterField id="d-type" label="Loại phiếu">
              <Select value={filter.type} onValueChange={(v) => set({ type: v })}>
                <SelectTrigger id="d-type" className="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="ALL">Tất cả</SelectItem>
                  <SelectItem value="TH">Hàng tổng hợp</SelectItem>
                  <SelectItem value="TPC">Thực phẩm nấu chín</SelectItem>
                </SelectContent>
              </Select>
            </FilterField>
          </div>
        </CardContent>
      </Card>

      {invalid ? (
        <Alert>
          <AlertDescription>{invalid}</AlertDescription>
        </Alert>
      ) : stats.error ? (
        <Alert variant="destructive">
          <AlertDescription>{errorMessage(stats.error)}</AlertDescription>
        </Alert>
      ) : !stats.data ? (
        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
          {Array.from({ length: 8 }, (_, i) => (
            <Skeleton key={i} className="h-28 rounded-xl" />
          ))}
        </div>
      ) : (
        <div className={cn('grid gap-4 transition-opacity', stats.isFetching && 'opacity-60')}>
          <Board d={stats.data} filter={filter} />
        </div>
      )}
    </div>
  )
}

function FilterField({ id, label, children }: { id: string; label: string; children: ReactNode }) {
  return (
    <div className="grid gap-1.5">
      <Label htmlFor={id} className="text-xs text-muted-foreground">
        {label}
      </Label>
      {children}
    </div>
  )
}

function Board({ d, filter }: { d: Dashboard; filter: DashFilter }) {
  const t = d.totals
  const p = d.previous
  const prevText = `so với ${formatDate(d.prev_from)}${d.prev_from !== d.prev_to ? ' - ' + formatDate(d.prev_to) : ''}`
  const reportQs = new URLSearchParams({
    r: 'revenue',
    period: 'month',
    year: d.to.slice(0, 4),
    month: String(Number(d.to.slice(5, 7))),
  })
  if (filter.location_id) reportQs.set('location_id', String(filter.location_id))
  return (
    <>
      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <Kpi
          label="Doanh thu"
          value={formatMoney(t.revenue)}
          icon={Banknote}
          tone="emerald"
          change={changePct(t.revenue, p.revenue)}
          note={prevText}
        />
        <Kpi
          label="Số phiếu đã lập"
          value={t.orders.toLocaleString('vi-VN')}
          icon={ReceiptText}
          tone="blue"
          change={changePct(t.orders, p.orders)}
          note={prevText}
        />
        <Kpi
          label="Bình quân 1 phiếu"
          value={formatMoney(t.avg_order)}
          icon={Wallet}
          tone="violet"
          change={changePct(t.avg_order, p.avg_order)}
          note={prevText}
        />
        <Kpi
          label="Người TGTG được mua hàng"
          value={t.detainees.toLocaleString('vi-VN')}
          icon={Users}
          tone="amber"
          change={changePct(t.detainees, p.detainees)}
          note="Đếm theo họ tên + năm sinh người nhận"
        />
        <Kpi
          label="Hàng tổng hợp"
          value={formatMoney(t.general_revenue)}
          icon={ShoppingBag}
          tone="blue"
          note={`${t.general_orders.toLocaleString('vi-VN')} phiếu · ${share(t.general_revenue, t.revenue)} doanh thu`}
        />
        <Kpi
          label="Thực phẩm nấu chín"
          value={formatMoney(t.cooked_revenue)}
          icon={ShoppingBag}
          tone="amber"
          note={`${t.cooked_orders.toLocaleString('vi-VN')} phiếu · ${share(t.cooked_revenue, t.revenue)} doanh thu`}
        />
        <Kpi
          label="Mặt hàng đã bán"
          value={t.products_sold.toLocaleString('vi-VN')}
          icon={PackageSearch}
          tone="emerald"
          note={`${d.unsold.count} mặt hàng đang bán nhưng chưa bán được`}
        />
        <Kpi
          label="Phiếu đã huỷ"
          value={t.cancelled.toLocaleString('vi-VN')}
          icon={Ban}
          tone="rose"
          note={t.orders + t.cancelled ? `${share(t.cancelled, t.orders + t.cancelled)} số phiếu lập` : 'Không có'}
        />
      </div>

      <div className="grid gap-4 xl:grid-cols-3">
        <TrendCard d={d} className="xl:col-span-2" />
        <CategoryCard d={d} />
      </div>

      <div className="grid gap-4 xl:grid-cols-3">
        <TopProductsCard d={d} className="xl:col-span-2" />
        <WeekdayCard rows={d.weekdays} />
      </div>

      <div className="grid gap-4 lg:grid-cols-3">
        <RankCard
          title="Doanh thu theo đơn vị"
          description="Chi nhánh / trung tâm"
          rows={d.locations}
          total={t.revenue}
          badge={(r) => (r.type === 'CENTER' ? 'Trung tâm' : 'Chi nhánh')}
        />
        <RankCard
          title="Nơi mua nhiều nhất"
          description="Doanh thu theo nhà cung cấp, quán"
          rows={d.suppliers}
          total={t.revenue}
        />
        <Card>
          <CardHeader>
            <CardTitle className="text-base">Hàng chưa bán được</CardTitle>
            <CardDescription>Đang bán nhưng không có trong phiếu nào của kỳ này — nên rà soát giá, danh mục.</CardDescription>
          </CardHeader>
          <CardContent>
            {d.unsold.count === 0 ? (
              <p className="text-sm text-muted-foreground">Mặt hàng nào cũng có bán trong kỳ.</p>
            ) : (
              <>
                <p className="mb-2 text-2xl font-semibold tabular-nums">{d.unsold.count} mặt hàng</p>
                <div className="flex flex-wrap gap-1.5">
                  {d.unsold.names.map((n) => (
                    <Badge key={n} variant="secondary" className="font-normal">
                      {n}
                    </Badge>
                  ))}
                  {d.unsold.count > d.unsold.names.length && (
                    <span className="text-xs text-muted-foreground">
                      và {d.unsold.count - d.unsold.names.length} mặt hàng khác
                    </span>
                  )}
                </div>
              </>
            )}
          </CardContent>
        </Card>
      </div>

      <div className="flex justify-end">
        <Button asChild variant="outline" size="sm">
          <Link to={`/reports?${reportQs}`}>
            <FileBarChart2 /> In báo cáo doanh thu (tháng / quý / năm)
          </Link>
        </Button>
      </div>
    </>
  )
}

function share(part: number, total: number): string {
  if (!total) return '0%'
  return (part / total).toLocaleString('vi-VN', { style: 'percent', maximumFractionDigits: 1 })
}

function Kpi({
  label,
  value,
  icon: Icon,
  tone,
  change,
  note,
}: {
  label: string
  value: string
  icon: LucideIcon
  tone: Tone
  change?: number | null
  note?: string
}) {
  return (
    <Card className="gap-0 py-0">
      <CardContent className="flex items-start justify-between gap-3 p-4">
        <div className="min-w-0">
          <p className="text-sm text-muted-foreground">{label}</p>
          <p className="mt-1.5 truncate text-2xl font-semibold tracking-tight tabular-nums">{value}</p>
          <div className="mt-1 flex items-center gap-1.5 text-xs text-muted-foreground">
            {change !== undefined && change !== null && (
              <span className={cn('inline-flex items-center font-medium', change >= 0 ? 'text-emerald-600' : 'text-rose-600')}>
                {change >= 0 ? <ArrowUpRight className="size-3.5" /> : <ArrowDownRight className="size-3.5" />}
                {Math.abs(change).toLocaleString('vi-VN', { maximumFractionDigits: 1 })}%
              </span>
            )}
            {note && <span className="truncate">{note}</span>}
          </div>
        </div>
        <div className={cn('flex size-9 shrink-0 items-center justify-center rounded-lg', TONES[tone])}>
          <Icon className="size-4.5" />
        </div>
      </CardContent>
    </Card>
  )
}

const moneyTooltip = (
  <ChartTooltipContent
    formatter={(value, name, item) => (
      <div className="flex w-full items-center justify-between gap-3">
        <span className="flex items-center gap-1.5 text-muted-foreground">
          <span className="size-2.5 rounded-[2px]" style={{ background: item.color ?? item.payload?.fill }} />
          {trendConfig[name as keyof typeof trendConfig]?.label ?? name}
        </span>
        <span className="font-mono font-medium tabular-nums">{formatMoney(Number(value))}</span>
      </div>
    )}
  />
)

const trendConfig = {
  general_revenue: { label: 'Hàng tổng hợp', color: 'var(--chart-1)' },
  cooked_revenue: { label: 'Thực phẩm nấu chín', color: 'var(--chart-3)' },
  revenue: { label: 'Doanh thu', color: 'var(--chart-2)' },
} satisfies ChartConfig

function TrendCard({ d, className }: { d: Dashboard; className?: string }) {
  return (
    <Card className={className}>
      <CardHeader>
        <CardTitle className="text-base">Doanh thu theo {d.granularity === 'day' ? 'ngày' : 'tháng'}</CardTitle>
        <CardDescription>Hàng tổng hợp và thực phẩm nấu chín (cột chồng)</CardDescription>
      </CardHeader>
      <CardContent>
        {d.totals.revenue === 0 ? (
          <NoData />
        ) : (
          <ChartContainer config={trendConfig} className="aspect-auto h-72 w-full">
            <BarChart data={d.trend} margin={{ left: 4, right: 4 }}>
              <CartesianGrid vertical={false} />
              <XAxis dataKey="label" tickLine={false} axisLine={false} tickMargin={8} minTickGap={16} />
              <YAxis tickLine={false} axisLine={false} width={52} tickFormatter={compactMoney} />
              <ChartTooltip cursor={{ fillOpacity: 0.3 }} content={moneyTooltip} />
              <ChartLegend content={<ChartLegendContent />} />
              <Bar dataKey="general_revenue" stackId="a" fill="var(--color-general_revenue)" />
              <Bar dataKey="cooked_revenue" stackId="a" fill="var(--color-cooked_revenue)" radius={[4, 4, 0, 0]} />
            </BarChart>
          </ChartContainer>
        )}
      </CardContent>
    </Card>
  )
}

/** Doanh thu theo nhóm hàng: biểu đồ tròn theo nhóm + thanh theo từng loại hàng. */
function CategoryCard({ d }: { d: Dashboard }) {
  const groups = new Map<number, { name: string; revenue: number; items: Dashboard['categories'] }>()
  for (const c of d.categories) {
    const g = groups.get(c.group_id) ?? { name: c.group, revenue: 0, items: [] }
    g.revenue += c.revenue
    g.items.push(c)
    groups.set(c.group_id, g)
  }
  const data = [...groups.values()].sort((a, b) => b.revenue - a.revenue)
  const total = data.reduce((s, g) => s + g.revenue, 0)
  const config: ChartConfig = Object.fromEntries(
    data.map((g, i) => [g.name, { label: g.name, color: COLORS[i % COLORS.length] }]),
  )
  return (
    <Card>
      <CardHeader>
        <CardTitle className="text-base">Doanh thu theo nhóm hàng</CardTitle>
        <CardDescription>Theo loại hàng trên dòng phiếu</CardDescription>
      </CardHeader>
      <CardContent className="grid gap-4">
        {total === 0 ? (
          <NoData />
        ) : (
          <>
            <ChartContainer config={config} className="mx-auto aspect-square h-44">
              <PieChart>
                <ChartTooltip
                  content={
                    <ChartTooltipContent nameKey="name" formatter={(v, n) => `${n}: ${formatMoney(Number(v))}`} hideLabel />
                  }
                />
                <Pie data={data} dataKey="revenue" nameKey="name" innerRadius={48} outerRadius={80} strokeWidth={2}>
                  {data.map((g, i) => (
                    <Cell key={g.name} fill={COLORS[i % COLORS.length]} />
                  ))}
                </Pie>
              </PieChart>
            </ChartContainer>
            <div className="grid gap-3">
              {data.map((g, i) => (
                <div key={g.name} className="grid gap-1.5">
                  <div className="flex items-center justify-between gap-2 text-sm">
                    <span className="flex items-center gap-2 font-medium">
                      <span className="size-2.5 rounded-sm" style={{ background: COLORS[i % COLORS.length] }} />
                      {g.name}
                    </span>
                    <span className="tabular-nums">
                      {formatMoney(g.revenue)} <span className="text-muted-foreground">· {share(g.revenue, total)}</span>
                    </span>
                  </div>
                  {g.items.length > 1 &&
                    g.items.map((c) => (
                      <ShareBar
                        key={c.id}
                        label={c.name}
                        value={c.revenue}
                        total={g.revenue}
                        color={COLORS[i % COLORS.length]}
                        small
                      />
                    ))}
                </div>
              ))}
            </div>
          </>
        )}
      </CardContent>
    </Card>
  )
}

function ShareBar({
  label,
  value,
  total,
  color,
  small,
}: {
  label: string
  value: number
  total: number
  color: string
  small?: boolean
}) {
  const pct = total ? Math.max((value / total) * 100, 1) : 0
  return (
    <div className={cn('grid gap-1', small && 'pl-4')}>
      <div className="flex justify-between gap-2 text-xs">
        <span className="truncate text-muted-foreground">{label}</span>
        <span className="shrink-0 tabular-nums">{formatMoney(value)}</span>
      </div>
      <div className="h-1.5 overflow-hidden rounded-full bg-muted">
        <div className="h-full rounded-full" style={{ width: `${pct}%`, background: color }} />
      </div>
    </div>
  )
}

function TopProductsCard({ d, className }: { d: Dashboard; className?: string }) {
  const [by, setBy] = useState<'qty' | 'revenue'>('qty')
  const rows: DashProduct[] = by === 'qty' ? d.top_by_qty : d.top_by_revenue
  const max = Math.max(...rows.map((r) => (by === 'qty' ? r.qty : r.revenue)), 1)
  return (
    <Card className={className}>
      <CardHeader>
        <CardTitle className="text-base">Sản phẩm bán chạy</CardTitle>
        <CardDescription>Top 10 trong kỳ</CardDescription>
        <CardAction>
          <Tabs value={by} onValueChange={(v) => setBy(v as 'qty' | 'revenue')}>
            <TabsList>
              <TabsTrigger value="qty">Theo số lượng</TabsTrigger>
              <TabsTrigger value="revenue">Theo doanh thu</TabsTrigger>
            </TabsList>
          </Tabs>
        </CardAction>
      </CardHeader>
      <CardContent>
        {rows.length === 0 ? (
          <NoData />
        ) : (
          <ol className="grid gap-2.5">
            {rows.map((r, i) => (
              <li key={r.id} className="grid grid-cols-[1.75rem_minmax(0,1fr)_auto] items-center gap-x-3 gap-y-1">
                <span
                  className={cn(
                    'flex size-7 items-center justify-center rounded-full text-xs font-semibold',
                    i < 3 ? 'bg-primary text-primary-foreground' : 'bg-muted text-muted-foreground',
                  )}
                >
                  {i + 1}
                </span>
                <div className="min-w-0">
                  <div className="truncate text-sm font-medium">{r.name}</div>
                  <div className="truncate text-xs text-muted-foreground">
                    {r.category} · {r.orders.toLocaleString('vi-VN')} phiếu
                  </div>
                </div>
                <div className="text-right text-sm tabular-nums">
                  <div className="font-medium">{by === 'qty' ? r.qty_text : formatMoney(r.revenue)}</div>
                  <div className="text-xs text-muted-foreground">{by === 'qty' ? formatMoney(r.revenue) : r.qty_text}</div>
                </div>
                <div className="col-start-2 col-end-4 h-1.5 overflow-hidden rounded-full bg-muted">
                  <div
                    className="h-full rounded-full bg-primary/70"
                    style={{ width: `${((by === 'qty' ? r.qty : r.revenue) / max) * 100}%` }}
                  />
                </div>
              </li>
            ))}
          </ol>
        )}
      </CardContent>
    </Card>
  )
}

const weekdayConfig = { revenue: { label: 'Doanh thu', color: 'var(--chart-2)' } } satisfies ChartConfig

function WeekdayCard({ rows }: { rows: DashNamed[] }) {
  const total = rows.reduce((s, r) => s + r.revenue, 0)
  const best = rows.reduce((a, b) => (b.revenue > a.revenue ? b : a), rows[0])
  return (
    <Card>
      <CardHeader>
        <CardTitle className="text-base">Doanh thu theo thứ trong tuần</CardTitle>
        <CardDescription>{total ? `Bán nhiều nhất: ${best.name}` : 'Giúp sắp xếp người trực căn tin'}</CardDescription>
      </CardHeader>
      <CardContent>
        {total === 0 ? (
          <NoData />
        ) : (
          <ChartContainer config={weekdayConfig} className="aspect-auto h-64 w-full">
            <BarChart data={rows} layout="vertical" margin={{ left: 0, right: 8 }}>
              <CartesianGrid horizontal={false} />
              <XAxis type="number" tickLine={false} axisLine={false} tickFormatter={compactMoney} />
              <YAxis type="category" dataKey="name" tickLine={false} axisLine={false} width={64} />
              <ChartTooltip
                cursor={{ fillOpacity: 0.3 }}
                content={
                  <ChartTooltipContent
                    formatter={(v, _n, item) =>
                      `${formatMoney(Number(v))} · ${(item.payload as DashNamed).orders.toLocaleString('vi-VN')} phiếu`
                    }
                  />
                }
              />
              <Bar dataKey="revenue" fill="var(--color-revenue)" radius={4} />
            </BarChart>
          </ChartContainer>
        )}
      </CardContent>
    </Card>
  )
}

function RankCard({
  title,
  description,
  rows,
  total,
  badge,
}: {
  title: string
  description: string
  rows: DashNamed[]
  total: number
  badge?: (r: DashNamed) => string
}) {
  return (
    <Card>
      <CardHeader>
        <CardTitle className="text-base">{title}</CardTitle>
        <CardDescription>{description}</CardDescription>
      </CardHeader>
      <CardContent>
        {rows.length === 0 ? (
          <NoData />
        ) : (
          <div className="grid gap-3">
            {rows.map((r, i) => (
              <div key={r.id} className="grid gap-1">
                <div className="flex items-center justify-between gap-2 text-sm">
                  <span className="flex min-w-0 items-center gap-2">
                    <span className="truncate font-medium">{r.name}</span>
                    {badge && (
                      <Badge variant="outline" className="shrink-0 font-normal">
                        {badge(r)}
                      </Badge>
                    )}
                  </span>
                  <span className="shrink-0 tabular-nums">{formatMoney(r.revenue)}</span>
                </div>
                <div className="flex items-center gap-2">
                  <div className="h-1.5 flex-1 overflow-hidden rounded-full bg-muted">
                    <div
                      className="h-full rounded-full"
                      style={{ width: `${total ? (r.revenue / total) * 100 : 0}%`, background: COLORS[i % COLORS.length] }}
                    />
                  </div>
                  <span className="w-20 shrink-0 text-right text-xs text-muted-foreground tabular-nums">
                    {r.orders.toLocaleString('vi-VN')} phiếu
                  </span>
                </div>
              </div>
            ))}
          </div>
        )}
      </CardContent>
    </Card>
  )
}

function NoData() {
  return <p className="py-10 text-center text-sm text-muted-foreground">Chưa có số liệu trong khoảng ngày này</p>
}

import { useEffect, useState } from 'react'
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { CookingPot, FileText, Search, ShoppingBasket } from 'lucide-react'
import { Link, useNavigate, useSearchParams } from 'react-router'

import { PageHeader } from '@/components/common/PageHeader'
import { Pagination } from '@/components/common/Pagination'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { PERM, useCan } from '@/features/auth/permissions'
import { formatMoney } from '@/features/catalog/api'
import { DataCard } from '@/features/catalog/components/DataCard'
import { LocationSelect } from '@/features/catalog/components/LocationSelect'
import { formatDateTime } from '@/lib/format'
import { useDebounce } from '@/lib/useDebounce'

import { orderKeys, ordersApi, type OrderFilter, type OrderStatus, type OrderType } from '../api'
import { DateInput, INVALID_DATE } from '../components/DateInput'
import { StatusBadge, TypeBadge } from '../components/OrderBadges'
import { formatDate, rememberOrdersList } from '../helpers'

const PAGE_SIZE = 20
const ALL = 'all'

/** Danh sách / tra cứu phiếu. Bộ lọc nằm trên URL (?q=&type=...) để quay lại trang vẫn giữ nguyên. */
export default function OrdersPage() {
  const can = useCan()
  const navigate = useNavigate()
  const [sp, setSp] = useSearchParams()
  const [q, setQ] = useState(sp.get('q') ?? '')
  const query = useDebounce(q.trim(), 300)

  const set = (patch: Record<string, string | undefined>) =>
    setSp(
      (prev) => {
        const next = new URLSearchParams(prev)
        for (const [k, v] of Object.entries(patch)) {
          if (v) next.set(k, v)
          else next.delete(k)
        }
        if (!('page' in patch)) next.delete('page')
        return next
      },
      { replace: true },
    )

  useEffect(() => {
    if ((sp.get('q') ?? '') !== query) set({ q: query })
    // eslint-disable-next-line react-hooks/exhaustive-deps -- chỉ đồng bộ khi chuỗi tìm kiếm (đã debounce) đổi
  }, [query])

  const search = sp.toString()
  useEffect(() => rememberOrdersList(search), [search])

  const filter: OrderFilter = {
    q: sp.get('q') ?? undefined,
    type: (sp.get('type') as OrderType) || undefined,
    status: (sp.get('status') as OrderStatus) || undefined,
    location_id: Number(sp.get('location_id')) || undefined,
    from: sp.get('from') ?? undefined,
    to: sp.get('to') ?? undefined,
    mine: sp.get('mine') === '1' ? 1 : undefined,
    page: Number(sp.get('page')) || 1,
    page_size: PAGE_SIZE,
  }
  const list = useQuery({
    queryKey: orderKeys.list(filter),
    queryFn: () => ordersApi.list(filter),
    placeholderData: keepPreviousData,
  })
  const rows = list.data?.items ?? []
  const filtered = !!(filter.q || filter.type || filter.status || filter.location_id || filter.from || filter.to || filter.mine)

  return (
    <>
      <PageHeader
        title="Danh sách phiếu"
        description="Tra cứu theo số phiếu, tên người gửi / người nhận (không dấu), số CCCD hoặc số giam."
        actions={
          can(PERM.orderCreate) && (
            <>
              <Button variant="outline" asChild>
                <Link to="/orders/cooked/new">
                  <CookingPot /> Phiếu TP chín
                </Link>
              </Button>
              <Button asChild>
                <Link to="/orders/general/new">
                  <ShoppingBasket /> Phiếu tổng hợp
                </Link>
              </Button>
            </>
          )
        }
      />
      <DataCard
        toolbar={
          <div className="grid gap-3 border-b p-4">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <Tabs value={filter.type ?? ALL} onValueChange={(v) => set({ type: v === ALL ? undefined : v })}>
                <TabsList>
                  <TabsTrigger value={ALL}>Tất cả</TabsTrigger>
                  <TabsTrigger value="GENERAL">Hàng tổng hợp</TabsTrigger>
                  <TabsTrigger value="COOKED_FOOD">TP nấu chín</TabsTrigger>
                </TabsList>
              </Tabs>
              <div className="relative w-full sm:w-80">
                <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground" />
                <Input
                  value={q}
                  onChange={(e) => setQ(e.target.value)}
                  placeholder="Số phiếu, tên, CCCD, số giam…"
                  className="pl-9"
                  aria-label="Tìm phiếu"
                />
              </div>
            </div>
            <div className="flex flex-wrap items-end gap-3">
              <div className="grid gap-1">
                <Label htmlFor="from" className="text-xs text-muted-foreground">
                  Từ ngày mua
                </Label>
                <DateInput
                  id="from"
                  className="w-40"
                  value={filter.from ?? ''}
                  onChange={(v) => v !== INVALID_DATE && set({ from: v })}
                />
              </div>
              <div className="grid gap-1">
                <Label htmlFor="to" className="text-xs text-muted-foreground">
                  Đến ngày
                </Label>
                <DateInput
                  id="to"
                  className="w-40"
                  value={filter.to ?? ''}
                  onChange={(v) => v !== INVALID_DATE && set({ to: v })}
                />
              </div>
              <div className="grid w-72 max-w-full gap-1">
                <Label className="text-xs text-muted-foreground">Đơn vị</Label>
                <LocationSelect
                  value={filter.location_id ?? null}
                  onChange={(v) => set({ location_id: v ? String(v) : undefined })}
                  noneLabel="Tất cả đơn vị"
                />
              </div>
              <div className="grid w-40 gap-1">
                <Label className="text-xs text-muted-foreground">Trạng thái</Label>
                <Select value={filter.status ?? ALL} onValueChange={(v) => set({ status: v === ALL ? undefined : v })}>
                  <SelectTrigger className="w-full">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value={ALL}>Tất cả</SelectItem>
                    <SelectItem value="COMPLETED">Đã lập</SelectItem>
                    <SelectItem value="CANCELLED">Đã huỷ</SelectItem>
                  </SelectContent>
                </Select>
              </div>
              <label className="flex h-9 items-center gap-2 text-sm">
                <Checkbox checked={!!filter.mine} onCheckedChange={(c) => set({ mine: c ? '1' : undefined })} />
                Phiếu tôi lập
              </label>
              {filtered && (
                <Button
                  variant="ghost"
                  size="sm"
                  className="h-9"
                  onClick={() => {
                    setQ('')
                    setSp(new URLSearchParams(), { replace: true })
                  }}
                >
                  Xoá bộ lọc
                </Button>
              )}
              {list.data && (
                <div className="ml-auto text-right text-sm">
                  <div className="text-muted-foreground">{list.data.total} phiếu · tổng tiền (không tính phiếu huỷ)</div>
                  <div className="text-lg font-semibold tabular-nums">{formatMoney(list.data.sum_amount)}</div>
                </div>
              )}
            </div>
          </div>
        }
        loading={list.isPending}
        error={list.error}
        empty={rows.length === 0}
        emptyIcon={FileText}
        emptyTitle={filtered ? 'Không có phiếu phù hợp' : 'Chưa có phiếu nào'}
        footer={
          list.data &&
          list.data.total > 0 && (
            <Pagination
              page={filter.page ?? 1}
              pageSize={PAGE_SIZE}
              total={list.data.total}
              onPageChange={(p) => set({ page: String(p) })}
            />
          )
        }
      >
        {rows.length > 0 && (
          <Table>
            <TableHeader>
              <TableRow className="bg-muted/40 hover:bg-muted/40">
                <TableHead className="pl-4">Số phiếu</TableHead>
                <TableHead>Ngày mua</TableHead>
                <TableHead>Người gửi</TableHead>
                <TableHead>Người nhận</TableHead>
                <TableHead className="hidden xl:table-cell">Đơn vị</TableHead>
                <TableHead className="text-right">Tổng tiền</TableHead>
                <TableHead>Trạng thái</TableHead>
                <TableHead className="hidden lg:table-cell">Người lập</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {rows.map((o) => (
                <TableRow key={o.id} className="cursor-pointer" onClick={() => navigate(`/orders/${o.id}`)}>
                  <TableCell className="pl-4">
                    <Link
                      to={`/orders/${o.id}`}
                      className="font-mono text-sm font-medium text-primary hover:underline"
                      onClick={(e) => e.stopPropagation()}
                    >
                      {o.order_no}
                    </Link>
                    <div className="mt-0.5">
                      <TypeBadge type={o.order_type} />
                    </div>
                  </TableCell>
                  <TableCell className="tabular-nums">{formatDate(o.order_date)}</TableCell>
                  <TableCell>
                    <div className="font-medium">{o.sender_name}</div>
                    <div className="text-xs text-muted-foreground">{o.relationship_text}</div>
                  </TableCell>
                  <TableCell>
                    <div>{o.detainee_name}</div>
                    {o.detention_no && <div className="text-xs text-muted-foreground">Số giam {o.detention_no}</div>}
                  </TableCell>
                  <TableCell className="hidden text-sm xl:table-cell">{o.location_name}</TableCell>
                  <TableCell className="text-right tabular-nums">
                    <div className={o.status === 'CANCELLED' ? 'text-muted-foreground line-through' : 'font-medium'}>
                      {formatMoney(o.total_amount)}
                    </div>
                    <div className="text-xs text-muted-foreground">{o.item_count} mặt hàng</div>
                  </TableCell>
                  <TableCell>
                    <StatusBadge status={o.status} editable={o.editable} />
                  </TableCell>
                  <TableCell className="hidden text-sm lg:table-cell">
                    <div>{o.created_by_name}</div>
                    <div className="text-xs text-muted-foreground">{formatDateTime(o.created_at)}</div>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        )}
      </DataCard>
    </>
  )
}

import { useEffect, useState } from 'react'
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { History, ScrollText, Search, User, X } from 'lucide-react'
import { useSearchParams } from 'react-router'

import { PageHeader } from '@/components/common/PageHeader'
import { Pagination } from '@/components/common/Pagination'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Skeleton } from '@/components/ui/skeleton'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { DataCard } from '@/features/catalog/components/DataCard'
import { DateInput, INVALID_DATE } from '@/features/orders/components/DateInput'
import { errorMessage } from '@/lib/api'
import { formatDateTime } from '@/lib/format'
import { useDebounce } from '@/lib/useDebounce'
import { cn } from '@/lib/utils'

import { systemApi, systemKeys, type AuditFilter, type AuditItem } from './api'
import { actionLabel, actionTone, diffRows, entityLabel, fieldLabel } from './labels'

const PAGE_SIZE = 30
const ALL = 'all'

const TONE_STYLE = {
  green: 'bg-emerald-50 text-emerald-700 ring-emerald-200',
  blue: 'bg-blue-50 text-blue-700 ring-blue-200',
  red: 'bg-rose-50 text-rose-700 ring-rose-200',
  amber: 'bg-amber-50 text-amber-700 ring-amber-200',
  gray: 'bg-slate-100 text-slate-600 ring-slate-200',
} as const

function ActionBadge({ action }: { action: string }) {
  return (
    <span
      className={cn(
        'inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium whitespace-nowrap ring-1 ring-inset',
        TONE_STYLE[actionTone(action)],
      )}
    >
      {actionLabel(action)}
    </span>
  )
}

/** Tóm tắt 1 dòng: mô tả nếu có, nếu không thì liệt kê cột đã đổi. */
function summary(it: AuditItem): string {
  if (it.description) return it.description
  if (it.trash_state === 'deleted') return 'Xoá (đưa vào thùng rác)'
  if (it.trash_state === 'restored') return 'Lấy ra khỏi thùng rác'
  if (it.action === 'UPDATE' && it.changed_fields.length) return 'Đổi: ' + it.changed_fields.map(fieldLabel).join(', ')
  return ''
}

/** Nhật ký hệ thống: mọi thao tác ghi, đăng nhập, in, xuất file. Bộ lọc nằm trên URL. */
export default function AuditLogPage() {
  const [sp, setSp] = useSearchParams()
  const [q, setQ] = useState(sp.get('q') ?? '')
  const query = useDebounce(q.trim(), 300)
  const [openId, setOpenId] = useState<number | null>(null)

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

  const filter: AuditFilter = {
    from: sp.get('from') ?? undefined,
    to: sp.get('to') ?? undefined,
    action: sp.get('action') ?? undefined,
    entity_type: sp.get('entity_type') ?? undefined,
    entity_id: Number(sp.get('entity_id')) || undefined,
    user_id: Number(sp.get('user_id')) || undefined,
    q: sp.get('q') ?? undefined,
    page: Number(sp.get('page')) || 1,
    page_size: PAGE_SIZE,
  }
  const list = useQuery({
    queryKey: systemKeys.auditList(filter),
    queryFn: () => systemApi.auditLogs(filter),
    placeholderData: keepPreviousData,
  })
  const opts = useQuery({ queryKey: systemKeys.auditOptions, queryFn: systemApi.auditOptions, staleTime: 60_000 })
  const rows = list.data?.items ?? []
  const filtered = !!(
    filter.from ||
    filter.to ||
    filter.action ||
    filter.entity_type ||
    filter.entity_id ||
    filter.user_id ||
    filter.q
  )
  const userName = sp.get('user_name')

  return (
    <>
      <PageHeader
        title="Nhật ký hệ thống"
        description="Ai đã làm gì, lúc nào: thêm / sửa dữ liệu (kèm giá trị cũ và mới), đăng nhập, in phiếu, xuất file, khôi phục. Nhật ký không sửa, không xoá được."
      />
      <DataCard
        toolbar={
          <div className="grid gap-3 border-b p-4">
            <div className="flex flex-wrap items-end gap-3">
              <div className="relative w-full sm:w-72">
                <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground" />
                <Input
                  value={q}
                  onChange={(e) => setQ(e.target.value)}
                  placeholder="Tìm nội dung, tên đăng nhập, tên bản ghi…"
                  className="pl-9"
                  aria-label="Tìm trong nhật ký"
                />
              </div>
              <div className="grid gap-1">
                <Label htmlFor="from" className="text-xs text-muted-foreground">
                  Từ ngày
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
              <div className="grid w-44 gap-1">
                <Label className="text-xs text-muted-foreground">Hành động</Label>
                <Select value={filter.action ?? ALL} onValueChange={(v) => set({ action: v === ALL ? undefined : v })}>
                  <SelectTrigger className="w-full">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value={ALL}>Tất cả</SelectItem>
                    {opts.data?.actions.map((a) => (
                      <SelectItem key={a} value={a}>
                        {actionLabel(a)}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
              <div className="grid w-56 gap-1">
                <Label className="text-xs text-muted-foreground">Dữ liệu</Label>
                <Select
                  value={filter.entity_type ?? ALL}
                  onValueChange={(v) => set({ entity_type: v === ALL ? undefined : v, entity_id: undefined })}
                >
                  <SelectTrigger className="w-full">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value={ALL}>Tất cả</SelectItem>
                    {opts.data?.entity_types
                      .map((t) => ({ t, label: entityLabel(t) }))
                      .sort((a, b) => a.label.localeCompare(b.label, 'vi'))
                      .map(({ t, label }) => (
                        <SelectItem key={t} value={t}>
                          {label}
                        </SelectItem>
                      ))}
                  </SelectContent>
                </Select>
              </div>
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
            </div>
            {(filter.user_id || filter.entity_id) && (
              <div className="flex flex-wrap gap-2">
                {filter.user_id && (
                  <Chip icon={User} onRemove={() => set({ user_id: undefined, user_name: undefined })}>
                    Người thực hiện: {userName ?? `#${filter.user_id}`}
                  </Chip>
                )}
                {filter.entity_id && (
                  <Chip icon={History} onRemove={() => set({ entity_id: undefined })}>
                    Lịch sử của {entityLabel(filter.entity_type).toLowerCase()} #{filter.entity_id}
                  </Chip>
                )}
              </div>
            )}
          </div>
        }
        loading={list.isPending}
        error={list.error}
        empty={rows.length === 0}
        emptyIcon={ScrollText}
        emptyTitle={filtered ? 'Không có dòng nhật ký phù hợp' : 'Chưa có nhật ký'}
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
                <TableHead className="w-40 pl-4">Thời gian</TableHead>
                <TableHead>Người thực hiện</TableHead>
                <TableHead>Hành động</TableHead>
                <TableHead>Đối tượng</TableHead>
                <TableHead>Nội dung</TableHead>
                <TableHead className="hidden xl:table-cell">Địa chỉ IP</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {rows.map((it) => (
                <TableRow key={it.id} className="cursor-pointer" onClick={() => setOpenId(it.id)}>
                  <TableCell className="pl-4 text-sm whitespace-nowrap tabular-nums">{formatDateTime(it.occurred_at)}</TableCell>
                  <TableCell>
                    {it.username ? (
                      <>
                        <div className="text-sm font-medium">{it.full_name ?? it.username}</div>
                        <div className="text-xs text-muted-foreground">{it.username}</div>
                      </>
                    ) : (
                      <span className="text-sm text-muted-foreground italic">Hệ thống</span>
                    )}
                  </TableCell>
                  <TableCell>
                    <ActionBadge action={it.action} />
                  </TableCell>
                  <TableCell>
                    {it.entity_type && (
                      <>
                        <div className="text-sm">{entityLabel(it.entity_type)}</div>
                        <div className="max-w-56 truncate text-xs text-muted-foreground">
                          {it.entity_label ?? (it.entity_id ? `#${it.entity_id}` : '')}
                        </div>
                      </>
                    )}
                  </TableCell>
                  <TableCell className="max-w-md">
                    <div className="line-clamp-2 text-sm whitespace-normal text-muted-foreground">{summary(it)}</div>
                  </TableCell>
                  <TableCell className="hidden font-mono text-xs text-muted-foreground xl:table-cell">{it.ip_address}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        )}
      </DataCard>
      <AuditDetailDialog
        id={openId}
        onClose={() => setOpenId(null)}
        onFilterUser={(id, name) => {
          setOpenId(null)
          set({ user_id: String(id), user_name: name })
        }}
        onFilterEntity={(type, id) => {
          setOpenId(null)
          set({ entity_type: type, entity_id: String(id), action: undefined })
        }}
      />
    </>
  )
}

function Chip({ icon: Icon, children, onRemove }: { icon: typeof User; children: React.ReactNode; onRemove: () => void }) {
  return (
    <span className="inline-flex items-center gap-1.5 rounded-full border bg-muted/50 py-1 pr-1 pl-3 text-sm">
      <Icon className="size-3.5 text-muted-foreground" />
      {children}
      <button type="button" onClick={onRemove} className="rounded-full p-0.5 hover:bg-muted" aria-label="Bỏ lọc">
        <X className="size-3.5" />
      </button>
    </span>
  )
}

function AuditDetailDialog({
  id,
  onClose,
  onFilterUser,
  onFilterEntity,
}: {
  id: number | null
  onClose: () => void
  onFilterUser: (id: number, name: string) => void
  onFilterEntity: (type: string, id: number) => void
}) {
  const [all, setAll] = useState(false)
  const d = useQuery({
    queryKey: systemKeys.auditDetail(id ?? 0),
    queryFn: () => systemApi.auditLog(id!),
    enabled: id !== null,
  })
  const data = d.data
  const hasData = !!data && (data.old_data !== null || data.new_data !== null)
  const rows = data && hasData ? diffRows(data, all) : []
  const isUpdate = !!data?.old_data && data.changed_fields.length > 0

  return (
    <Dialog open={id !== null} onOpenChange={(o) => !o && onClose()}>
      <DialogContent className="max-h-[90svh] overflow-y-auto sm:max-w-3xl">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            Chi tiết nhật ký {data && <ActionBadge action={data.action} />}
          </DialogTitle>
          <DialogDescription>{data ? formatDateTime(data.occurred_at) : 'Đang tải…'}</DialogDescription>
        </DialogHeader>
        {d.isPending && <Skeleton className="h-40" />}
        {d.error && <p className="text-sm text-destructive">{errorMessage(d.error)}</p>}
        {data && (
          <div className="grid gap-4">
            <dl className="grid gap-x-6 gap-y-2 text-sm sm:grid-cols-[8rem_1fr]">
              <dt className="text-muted-foreground">Người thực hiện</dt>
              <dd>{data.username ? `${data.full_name ?? ''} (${data.username})` : 'Hệ thống (lúc khởi động / cài đặt)'}</dd>
              {data.entity_type && (
                <>
                  <dt className="text-muted-foreground">Đối tượng</dt>
                  <dd>
                    {entityLabel(data.entity_type)}
                    {data.entity_label && ` · ${data.entity_label}`}
                    {data.entity_id && <span className="text-muted-foreground"> (#{data.entity_id})</span>}
                  </dd>
                </>
              )}
              {data.description && (
                <>
                  <dt className="text-muted-foreground">Nội dung</dt>
                  <dd className="whitespace-pre-wrap">{data.description}</dd>
                </>
              )}
              {data.ip_address && (
                <>
                  <dt className="text-muted-foreground">Địa chỉ IP</dt>
                  <dd className="font-mono text-xs leading-5">{data.ip_address}</dd>
                </>
              )}
              {data.user_agent && (
                <>
                  <dt className="text-muted-foreground">Trình duyệt</dt>
                  <dd className="text-xs leading-5 break-all text-muted-foreground">{data.user_agent}</dd>
                </>
              )}
            </dl>

            {hasData && (
              <div className="grid gap-2">
                <div className="flex items-center justify-between gap-2">
                  <h3 className="text-sm font-semibold">{isUpdate ? 'Dữ liệu trước và sau khi sửa' : 'Dữ liệu'}</h3>
                  {isUpdate && (
                    <label className="flex items-center gap-2 text-sm text-muted-foreground">
                      <Checkbox checked={all} onCheckedChange={(c) => setAll(!!c)} /> Hiện cả cột không đổi
                    </label>
                  )}
                </div>
                <div className="overflow-hidden rounded-lg border">
                  <Table>
                    <TableHeader>
                      <TableRow className="bg-muted/40 hover:bg-muted/40">
                        <TableHead className="w-48 pl-3">Trường</TableHead>
                        {data.old_data && <TableHead>Trước</TableHead>}
                        <TableHead>{data.old_data ? 'Sau' : 'Giá trị'}</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {rows.map((r) => (
                        <TableRow key={r.field} className={cn(r.changed && all && 'bg-amber-50/60')}>
                          <TableCell className="pl-3 align-top text-sm">
                            <div>{r.label}</div>
                            {r.label !== r.field && <div className="font-mono text-[11px] text-muted-foreground">{r.field}</div>}
                          </TableCell>
                          {data.old_data && (
                            <TableCell className="align-top text-sm break-all whitespace-pre-wrap text-muted-foreground">
                              {r.old}
                            </TableCell>
                          )}
                          <TableCell
                            className={cn('align-top text-sm break-all whitespace-pre-wrap', r.changed && 'font-medium')}
                          >
                            {r.new}
                          </TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                </div>
              </div>
            )}

            <div className="flex flex-wrap justify-end gap-2">
              {data.user_id && (
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => onFilterUser(data.user_id!, data.full_name ?? data.username ?? '')}
                >
                  <User /> Thao tác khác của người này
                </Button>
              )}
              {data.entity_type && data.entity_id && (
                <Button variant="outline" size="sm" onClick={() => onFilterEntity(data.entity_type!, data.entity_id!)}>
                  <History /> Lịch sử bản ghi này
                </Button>
              )}
            </div>
          </div>
        )}
      </DialogContent>
    </Dialog>
  )
}

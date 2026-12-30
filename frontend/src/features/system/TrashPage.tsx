import { useEffect, useState } from 'react'
import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Loader2, RotateCcw, Search, Trash2 } from 'lucide-react'
import { useSearchParams } from 'react-router'
import { toast } from 'sonner'

import { PageHeader } from '@/components/common/PageHeader'
import { Pagination } from '@/components/common/Pagination'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { DataCard } from '@/features/catalog/components/DataCard'
import { errorMessage } from '@/lib/api'
import { formatDateTime } from '@/lib/format'
import { useDebounce } from '@/lib/useDebounce'

import { systemApi, systemKeys, type TrashFilter, type TrashItem } from './api'

const PAGE_SIZE = 20
const ALL = 'all'

/**
 * Thùng rác: bản ghi đã xoá (hàng hoá, nhà cung cấp, người dùng...). Mỗi người chỉ thấy loại dữ liệu mình có quyền quản lý.
 * Không có "xoá vĩnh viễn": dữ liệu không bao giờ bị xoá khỏi CSDL.
 */
export default function TrashPage() {
  const qc = useQueryClient()
  const [sp, setSp] = useSearchParams()
  const [q, setQ] = useState(sp.get('q') ?? '')
  const query = useDebounce(q.trim(), 300)
  const [confirm, setConfirm] = useState<TrashItem | null>(null)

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

  const filter: TrashFilter = {
    kind: sp.get('kind') ?? undefined,
    q: sp.get('q') ?? undefined,
    page: Number(sp.get('page')) || 1,
    page_size: PAGE_SIZE,
  }
  const summary = useQuery({ queryKey: systemKeys.trashSummary, queryFn: systemApi.trashSummary })
  const list = useQuery({
    queryKey: systemKeys.trashList(filter),
    queryFn: () => systemApi.trash(filter),
    placeholderData: keepPreviousData,
  })
  const kinds = summary.data?.items ?? []
  const totalAll = kinds.reduce((s, k) => s + k.count, 0)
  const rows = list.data?.items ?? []

  const restore = useMutation({
    mutationFn: (it: TrashItem) => systemApi.restore(it.kind, it.id),
    onSuccess: (_, it) => {
      toast.success(`Đã khôi phục ${it.kind_label.toLowerCase()} "${it.name}"`)
      setConfirm(null)
      // Bản ghi quay lại các danh sách / ô chọn ở mọi màn hình => làm mới toàn bộ dữ liệu đã tải.
      void qc.invalidateQueries()
    },
    onError: (e) => {
      setConfirm(null)
      toast.error(errorMessage(e), { duration: 8000 })
    },
  })

  return (
    <>
      <PageHeader
        title="Thùng rác"
        description="Dữ liệu đã xoá được giữ lại ở đây và khôi phục được bất cứ lúc nào. Phiếu bán hàng không xoá được (chỉ huỷ) nên không có trong thùng rác."
      />
      <DataCard
        toolbar={
          <div className="flex flex-wrap items-center justify-between gap-3 border-b p-4">
            <Tabs value={filter.kind ?? ALL} onValueChange={(v) => set({ kind: v === ALL ? undefined : v })}>
              <TabsList className="h-auto flex-wrap">
                <TabsTrigger value={ALL}>
                  Tất cả <Count n={totalAll} />
                </TabsTrigger>
                {/* chỉ hiện loại đang có bản ghi (và loại đang chọn) cho gọn */}
                {kinds
                  .filter((k) => k.count > 0 || k.key === filter.kind)
                  .map((k) => (
                    <TabsTrigger key={k.key} value={k.key}>
                      {k.label} <Count n={k.count} />
                    </TabsTrigger>
                  ))}
              </TabsList>
            </Tabs>
            <div className="relative w-full sm:w-72">
              <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground" />
              <Input
                value={q}
                onChange={(e) => setQ(e.target.value)}
                placeholder="Tìm tên, mã, lý do xoá…"
                className="pl-9"
                aria-label="Tìm trong thùng rác"
              />
            </div>
          </div>
        }
        loading={list.isPending}
        error={list.error}
        empty={rows.length === 0}
        emptyIcon={Trash2}
        emptyTitle={filter.q ? 'Không tìm thấy bản ghi phù hợp' : 'Thùng rác trống'}
        emptyDescription={filter.q ? undefined : 'Dữ liệu bị xoá sẽ hiện ở đây để khôi phục khi cần.'}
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
                <TableHead className="pl-4">Dữ liệu</TableHead>
                <TableHead>Loại</TableHead>
                <TableHead>Xoá lúc</TableHead>
                <TableHead className="hidden md:table-cell">Người xoá</TableHead>
                <TableHead>Lý do</TableHead>
                <TableHead className="w-32 pr-4" />
              </TableRow>
            </TableHeader>
            <TableBody>
              {rows.map((it) => (
                <TableRow key={`${it.kind}-${it.id}`}>
                  <TableCell className="pl-4">
                    <div className="font-medium">{it.name}</div>
                    {it.code && <div className="font-mono text-xs text-muted-foreground">{it.code}</div>}
                  </TableCell>
                  <TableCell className="text-sm text-muted-foreground">{it.kind_label}</TableCell>
                  <TableCell className="text-sm whitespace-nowrap tabular-nums">{formatDateTime(it.deleted_at)}</TableCell>
                  <TableCell className="hidden text-sm md:table-cell">{it.deleted_by_name ?? '—'}</TableCell>
                  <TableCell className="max-w-xs">
                    <div className="line-clamp-2 text-sm whitespace-normal text-muted-foreground">{it.delete_reason ?? '—'}</div>
                  </TableCell>
                  <TableCell className="pr-4 text-right">
                    <Button variant="outline" size="sm" onClick={() => setConfirm(it)}>
                      <RotateCcw /> Khôi phục
                    </Button>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        )}
      </DataCard>

      <AlertDialog open={!!confirm} onOpenChange={(o) => !o && !restore.isPending && setConfirm(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Khôi phục {confirm?.kind_label.toLowerCase()}?</AlertDialogTitle>
            <AlertDialogDescription>
              <span className="font-medium text-foreground">
                {confirm?.code ? `${confirm.code} - ` : ''}
                {confirm?.name}
              </span>{' '}
              sẽ trở lại danh sách với trạng thái như trước khi xoá. Thao tác được ghi vào nhật ký hệ thống.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel disabled={restore.isPending}>Không</AlertDialogCancel>
            <AlertDialogAction
              disabled={restore.isPending}
              onClick={(e) => {
                e.preventDefault()
                if (confirm) restore.mutate(confirm)
              }}
            >
              {restore.isPending ? <Loader2 className="animate-spin" /> : <RotateCcw />} Khôi phục
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  )
}

function Count({ n }: { n: number }) {
  return <span className="ml-1 rounded-full bg-muted px-1.5 text-xs text-muted-foreground tabular-nums">{n}</span>
}

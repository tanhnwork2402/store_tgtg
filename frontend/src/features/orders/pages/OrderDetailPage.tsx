import { useState, type ReactNode } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Ban, ClipboardList, History, PackageOpen, Pencil, Printer, UserRound, Users } from 'lucide-react'
import { Link, useParams } from 'react-router'
import { toast } from 'sonner'

import { BackLink } from '@/components/common/BackLink'
import { PageHeader } from '@/components/common/PageHeader'
import { PageLoader } from '@/components/common/PageLoader'
import { ReasonDialog } from '@/components/common/ReasonDialog'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Table, TableBody, TableCell, TableFooter, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { PERM, useCan } from '@/features/auth/permissions'
import { formatMoney, formatQuantity } from '@/features/catalog/api'
import { errorMessage } from '@/lib/api'
import { formatDateTime } from '@/lib/format'

import { GENDER_LABEL, ID_DOC_LABEL, ORDER_TITLE, orderKeys, ordersApi, type Order, type Revision } from '../api'
import { Section } from '../components/FormParts'
import { StatusBadge, TypeBadge } from '../components/OrderBadges'
import { formatBirth, formatDate, moneyToWords, ordersListPath } from '../helpers'

export default function OrderDetailPage() {
  const id = Number(useParams().id)
  const can = useCan()
  const qc = useQueryClient()
  const [cancelOpen, setCancelOpen] = useState(false)
  const [historyOpen, setHistoryOpen] = useState(false)
  const order = useQuery({ queryKey: orderKeys.detail(id), queryFn: () => ordersApi.get(id) })
  const cancel = useMutation({
    mutationFn: (reason: string) => ordersApi.cancel(id, reason, order.data!.version),
    onSuccess: (o) => {
      toast.success(`Đã huỷ phiếu ${o.order_no}`)
      qc.setQueryData(orderKeys.detail(id), o)
      void qc.invalidateQueries({ queryKey: orderKeys.all })
    },
  })

  if (order.isPending) return <PageLoader />
  if (order.error) return <p className="text-sm text-destructive">{errorMessage(order.error)}</p>
  const o = order.data
  const tpc = o.order_type === 'COOKED_FOOD'
  const s = o.sender
  const d = o.detainee

  return (
    <>
      <BackLink to={ordersListPath()}>Danh sách phiếu</BackLink>
      <PageHeader
        title={o.order_no}
        description={
          <span className="flex flex-wrap items-center gap-2">
            <TypeBadge type={o.order_type} />
            <StatusBadge status={o.status} editable={o.editable} />
            <span>
              {ORDER_TITLE[o.order_type]} · lập {formatDateTime(o.created_at)} bởi {o.created_by_name}
            </span>
          </span>
        }
        actions={
          <>
            <Button variant="outline" onClick={() => setHistoryOpen(true)}>
              <History /> Lịch sử
            </Button>
            {o.status === 'COMPLETED' && can(PERM.orderCancel) && (
              <Button variant="outline" className="text-destructive" onClick={() => setCancelOpen(true)}>
                <Ban /> Huỷ phiếu
              </Button>
            )}
            {o.editable && can(PERM.orderUpdate) && (
              <Button variant="outline" asChild>
                <Link to={`/orders/${o.id}/edit`}>
                  <Pencil /> Sửa
                </Link>
              </Button>
            )}
            <Button asChild>
              <Link to={`/orders/${o.id}/print`}>
                <Printer /> In phiếu
              </Link>
            </Button>
          </>
        }
      />

      {o.status === 'CANCELLED' && (
        <Alert variant="destructive" className="mb-4">
          <Ban />
          <AlertTitle>Phiếu đã huỷ — không tính doanh thu</AlertTitle>
          <AlertDescription>
            Huỷ lúc {formatDateTime(o.cancelled_at)} bởi {o.cancelled_by_name}. Lý do: {o.cancel_reason}
          </AlertDescription>
        </Alert>
      )}

      <div className="grid gap-4 xl:grid-cols-3">
        <Section title="Thông tin phiếu" icon={ClipboardList}>
          <Info
            rows={[
              ['Đơn vị', `${o.location_name} (${o.location_code})`],
              ['Ngày mua', formatDate(o.order_date)],
              [
                'Hạn sửa',
                o.status === 'CANCELLED'
                  ? '—'
                  : o.editable
                    ? `Còn sửa được đến ${formatDateTime(o.editable_until)}`
                    : 'Đã hết hạn sửa',
              ],
              ['Sửa lần cuối', o.version > 1 ? `${formatDateTime(o.updated_at)} · ${o.updated_by_name}` : '—'],
              ['Đã in', `${o.printed_count} lần`],
              ['Ghi chú', o.note],
            ]}
          />
        </Section>
        <Section title="Người gửi" icon={UserRound}>
          <Info
            rows={[
              ['Họ tên', <b key="n">{s.full_name}</b>],
              ['Quan hệ', s.relationship_text],
              ...(tpc
                ? ([
                    ['Ngày sinh', formatBirth(s.birth_date, s.birth_year)],
                    ['Giới tính', s.gender ? GENDER_LABEL[s.gender] : null],
                    [s.id_doc_type ? ID_DOC_LABEL[s.id_doc_type] : 'Giấy tờ', s.id_number],
                    ['Ngày cấp', formatBirth(s.id_issue_date, s.id_issue_year)],
                    ['Nơi cấp', s.id_issue_place],
                    ['Nơi thường trú', s.permanent_address],
                  ] as [string, ReactNode][])
                : ([
                    ['Năm sinh', formatBirth(s.birth_date, s.birth_year)],
                    ['Địa chỉ', s.permanent_address],
                  ] as [string, ReactNode][])),
            ]}
          />
        </Section>
        <Section title="Người nhận (người TGTG)" icon={Users}>
          <Info
            rows={[
              ['Họ tên', <b key="n">{d.full_name}</b>],
              ['Tên gọi khác', d.alias],
              [tpc ? 'Ngày sinh' : 'Năm sinh', formatBirth(d.birth_date, d.birth_year)],
              ['Giới tính', d.gender ? GENDER_LABEL[d.gender] : null],
              ['Nơi thường trú', d.permanent_address],
              ['Hành vi phạm tội', d.offense],
              ['Số giam', d.detention_no],
              ['Buồng / khu', [d.cell_no, d.zone].filter(Boolean).join(' · ')],
            ]}
          />
        </Section>
      </div>

      <Section title={`Hàng hoá (${o.items.length} mặt hàng)`} icon={PackageOpen} className="mt-4">
        <ItemsTable order={o} />
      </Section>

      <ReasonDialog
        open={cancelOpen}
        onOpenChange={setCancelOpen}
        title={`Huỷ phiếu ${o.order_no}?`}
        description="Phiếu huỷ vẫn xem và in lại được (có dấu ĐÃ HUỶ), không tính vào doanh thu. Không thể bỏ huỷ."
        confirmLabel="Huỷ phiếu"
        destructive
        reasonLabel="Lý do huỷ"
        onConfirm={(reason) => cancel.mutateAsync(reason)}
      />
      <HistoryDialog orderId={o.id} open={historyOpen} onOpenChange={setHistoryOpen} />
    </>
  )
}

function Info({ rows }: { rows: [string, ReactNode][] }) {
  return (
    <dl className="grid grid-cols-[8.5rem_1fr] gap-x-3 gap-y-2 text-sm">
      {rows
        .filter(([, v]) => v !== null && v !== undefined && v !== '' && v !== '—')
        .map(([k, v]) => (
          <div key={k} className="contents">
            <dt className="text-muted-foreground">{k}</dt>
            <dd className="min-w-0 break-words">{v}</dd>
          </div>
        ))}
    </dl>
  )
}

function ItemsTable({ order, compact }: { order: Order; compact?: boolean }) {
  const tpc = order.order_type === 'COOKED_FOOD'
  return (
    <div className="overflow-x-auto rounded-lg border">
      <Table>
        <TableHeader>
          <TableRow className="bg-muted/40 hover:bg-muted/40">
            <TableHead className="w-10 text-center">#</TableHead>
            <TableHead>Tên hàng</TableHead>
            {!compact && <TableHead className="hidden md:table-cell">Loại hàng</TableHead>}
            <TableHead>Số lượng</TableHead>
            <TableHead className="text-right">Đơn giá</TableHead>
            <TableHead className="text-right">Thành tiền</TableHead>
            <TableHead className={tpc ? '' : 'hidden lg:table-cell'}>Nơi mua</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {order.items.map((it) => (
            <TableRow key={it.id}>
              <TableCell className="text-center text-muted-foreground tabular-nums">{it.line_no}</TableCell>
              <TableCell className="font-medium">{it.product_name}</TableCell>
              {!compact && <TableCell className="hidden text-muted-foreground md:table-cell">{it.category_name}</TableCell>}
              <TableCell className="whitespace-nowrap">
                {formatQuantity(it.quantity, it.small_unit_name, it.large_unit_name, it.conversion_rate)}
              </TableCell>
              <TableCell className="text-right whitespace-nowrap tabular-nums">
                {formatMoney(it.unit_price)}
                <span className="text-xs text-muted-foreground"> /{it.small_unit_name.toLowerCase()}</span>
              </TableCell>
              <TableCell className="text-right font-medium whitespace-nowrap tabular-nums">
                {formatMoney(it.line_amount)}
              </TableCell>
              <TableCell className={tpc ? '' : 'hidden lg:table-cell'}>{it.supplier_name ?? '—'}</TableCell>
            </TableRow>
          ))}
        </TableBody>
        <TableFooter>
          <TableRow>
            <TableCell colSpan={compact ? 4 : 5} className="text-right">
              Tổng cộng
              <div className="text-xs font-normal text-muted-foreground">{moneyToWords(order.total_amount)}</div>
            </TableCell>
            <TableCell className="text-right text-base tabular-nums">{formatMoney(order.total_amount)}</TableCell>
            <TableCell className={tpc ? '' : 'hidden lg:table-cell'} />
          </TableRow>
        </TableFooter>
      </Table>
    </div>
  )
}

const ACTION_LABEL: Record<Revision['action'], string> = { CREATE: 'Lập phiếu', UPDATE: 'Sửa phiếu', CANCEL: 'Huỷ phiếu' }

/** Lịch sử phiên bản: mỗi lần lập / sửa / huỷ, kèm bản chụp phiếu tại thời điểm đó. */
function HistoryDialog({ orderId, open, onOpenChange }: { orderId: number; open: boolean; onOpenChange: (o: boolean) => void }) {
  const list = useQuery({ queryKey: orderKeys.revisions(orderId), queryFn: () => ordersApi.revisions(orderId), enabled: open })
  const [selected, setSelected] = useState<number | null>(null)
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[85vh] overflow-y-auto sm:max-w-4xl">
        <DialogHeader>
          <DialogTitle>Lịch sử phiên bản</DialogTitle>
          <DialogDescription>Mỗi lần lập, sửa, huỷ đều lưu lại toàn bộ phiếu tại thời điểm đó.</DialogDescription>
        </DialogHeader>
        {list.isPending ? (
          <p className="text-sm text-muted-foreground">Đang tải…</p>
        ) : list.error ? (
          <p className="text-sm text-destructive">{errorMessage(list.error)}</p>
        ) : (
          <ol className="grid gap-2">
            {list.data
              .slice()
              .reverse()
              .map((r) => (
                <li key={r.id} className="rounded-lg border">
                  <button
                    type="button"
                    className="flex w-full flex-wrap items-center justify-between gap-2 px-3 py-2 text-left text-sm hover:bg-muted/50"
                    onClick={() => setSelected(selected === r.id ? null : r.id)}
                  >
                    <span>
                      <b>
                        #{r.revision_no} · {ACTION_LABEL[r.action]}
                      </b>
                      <span className="text-muted-foreground">
                        {' '}
                        · {formatDateTime(r.changed_at)} · {r.changed_by_name}
                      </span>
                      {r.reason && <span className="block text-xs text-muted-foreground">Lý do: {r.reason}</span>}
                    </span>
                    <span className="tabular-nums">{formatMoney(r.snapshot.total_amount)}</span>
                  </button>
                  {selected === r.id && (
                    <div className="border-t p-3 text-sm">
                      <p className="mb-2 text-muted-foreground">
                        Ngày mua {formatDate(r.snapshot.order_date)} · Người gửi {r.snapshot.sender.full_name} · Người nhận{' '}
                        {r.snapshot.detainee.full_name}
                      </p>
                      <ItemsTable order={r.snapshot} compact />
                    </div>
                  )}
                </li>
              ))}
          </ol>
        )}
      </DialogContent>
    </Dialog>
  )
}

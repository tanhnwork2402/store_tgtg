import { useState } from 'react'
import { keepPreviousData, useQuery, useQueryClient } from '@tanstack/react-query'
import { KeyRound, MailQuestion } from 'lucide-react'
import { Link } from 'react-router'
import { toast } from 'sonner'

import { EmptyState } from '@/components/common/EmptyState'
import { PageHeader } from '@/components/common/PageHeader'
import { Pagination } from '@/components/common/Pagination'
import { ReasonDialog } from '@/components/common/ReasonDialog'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { errorMessage } from '@/lib/api'
import { formatDateTime } from '@/lib/format'

import { userKeys, usersApi, type ResetRow } from '../api'
import { StatusBadge } from '../components/StatusBadge'
import { useUserActions } from '../useUserActions'

const STATUS_LABEL = { PENDING: 'Đang chờ', DONE: 'Đã cấp mật khẩu', REJECTED: 'Đã từ chối' } as const

/** Yêu cầu "Quên mật khẩu": admin xác minh đúng người rồi cấp mật khẩu tạm (hệ thống offline, không gửi email). */
export default function PasswordResetsPage() {
  const qc = useQueryClient()
  const [status, setStatus] = useState<keyof typeof STATUS_LABEL>('PENDING')
  const [page, setPage] = useState(1)
  const [rejecting, setRejecting] = useState<ResetRow | null>(null)
  const [resetting, setResetting] = useState<ResetRow | null>(null)
  const { showTemp, dialogs } = useUserActions()
  const list = useQuery({
    queryKey: userKeys.resets(status, page),
    queryFn: () => usersApi.resets(status, page),
    placeholderData: keepPreviousData,
  })
  const refresh = () => qc.invalidateQueries({ queryKey: userKeys.all })

  return (
    <>
      <PageHeader
        title="Yêu cầu đặt lại mật khẩu"
        description="Người dùng bấm “Quên mật khẩu” ở màn hình đăng nhập. Hãy xác minh trực tiếp đúng người trước khi cấp mật khẩu tạm."
      />
      <Card className="gap-0 py-0">
        <div className="border-b p-4">
          <Tabs
            value={status}
            onValueChange={(v) => {
              setStatus(v as keyof typeof STATUS_LABEL)
              setPage(1)
            }}
          >
            <TabsList>
              {Object.entries(STATUS_LABEL).map(([k, v]) => (
                <TabsTrigger key={k} value={k}>
                  {v}
                </TabsTrigger>
              ))}
            </TabsList>
          </Tabs>
        </div>
        <Table>
          <TableHeader>
            <TableRow className="bg-muted/40 hover:bg-muted/40">
              <TableHead className="pl-4">Người yêu cầu</TableHead>
              <TableHead>Ghi chú</TableHead>
              <TableHead>Thời điểm</TableHead>
              {status === 'PENDING' ? <TableHead className="text-right pr-4">Xử lý</TableHead> : <TableHead>Người xử lý</TableHead>}
            </TableRow>
          </TableHeader>
          <TableBody>
            {list.data?.items.map((r) => (
              <TableRow key={r.id}>
                <TableCell className="pl-4">
                  <Link to={`/admin/users/${r.user_id}`} className="grid leading-tight hover:underline">
                    <span className="font-medium">{r.full_name}</span>
                    <span className="text-xs text-muted-foreground">@{r.username}</span>
                  </Link>
                  {r.user_status !== 'ACTIVE' && <StatusBadge user={{ status: r.user_status, locked_until: null }} className="mt-1" />}
                </TableCell>
                <TableCell className="max-w-xs text-sm whitespace-normal">{r.request_note ?? <span className="text-muted-foreground">—</span>}</TableCell>
                <TableCell className="text-sm text-muted-foreground">{formatDateTime(r.created_at)}</TableCell>
                {status === 'PENDING' ? (
                  <TableCell className="pr-4 text-right">
                    <div className="flex justify-end gap-2">
                      <Button size="sm" variant="outline" onClick={() => setRejecting(r)}>
                        Từ chối
                      </Button>
                      <Button size="sm" onClick={() => setResetting(r)} disabled={r.user_status === 'PENDING'}>
                        <KeyRound /> Cấp mật khẩu tạm
                      </Button>
                    </div>
                  </TableCell>
                ) : (
                  <TableCell className="text-sm">
                    <div>{r.handled_by_name ?? '—'}</div>
                    <div className="text-xs text-muted-foreground">
                      {formatDateTime(r.handled_at)}
                      {r.handle_note ? ` · ${r.handle_note}` : ''}
                    </div>
                  </TableCell>
                )}
              </TableRow>
            ))}
          </TableBody>
        </Table>
        {list.isError && <p className="p-4 text-sm text-destructive">{errorMessage(list.error)}</p>}
        {list.data?.items.length === 0 && (
          <EmptyState icon={MailQuestion} title={status === 'PENDING' ? 'Không có yêu cầu nào đang chờ' : 'Chưa có dữ liệu'} />
        )}
        {list.data && list.data.total > 0 && (
          <Pagination page={page} pageSize={list.data.page_size} total={list.data.total} onPageChange={setPage} />
        )}
      </Card>

      <ReasonDialog
        open={!!rejecting}
        onOpenChange={(o) => !o && setRejecting(null)}
        title="Từ chối yêu cầu"
        description={`Từ chối yêu cầu đặt lại mật khẩu của ${rejecting?.full_name}. Mật khẩu hiện tại của họ không đổi.`}
        confirmLabel="Từ chối"
        destructive
        onConfirm={async (reason) => {
          await usersApi.rejectReset(rejecting!.id, reason)
          toast.success('Đã từ chối yêu cầu')
          void refresh()
        }}
      />
      <ReasonDialog
        open={!!resetting}
        onOpenChange={(o) => !o && setResetting(null)}
        title="Cấp mật khẩu tạm"
        description={`Đã xác minh đúng ${resetting?.full_name} (@${resetting?.username})? Mật khẩu cũ sẽ hết hiệu lực, người dùng bị đăng xuất khỏi mọi máy.`}
        confirmLabel="Cấp mật khẩu tạm"
        requireReason={false}
        onConfirm={async () => {
          const r = await usersApi.resetPassword(resetting!.user_id)
          void refresh()
          showTemp(r, 'Đã cấp mật khẩu tạm')
        }}
      />
      {dialogs}
    </>
  )
}

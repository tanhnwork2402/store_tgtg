import { useState } from 'react'
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { Search, UserPlus, Users } from 'lucide-react'
import { Link, useSearchParams } from 'react-router'

import { EmptyState } from '@/components/common/EmptyState'
import { PageHeader } from '@/components/common/PageHeader'
import { Pagination } from '@/components/common/Pagination'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Skeleton } from '@/components/ui/skeleton'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useAuth } from '@/features/auth/useAuth'
import { RES, useCatalog, type Location } from '@/features/catalog/api'
import { errorMessage } from '@/lib/api'
import { formatDateTime, initials } from '@/lib/format'
import { useDebounce } from '@/lib/useDebounce'

import { userKeys, usersApi } from '../api'
import { CreateUserDialog } from '../components/CreateUserDialog'
import { StatusBadge } from '../components/StatusBadge'
import { UserActionsMenu } from '../components/UserActionsMenu'
import { useUserActions } from '../useUserActions'

const PAGE_SIZE = 20

export default function UsersPage() {
  const { user: me } = useAuth()
  const [searchParams] = useSearchParams()
  // Mở từ thông báo "chờ duyệt": /admin/users?status=PENDING
  const [status, setStatus] = useState(() => searchParams.get('status') ?? 'ALL')
  const [q, setQ] = useState('')
  const [page, setPage] = useState(1)
  const [creating, setCreating] = useState(false)
  const query = useDebounce(q.trim(), 300)
  const params = { q: query, status: status === 'ALL' ? '' : status, page, page_size: PAGE_SIZE }

  const list = useQuery({
    queryKey: userKeys.list(params),
    queryFn: () => usersApi.list(params),
    placeholderData: keepPreviousData, // giữ dữ liệu trang cũ khi chuyển trang, đỡ nháy
  })
  const counts = useQuery({ queryKey: userKeys.pendingCounts, queryFn: usersApi.pendingCounts })
  const { run, showTemp, dialogs } = useUserActions()
  const locations = useCatalog<Location>(RES.locations)
  const locationName = new Map((locations.data ?? []).map((l) => [l.id, l.name]))
  const pending = counts.data?.pending_users ?? 0

  return (
    <>
      <PageHeader
        title="Người dùng"
        description="Duyệt đăng ký, tạo tài khoản, khoá / mở khoá, đặt lại mật khẩu và phân vai trò."
        actions={
          <Button onClick={() => setCreating(true)}>
            <UserPlus /> Thêm người dùng
          </Button>
        }
      />

      <Card className="gap-0 py-0">
        <div className="flex flex-wrap items-center justify-between gap-3 border-b p-4">
          <Tabs
            value={status}
            onValueChange={(v) => {
              setStatus(v)
              setPage(1)
            }}
          >
            <TabsList>
              <TabsTrigger value="ALL">Tất cả</TabsTrigger>
              <TabsTrigger value="PENDING">
                Chờ duyệt
                {pending > 0 && (
                  <span className="ml-1 rounded-full bg-amber-500 px-1.5 text-[11px] leading-4 text-white">{pending}</span>
                )}
              </TabsTrigger>
              <TabsTrigger value="ACTIVE">Hoạt động</TabsTrigger>
              <TabsTrigger value="LOCKED">Đã khoá</TabsTrigger>
            </TabsList>
          </Tabs>
          <div className="relative w-full sm:w-72">
            <Search className="pointer-events-none absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground" />
            <Input
              value={q}
              onChange={(e) => {
                setQ(e.target.value)
                setPage(1)
              }}
              placeholder="Tìm họ tên, tên đăng nhập, SĐT…"
              className="pl-8"
              aria-label="Tìm người dùng"
            />
          </div>
        </div>

        <Table>
          <TableHeader>
            <TableRow className="bg-muted/40 hover:bg-muted/40">
              <TableHead className="pl-4">Người dùng</TableHead>
              <TableHead className="hidden md:table-cell">Cấp bậc / Chức vụ / Đơn vị</TableHead>
              <TableHead>Vai trò</TableHead>
              <TableHead>Trạng thái</TableHead>
              <TableHead className="hidden lg:table-cell">Đăng nhập gần nhất</TableHead>
              <TableHead className="w-12" />
            </TableRow>
          </TableHeader>
          <TableBody>
            {list.isPending &&
              Array.from({ length: 5 }, (_, i) => (
                <TableRow key={i}>
                  <TableCell colSpan={6} className="px-4">
                    <Skeleton className="h-8 w-full" />
                  </TableCell>
                </TableRow>
              ))}
            {list.data?.items.map((u) => (
              <TableRow key={u.id}>
                <TableCell className="pl-4">
                  <Link to={`/admin/users/${u.id}`} className="flex items-center gap-3 hover:underline-offset-2">
                    <Avatar className="size-9">
                      <AvatarFallback className="bg-primary/10 text-xs font-semibold text-primary">
                        {initials(u.full_name)}
                      </AvatarFallback>
                    </Avatar>
                    <div className="grid leading-tight">
                      <span className="font-medium hover:underline">
                        {u.full_name}
                        {u.id === me?.id && <span className="ml-1 text-xs text-muted-foreground">(bạn)</span>}
                      </span>
                      <span className="text-xs text-muted-foreground">@{u.username}</span>
                    </div>
                  </Link>
                </TableCell>
                <TableCell className="hidden text-sm md:table-cell">
                  {[u.rank, u.position].filter(Boolean).join(' · ') || <span className="text-muted-foreground">—</span>}
                  {u.location_id && locationName.get(u.location_id) && (
                    <div className="text-xs text-muted-foreground">{locationName.get(u.location_id)}</div>
                  )}
                </TableCell>
                <TableCell>
                  <div className="flex flex-wrap gap-1">
                    {u.roles.length === 0 && <span className="text-xs text-muted-foreground">Chưa có</span>}
                    {u.roles.map((r) => (
                      <span key={r.id} className="rounded-md bg-secondary px-1.5 py-0.5 text-xs font-medium text-secondary-foreground">
                        {r.name}
                      </span>
                    ))}
                  </div>
                </TableCell>
                <TableCell>
                  <StatusBadge user={u} />
                </TableCell>
                <TableCell className="hidden text-sm text-muted-foreground lg:table-cell">
                  {formatDateTime(u.last_login_at)}
                </TableCell>
                <TableCell className="pr-4 text-right">
                  <UserActionsMenu user={u} selfId={me?.id} onAction={run} />
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>

        {list.isError && <p className="p-4 text-sm text-destructive">{errorMessage(list.error)}</p>}
        {list.data && list.data.items.length === 0 && (
          <EmptyState
            icon={Users}
            title={query || status !== 'ALL' ? 'Không tìm thấy người dùng phù hợp' : 'Chưa có người dùng'}
            description={query ? 'Thử từ khoá khác (gõ không dấu cũng được).' : undefined}
          />
        )}
        {list.data && list.data.total > 0 && (
          <Pagination page={page} pageSize={PAGE_SIZE} total={list.data.total} onPageChange={setPage} />
        )}
      </Card>

      <CreateUserDialog open={creating} onOpenChange={setCreating} onCreated={(r) => showTemp(r, 'Đã tạo tài khoản')} />
      {dialogs}
    </>
  )
}

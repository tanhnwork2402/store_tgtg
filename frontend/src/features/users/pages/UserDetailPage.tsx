import { useState } from 'react'
import { zodResolver } from '@hookform/resolvers/zod'
import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { ArrowLeft, Info, ShieldAlert } from 'lucide-react'
import { Controller, useForm } from 'react-hook-form'
import { Link, useNavigate, useParams } from 'react-router'
import { toast } from 'sonner'

import { FormAlert } from '@/components/common/FormAlert'
import { FormField } from '@/components/common/FormField'
import { PageLoader } from '@/components/common/PageLoader'
import { Pagination } from '@/components/common/Pagination'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useCan } from '@/features/auth/permissions'
import { useAuth } from '@/features/auth/useAuth'
import { LocationSelect } from '@/features/catalog/components/LocationSelect'
import { usePermissionList } from '@/features/roles/api'
import NotFoundPage from '@/pages/NotFoundPage'
import { ApiError, errorMessage } from '@/lib/api'
import { applyServerErrors } from '@/lib/form'
import { formatDateTime, initials } from '@/lib/format'

import { allowedActions, FAILURE_REASONS, userKeys, usersApi, type UserDetail } from '../api'
import { OverrideMatrix, type OverrideMap } from '../components/OverrideMatrix'
import { RoleChecklist } from '../components/RoleChecklist'
import { StatusBadge } from '../components/StatusBadge'
import { UserActionsMenu } from '../components/UserActionsMenu'
import { profileSchema, type ProfileValues } from '../schemas'
import { useUserActions } from '../useUserActions'

export default function UserDetailPage() {
  const id = Number(useParams().id)
  const navigate = useNavigate()
  const { user: me } = useAuth()
  const detail = useQuery({ queryKey: userKeys.detail(id), queryFn: () => usersApi.get(id), enabled: id > 0 })
  const { run, dialogs } = useUserActions({ onDeleted: () => navigate('/admin/users', { replace: true }) })

  if (detail.isPending) return <PageLoader />
  if (detail.isError) {
    if (detail.error instanceof ApiError && detail.error.status === 404) return <NotFoundPage />
    return <p className="text-sm text-destructive">{errorMessage(detail.error)}</p>
  }
  const u = detail.data
  const self = u.id === me?.id
  // Admin gốc / chính mình: không đổi vai trò, quyền riêng (backend cũng chặn).
  const locked = u.is_system || self
  const actions = allowedActions(u, me?.id)

  return (
    <>
      <Button variant="ghost" size="sm" asChild className="mb-3 -ml-2 text-muted-foreground">
        <Link to="/admin/users">
          <ArrowLeft /> Danh sách người dùng
        </Link>
      </Button>

      <div className="mb-6 flex flex-wrap items-center justify-between gap-4">
        <div className="flex items-center gap-4">
          <Avatar className="size-14">
            <AvatarFallback className="bg-primary/10 text-lg font-semibold text-primary">{initials(u.full_name)}</AvatarFallback>
          </Avatar>
          <div>
            <h1 className="flex flex-wrap items-center gap-2 text-2xl font-semibold tracking-tight">
              {u.full_name}
              <StatusBadge user={u} />
            </h1>
            <p className="text-sm text-muted-foreground">
              @{u.username}
              {u.is_system && ' · Tài khoản quản trị gốc'}
              {self && ' · Tài khoản của bạn'}
            </p>
          </div>
        </div>
        {actions.length > 0 && (
          <div className="flex items-center gap-2">
            {u.status === 'PENDING' && <Button onClick={() => run('approve', u)}>Duyệt tài khoản</Button>}
            {u.status !== 'PENDING' && (
              <Button variant="outline" onClick={() => run('reset', u)}>
                Đặt lại mật khẩu
              </Button>
            )}
            <UserActionsMenu user={u} selfId={me?.id} onAction={run} showView={false} />
          </div>
        )}
      </div>

      {u.pending_reset && (
        <Alert className="mb-4 border-amber-200 bg-amber-50 text-amber-900">
          <ShieldAlert />
          <AlertDescription className="text-amber-900">
            Người dùng này đang yêu cầu đặt lại mật khẩu. Xác minh đúng người rồi bấm "Đặt lại mật khẩu".
          </AlertDescription>
        </Alert>
      )}

      <Tabs defaultValue="info">
        <TabsList className="mb-4">
          <TabsTrigger value="info">Thông tin</TabsTrigger>
          <TabsTrigger value="roles">Vai trò</TabsTrigger>
          <TabsTrigger value="permissions">Quyền riêng</TabsTrigger>
          <TabsTrigger value="history">Lịch sử đăng nhập</TabsTrigger>
        </TabsList>
        <TabsContent value="info">
          <ProfileTab user={u} />
        </TabsContent>
        <TabsContent value="roles">
          <RolesTab user={u} locked={locked} />
        </TabsContent>
        <TabsContent value="permissions">
          <PermissionsTab user={u} locked={locked} />
        </TabsContent>
        <TabsContent value="history">
          <HistoryTab userId={u.id} />
        </TabsContent>
      </Tabs>
      {dialogs}
    </>
  )
}

function useSaveDetail() {
  const qc = useQueryClient()
  return (d: UserDetail) => {
    qc.setQueryData(userKeys.detail(d.id), d)
    void qc.invalidateQueries({ queryKey: ['users', 'list'] })
  }
}

function ProfileTab({ user }: { user: UserDetail }) {
  const save = useSaveDetail()
  const qc = useQueryClient()
  const { user: me } = useAuth()
  const [formError, setFormError] = useState('')
  const form = useForm<ProfileValues>({
    resolver: zodResolver(profileSchema),
    values: {
      full_name: user.full_name,
      rank: user.rank ?? '',
      position: user.position ?? '',
      phone: user.phone ?? '',
      location_id: user.location_id,
    },
  })
  const { errors, isDirty } = form.formState
  const update = useMutation({
    mutationFn: (v: ProfileValues) => usersApi.updateProfile(user.id, v),
    onSuccess: (d) => {
      save(d)
      if (d.id === me?.id) void qc.invalidateQueries({ queryKey: ['auth', 'me'] })
      toast.success('Đã lưu thông tin')
    },
    onError: (e) => setFormError(applyServerErrors(e, form.setError)),
  })

  return (
    <div className="grid gap-4 lg:grid-cols-3">
      <Card className="lg:col-span-2">
        <CardHeader>
          <CardTitle className="text-base">Hồ sơ</CardTitle>
        </CardHeader>
        <CardContent>
          <form
            noValidate
            className="grid gap-4"
            onSubmit={form.handleSubmit((v) => {
              setFormError('')
              update.mutate(v)
            })}
          >
            <FormAlert message={formError} />
            <div className="grid gap-4 sm:grid-cols-2">
              <FormField id="full_name" label="Họ và tên" required error={errors.full_name?.message} className="sm:col-span-2">
                <Input id="full_name" {...form.register('full_name')} />
              </FormField>
              <FormField id="rank" label="Cấp bậc" error={errors.rank?.message}>
                <Input id="rank" {...form.register('rank')} />
              </FormField>
              <FormField id="position" label="Chức vụ" error={errors.position?.message}>
                <Input id="position" {...form.register('position')} />
              </FormField>
              <FormField id="phone" label="Số điện thoại" error={errors.phone?.message}>
                <Input id="phone" inputMode="tel" {...form.register('phone')} />
              </FormField>
              <FormField id="location_id" label="Đơn vị công tác" error={errors.location_id?.message} hint="Mặc định khi lập phiếu">
                <Controller
                  control={form.control}
                  name="location_id"
                  render={({ field }) => <LocationSelect id="location_id" value={field.value} onChange={field.onChange} />}
                />
              </FormField>
            </div>
            <div className="flex justify-end gap-2">
              <Button type="button" variant="outline" disabled={!isDirty || update.isPending} onClick={() => form.reset()}>
                Huỷ thay đổi
              </Button>
              <Button type="submit" disabled={!isDirty || update.isPending}>
                {update.isPending ? 'Đang lưu…' : 'Lưu thông tin'}
              </Button>
            </div>
          </form>
        </CardContent>
      </Card>
      <Card>
        <CardHeader>
          <CardTitle className="text-base">Tài khoản</CardTitle>
        </CardHeader>
        <CardContent>
          <dl className="grid gap-3 text-sm">
            {[
              ['Tên đăng nhập', user.username],
              ['Ngày tạo', formatDateTime(user.created_at)],
              ['Ngày duyệt', formatDateTime(user.approved_at)],
              ['Đổi mật khẩu lần cuối', formatDateTime(user.password_changed_at)],
              ['Đăng nhập gần nhất', formatDateTime(user.last_login_at)],
              ['Khoá tạm đến', user.locked_until ? formatDateTime(user.locked_until) : 'Không'],
              ['Bắt đổi mật khẩu', user.must_change_password ? 'Có (đang dùng mật khẩu tạm)' : 'Không'],
            ].map(([k, v]) => (
              <div key={k} className="flex justify-between gap-4">
                <dt className="text-muted-foreground">{k}</dt>
                <dd className="text-right font-medium">{v}</dd>
              </div>
            ))}
          </dl>
        </CardContent>
      </Card>
    </div>
  )
}

function LockedNote({ user }: { user: UserDetail }) {
  return (
    <Alert className="mb-4">
      <Info />
      <AlertDescription>
        {user.is_system
          ? 'Tài khoản quản trị gốc luôn có vai trò Quản trị viên, không thay đổi được.'
          : 'Bạn không thể tự thay đổi vai trò, quyền của chính mình. Hãy nhờ quản trị viên khác.'}
      </AlertDescription>
    </Alert>
  )
}

function RolesTab({ user, locked }: { user: UserDetail; locked: boolean }) {
  const save = useSaveDetail()
  const initial = user.roles.map((r) => r.id)
  const [roleIds, setRoleIds] = useState<number[]>(initial)
  const [error, setError] = useState('')
  const dirty = [...roleIds].sort().join() !== [...initial].sort().join()
  const update = useMutation({
    mutationFn: () => usersApi.setRoles(user.id, roleIds),
    onSuccess: (d) => {
      save(d)
      toast.success('Đã cập nhật vai trò')
    },
    onError: (e) => setError(e instanceof ApiError && e.fields.role_ids ? e.fields.role_ids : errorMessage(e)),
  })
  return (
    <Card>
      <CardHeader>
        <CardTitle className="text-base">Vai trò</CardTitle>
        <CardDescription>Người dùng có mọi quyền của các vai trò được chọn. Thay đổi có hiệu lực ngay.</CardDescription>
      </CardHeader>
      <CardContent className="grid gap-4">
        {locked && <LockedNote user={user} />}
        {user.status === 'PENDING' && !locked && (
          <Alert>
            <Info />
            <AlertDescription>Tài khoản đang chờ duyệt: chọn vai trò trong hộp thoại "Duyệt tài khoản".</AlertDescription>
          </Alert>
        )}
        <FormAlert message={error} />
        <div className="max-w-2xl">
          <RoleChecklist value={roleIds} onChange={setRoleIds} disabled={locked || user.status === 'PENDING'} />
        </div>
        {!locked && user.status !== 'PENDING' && (
          <div className="flex gap-2">
            <Button
              onClick={() => {
                setError('')
                update.mutate()
              }}
              disabled={!dirty || update.isPending}
            >
              {update.isPending ? 'Đang lưu…' : 'Lưu vai trò'}
            </Button>
            <Button variant="outline" disabled={!dirty || update.isPending} onClick={() => setRoleIds(initial)}>
              Huỷ thay đổi
            </Button>
          </div>
        )}
      </CardContent>
    </Card>
  )
}

function PermissionsTab({ user, locked }: { user: UserDetail; locked: boolean }) {
  const save = useSaveDetail()
  const can = useCan()
  const perms = usePermissionList()
  const initial: OverrideMap = Object.fromEntries(user.overrides.map((o) => [o.permission_id, o.effect]))
  const [value, setValue] = useState<OverrideMap>(initial)
  const [error, setError] = useState('')
  const toList = (m: OverrideMap) =>
    Object.entries(m)
      .filter(([, e]) => e)
      .map(([id, effect]) => ({ permission_id: Number(id), effect: effect! }))
  const key = (m: OverrideMap) => JSON.stringify(toList(m).sort((a, b) => a.permission_id - b.permission_id))
  const dirty = key(value) !== key(initial)

  const update = useMutation({
    mutationFn: () => usersApi.setOverrides(user.id, toList(value)),
    onSuccess: (d) => {
      save(d)
      toast.success('Đã cập nhật quyền riêng')
    },
    onError: (e) => setError(errorMessage(e)),
  })

  return (
    <Card>
      <CardHeader>
        <CardTitle className="text-base">Quyền riêng</CardTitle>
        <CardDescription>
          Ngoại lệ cho riêng người này: <b>Cho phép</b> thêm quyền mà vai trò không có, <b>Từ chối</b> bỏ quyền dù vai trò có.
          Quyền bạn không có thì không cấp / bỏ được.
        </CardDescription>
      </CardHeader>
      <CardContent className="grid gap-4">
        {locked && <LockedNote user={user} />}
        <FormAlert message={error} />
        {perms.data ? (
          <OverrideMatrix
            permissions={perms.data}
            rolePermissions={user.role_permissions}
            value={value}
            onChange={setValue}
            canEdit={(code) => can(code)}
            readOnly={locked}
          />
        ) : (
          <PageLoader />
        )}
        {!locked && (
          <div className="flex gap-2">
            <Button
              onClick={() => {
                setError('')
                update.mutate()
              }}
              disabled={!dirty || update.isPending}
            >
              {update.isPending ? 'Đang lưu…' : 'Lưu quyền riêng'}
            </Button>
            <Button variant="outline" disabled={!dirty || update.isPending} onClick={() => setValue(initial)}>
              Huỷ thay đổi
            </Button>
          </div>
        )}
      </CardContent>
    </Card>
  )
}

function HistoryTab({ userId }: { userId: number }) {
  const [page, setPage] = useState(1)
  const q = useQuery({
    queryKey: userKeys.loginHistory(userId, page),
    queryFn: () => usersApi.loginHistory(userId, page),
    placeholderData: keepPreviousData,
  })
  return (
    <Card className="gap-0 py-0">
      <Table>
        <TableHeader>
          <TableRow className="bg-muted/40 hover:bg-muted/40">
            <TableHead className="pl-4">Thời điểm</TableHead>
            <TableHead>Kết quả</TableHead>
            <TableHead>Địa chỉ IP</TableHead>
            <TableHead className="hidden md:table-cell">Trình duyệt</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {q.data?.items.map((r) => (
            <TableRow key={r.id}>
              <TableCell className="pl-4">{formatDateTime(r.created_at)}</TableCell>
              <TableCell>
                {r.success ? (
                  <span className="text-emerald-700">Thành công</span>
                ) : (
                  <span className="text-rose-700">{FAILURE_REASONS[r.failure_reason ?? ''] ?? 'Thất bại'}</span>
                )}
              </TableCell>
              <TableCell className="font-mono text-xs">{r.ip_address ?? '—'}</TableCell>
              <TableCell className="hidden max-w-md truncate text-xs text-muted-foreground md:table-cell" title={r.user_agent ?? ''}>
                {r.user_agent ?? '—'}
              </TableCell>
            </TableRow>
          ))}
          {q.data?.items.length === 0 && (
            <TableRow>
              <TableCell colSpan={4} className="py-8 text-center text-sm text-muted-foreground">
                Chưa có lần đăng nhập nào
              </TableCell>
            </TableRow>
          )}
        </TableBody>
      </Table>
      {q.data && q.data.total > 0 && (
        <Pagination page={page} pageSize={q.data.page_size} total={q.data.total} onPageChange={setPage} />
      )}
    </Card>
  )
}

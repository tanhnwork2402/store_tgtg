import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { ArrowLeft, Info, Trash2 } from 'lucide-react'
import { Link, useNavigate, useParams } from 'react-router'
import { toast } from 'sonner'

import { FormAlert } from '@/components/common/FormAlert'
import { FormField } from '@/components/common/FormField'
import { PageLoader } from '@/components/common/PageLoader'
import { ReasonDialog } from '@/components/common/ReasonDialog'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { useCan } from '@/features/auth/permissions'
import NotFoundPage from '@/pages/NotFoundPage'
import { ApiError, errorMessage } from '@/lib/api'
import { cn } from '@/lib/utils'

import { groupByModule, roleKeys, rolesApi, usePermissionList, type RoleDetail } from '../api'

/** Trang thêm (/admin/roles/new) và sửa (/admin/roles/:id) vai trò. */
export default function RoleEditPage() {
  const param = useParams().id
  const isNew = param === 'new'
  const id = Number(param)
  const role = useQuery({ queryKey: roleKeys.detail(id), queryFn: () => rolesApi.get(id), enabled: !isNew && id > 0 })
  const perms = usePermissionList()

  if ((!isNew && role.isPending) || perms.isPending) return <PageLoader />
  if (role.isError) {
    if (role.error instanceof ApiError && role.error.status === 404) return <NotFoundPage />
    return <p className="text-sm text-destructive">{errorMessage(role.error)}</p>
  }
  if (perms.isError) return <p className="text-sm text-destructive">{errorMessage(perms.error)}</p>
  // key: đổi vai trò => form khởi tạo lại từ dữ liệu mới
  return <RoleForm key={role.data?.id ?? 'new'} role={isNew ? undefined : role.data} />
}

function RoleForm({ role }: { role?: RoleDetail }) {
  const navigate = useNavigate()
  const qc = useQueryClient()
  const can = useCan()
  const permissions = usePermissionList().data ?? []
  const [code, setCode] = useState(role?.code ?? '')
  const [name, setName] = useState(role?.name ?? '')
  const [description, setDescription] = useState(role?.description ?? '')
  const [isActive, setIsActive] = useState(role?.is_active ?? true)
  const [selected, setSelected] = useState<number[]>(role?.permission_ids ?? [])
  const [errors, setErrors] = useState<Record<string, string>>({})
  const [formError, setFormError] = useState('')
  const [deleting, setDeleting] = useState(false)

  const isAdminRole = role?.code === 'ADMIN'
  const editable = (code: string) => !isAdminRole && can(code)

  const save = useMutation({
    mutationFn: () => {
      const input = { name, description, permission_ids: selected, is_active: isActive }
      return role ? rolesApi.update(role.id, input) : rolesApi.create({ ...input, code })
    },
    onSuccess: (d) => {
      void qc.invalidateQueries({ queryKey: roleKeys.all })
      // Có thể chính mình đang mang vai trò này => tải lại quyền của mình.
      void qc.invalidateQueries({ queryKey: ['auth', 'me'] })
      void qc.invalidateQueries({ queryKey: ['users'] })
      toast.success(role ? 'Đã lưu vai trò' : `Đã tạo vai trò ${d.name}`)
      navigate('/admin/roles')
    },
    onError: (e) => {
      if (e instanceof ApiError && Object.keys(e.fields).length > 0) {
        setErrors(e.fields)
        setFormError(e.fields.permission_ids ?? '')
      } else setFormError(errorMessage(e))
    },
  })

  const toggle = (ids: number[], on: boolean) =>
    setSelected((cur) => (on ? [...new Set([...cur, ...ids])] : cur.filter((x) => !ids.includes(x))))

  return (
    <>
      <Button variant="ghost" size="sm" asChild className="mb-3 -ml-2 text-muted-foreground">
        <Link to="/admin/roles">
          <ArrowLeft /> Vai trò & quyền
        </Link>
      </Button>
      <div className="mb-6 flex flex-wrap items-end justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">{role ? role.name : 'Thêm vai trò'}</h1>
          <p className="mt-1 text-sm text-muted-foreground">
            {role ? `Mã vai trò: ${role.code}` : 'Đặt tên vai trò và chọn các quyền của vai trò.'}
          </p>
        </div>
        {role && !role.is_system && (
          <Button variant="outline" className="text-destructive" onClick={() => setDeleting(true)}>
            <Trash2 /> Xoá vai trò
          </Button>
        )}
      </div>

      <form
        noValidate
        className="grid gap-4 xl:grid-cols-3"
        onSubmit={(e) => {
          e.preventDefault()
          setErrors({})
          setFormError('')
          if (!name.trim()) {
            setErrors({ name: 'Vui lòng nhập tên vai trò' })
            return
          }
          save.mutate()
        }}
      >
        <Card className="h-fit">
          <CardHeader>
            <CardTitle className="text-base">Thông tin</CardTitle>
          </CardHeader>
          <CardContent className="grid gap-4">
            {!role && (
              <FormField
                id="code"
                label="Mã vai trò"
                required
                error={errors.code}
                hint="Chữ IN HOA không dấu, số, gạch dưới. VD: THU_KHO. Không đổi được sau khi tạo."
              >
                <Input id="code" value={code} onChange={(e) => setCode(e.target.value.toUpperCase())} className="font-mono" />
              </FormField>
            )}
            <FormField id="name" label="Tên vai trò" required error={errors.name}>
              <Input id="name" value={name} onChange={(e) => setName(e.target.value)} />
            </FormField>
            <FormField id="description" label="Mô tả" error={errors.description}>
              <Textarea id="description" rows={3} value={description} onChange={(e) => setDescription(e.target.value)} />
            </FormField>
            {role && (
              <label className={cn('flex items-center gap-2 text-sm', role.is_system && 'opacity-60')}>
                <Checkbox
                  checked={isActive}
                  disabled={role.is_system}
                  onCheckedChange={(c) => setIsActive(c === true)}
                />
                Đang sử dụng
                {role.is_system && <span className="text-xs text-muted-foreground">(vai trò mặc định luôn bật)</span>}
              </label>
            )}
          </CardContent>
        </Card>

        <Card className="xl:col-span-2">
          <CardHeader>
            <CardTitle className="text-base">
              Quyền của vai trò{' '}
              <span className="font-normal text-muted-foreground">
                ({selected.length}/{permissions.length})
              </span>
            </CardTitle>
            <CardDescription>Bạn chỉ cấp / bỏ được những quyền mà chính bạn đang có.</CardDescription>
          </CardHeader>
          <CardContent className="grid gap-4">
            {isAdminRole && (
              <Alert>
                <Info />
                <AlertDescription>Vai trò Quản trị viên luôn có toàn bộ quyền, không chỉnh sửa được.</AlertDescription>
              </Alert>
            )}
            <FormAlert message={formError} />
            {groupByModule(permissions).map((g) => {
              const ids = g.items.filter((p) => editable(p.code)).map((p) => p.id)
              const all = g.items.every((p) => selected.includes(p.id))
              return (
                <div key={g.module} className="rounded-lg border">
                  <label className="flex items-center gap-2 border-b bg-muted/30 px-4 py-2 text-sm font-semibold">
                    <Checkbox
                      checked={all}
                      disabled={ids.length === 0}
                      onCheckedChange={(c) => toggle(ids, c === true)}
                      aria-label={`Chọn cả nhóm ${g.module}`}
                    />
                    {g.module}
                  </label>
                  <div className="grid gap-px sm:grid-cols-2">
                    {g.items.map((p) => (
                      <label
                        key={p.id}
                        className={cn(
                          'flex cursor-pointer items-start gap-3 px-4 py-2.5 hover:bg-muted/40',
                          !editable(p.code) && 'cursor-not-allowed opacity-60',
                        )}
                      >
                        <Checkbox
                          className="mt-0.5"
                          checked={selected.includes(p.id)}
                          disabled={!editable(p.code)}
                          onCheckedChange={(c) => toggle([p.id], c === true)}
                        />
                        <span className="grid gap-0.5">
                          <span className="text-sm font-medium">{p.name}</span>
                          <span className="text-xs text-muted-foreground">{p.description ?? p.code}</span>
                        </span>
                      </label>
                    ))}
                  </div>
                </div>
              )
            })}
            {!isAdminRole && (
              <div className="flex justify-end gap-2">
                <Button type="button" variant="outline" onClick={() => navigate('/admin/roles')} disabled={save.isPending}>
                  Huỷ
                </Button>
                <Button type="submit" disabled={save.isPending}>
                  {save.isPending ? 'Đang lưu…' : role ? 'Lưu vai trò' : 'Tạo vai trò'}
                </Button>
              </div>
            )}
          </CardContent>
        </Card>
      </form>

      {role && (
        <ReasonDialog
          open={deleting}
          onOpenChange={setDeleting}
          title="Xoá vai trò"
          description={`Vai trò "${role.name}" sẽ được chuyển vào thùng rác. Vai trò đang gán cho người dùng thì phải gỡ trước.`}
          confirmLabel="Xoá vai trò"
          destructive
          onConfirm={async (reason) => {
            await rolesApi.remove(role.id, reason)
            void qc.invalidateQueries({ queryKey: roleKeys.all })
            toast.success(`Đã xoá vai trò ${role.name}`)
            navigate('/admin/roles', { replace: true })
          }}
        />
      )}
    </>
  )
}

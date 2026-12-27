import { useState } from 'react'
import { zodResolver } from '@hookform/resolvers/zod'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { Controller, useForm } from 'react-hook-form'

import { FormAlert } from '@/components/common/FormAlert'
import { FormField } from '@/components/common/FormField'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { LocationSelect } from '@/features/catalog/components/LocationSelect'
import { applyServerErrors } from '@/lib/form'

import { userKeys, usersApi, type WithTempPassword } from '../api'
import { createUserSchema, type CreateUserValues } from '../schemas'
import { RoleChecklist } from './RoleChecklist'

const EMPTY: CreateUserValues = { username: '', full_name: '', rank: '', position: '', phone: '', location_id: null, role_ids: [] }

/** Admin tạo tài khoản mới: hệ thống sinh mật khẩu tạm, người dùng đổi ở lần đăng nhập đầu. */
export function CreateUserDialog({
  open,
  onOpenChange,
  onCreated,
}: {
  open: boolean
  onOpenChange: (o: boolean) => void
  onCreated: (r: WithTempPassword) => void
}) {
  const qc = useQueryClient()
  const [formError, setFormError] = useState('')
  const form = useForm<CreateUserValues>({ resolver: zodResolver(createUserSchema), defaultValues: EMPTY })
  const { errors } = form.formState

  const create = useMutation({
    mutationFn: usersApi.create,
    onSuccess: (r) => {
      void qc.invalidateQueries({ queryKey: userKeys.all })
      form.reset(EMPTY)
      onOpenChange(false)
      onCreated(r)
    },
    onError: (e) => setFormError(applyServerErrors(e, form.setError)),
  })

  return (
    <Dialog
      open={open}
      onOpenChange={(o) => {
        if (create.isPending) return
        if (!o) {
          form.reset(EMPTY)
          setFormError('')
        }
        onOpenChange(o)
      }}
    >
      <DialogContent className="max-h-[90svh] overflow-y-auto sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle>Thêm người dùng</DialogTitle>
          <DialogDescription>
            Tài khoản được kích hoạt ngay. Hệ thống sinh mật khẩu tạm để bạn báo cho người dùng.
          </DialogDescription>
        </DialogHeader>
        <form
          id="create-user"
          noValidate
          className="grid gap-4"
          onSubmit={form.handleSubmit((v) => {
            setFormError('')
            create.mutate(v)
          })}
        >
          <FormAlert message={formError} />
          <div className="grid gap-4 sm:grid-cols-2">
            <FormField id="cu-username" label="Tên đăng nhập" required error={errors.username?.message}>
              <Input id="cu-username" autoComplete="off" autoFocus {...form.register('username')} />
            </FormField>
            <FormField id="cu-full_name" label="Họ và tên" required error={errors.full_name?.message}>
              <Input id="cu-full_name" {...form.register('full_name')} />
            </FormField>
            <FormField id="cu-rank" label="Cấp bậc" error={errors.rank?.message}>
              <Input id="cu-rank" placeholder="VD: Thượng uý" {...form.register('rank')} />
            </FormField>
            <FormField id="cu-position" label="Chức vụ" error={errors.position?.message}>
              <Input id="cu-position" placeholder="VD: Cán bộ quản giáo" {...form.register('position')} />
            </FormField>
            <FormField id="cu-phone" label="Số điện thoại" error={errors.phone?.message}>
              <Input id="cu-phone" inputMode="tel" {...form.register('phone')} />
            </FormField>
            <FormField id="cu-location" label="Đơn vị công tác" error={errors.location_id?.message} hint="Mặc định khi lập phiếu">
              <Controller
                control={form.control}
                name="location_id"
                render={({ field }) => <LocationSelect id="cu-location" value={field.value} onChange={field.onChange} />}
              />
            </FormField>
          </div>
          <FormField id="cu-roles" label="Vai trò" required error={errors.role_ids?.message}>
            <Controller
              control={form.control}
              name="role_ids"
              render={({ field }) => <RoleChecklist value={field.value} onChange={field.onChange} />}
            />
          </FormField>
        </form>
        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)} disabled={create.isPending}>
            Huỷ
          </Button>
          <Button type="submit" form="create-user" disabled={create.isPending}>
            {create.isPending ? 'Đang tạo…' : 'Tạo tài khoản'}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

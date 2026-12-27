import { useMemo, useState } from 'react'
import { zodResolver } from '@hookform/resolvers/zod'
import { useMutation } from '@tanstack/react-query'
import { useForm } from 'react-hook-form'
import { useNavigate } from 'react-router'
import { toast } from 'sonner'
import type { z } from 'zod'

import { FormAlert } from '@/components/common/FormAlert'
import { FormField } from '@/components/common/FormField'
import { PasswordInput } from '@/components/common/PasswordInput'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { applyServerErrors } from '@/lib/form'

import { authApi, toCurrentUser } from '../api'
import { changePasswordSchema } from '../schemas'
import { useAuth, usePolicy, useSetAuthUser } from '../useAuth'

type FormValues = z.infer<ReturnType<typeof changePasswordSchema>>

export default function ChangePasswordPage() {
  const { user } = useAuth()
  const setUser = useSetAuthUser()
  const navigate = useNavigate()
  const minLength = usePolicy().data?.password_min_length ?? 8
  const schema = useMemo(() => changePasswordSchema(minLength), [minLength])
  const [formError, setFormError] = useState('')
  const forced = !!user?.must_change_password

  const form = useForm<FormValues>({
    resolver: zodResolver(schema),
    defaultValues: { current_password: '', new_password: '', confirm_password: '' },
  })
  const { errors } = form.formState

  const change = useMutation({
    mutationFn: (v: FormValues) => authApi.changePassword(v.current_password, v.new_password),
    onSuccess: (r) => {
      setUser(toCurrentUser(r))
      toast.success('Đã đổi mật khẩu. Các phiên đăng nhập khác đã bị đăng xuất.')
      navigate('/', { replace: true })
    },
    onError: (e) => setFormError(applyServerErrors(e, form.setError)),
  })

  return (
    <div className="mx-auto max-w-md">
      <Card>
        <CardHeader>
          <CardTitle className="text-xl">Đổi mật khẩu</CardTitle>
          <CardDescription>
            {forced
              ? 'Bạn đang dùng mật khẩu tạm. Vui lòng đặt mật khẩu mới để tiếp tục sử dụng hệ thống.'
              : 'Sau khi đổi, các phiên đăng nhập trên máy khác sẽ bị đăng xuất.'}
          </CardDescription>
        </CardHeader>
        <CardContent>
          <form
            noValidate
            className="grid gap-4"
            onSubmit={form.handleSubmit((v) => {
              setFormError('')
              change.mutate(v)
            })}
          >
            <FormAlert message={formError} />
            <FormField id="current_password" label="Mật khẩu hiện tại" required error={errors.current_password?.message}>
              <PasswordInput
                id="current_password"
                autoComplete="current-password"
                autoFocus
                {...form.register('current_password')}
              />
            </FormField>
            <FormField
              id="new_password"
              label="Mật khẩu mới"
              required
              error={errors.new_password?.message}
              hint={`Ít nhất ${minLength} ký tự, có cả chữ và số, không chứa tên đăng nhập`}
            >
              <PasswordInput id="new_password" autoComplete="new-password" {...form.register('new_password')} />
            </FormField>
            <FormField id="confirm_password" label="Nhập lại mật khẩu mới" required error={errors.confirm_password?.message}>
              <PasswordInput id="confirm_password" autoComplete="new-password" {...form.register('confirm_password')} />
            </FormField>
            <div className="flex gap-2">
              {!forced && (
                <Button type="button" variant="outline" className="flex-1" onClick={() => navigate(-1)}>
                  Huỷ
                </Button>
              )}
              <Button type="submit" className="flex-1" disabled={change.isPending}>
                {change.isPending ? 'Đang lưu…' : 'Đổi mật khẩu'}
              </Button>
            </div>
          </form>
        </CardContent>
      </Card>
    </div>
  )
}

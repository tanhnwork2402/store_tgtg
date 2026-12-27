import { useMemo, useState } from 'react'
import { zodResolver } from '@hookform/resolvers/zod'
import { useMutation } from '@tanstack/react-query'
import { useForm } from 'react-hook-form'
import { Link } from 'react-router'
import type { z } from 'zod'

import { FormAlert } from '@/components/common/FormAlert'
import { FormField } from '@/components/common/FormField'
import { PasswordInput } from '@/components/common/PasswordInput'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { applyServerErrors } from '@/lib/form'

import { authApi } from '../api'
import { registerSchema } from '../schemas'
import { usePolicy } from '../useAuth'

type FormValues = z.infer<ReturnType<typeof registerSchema>>

export default function RegisterPage() {
  const minLength = usePolicy().data?.password_min_length ?? 8
  const schema = useMemo(() => registerSchema(minLength), [minLength])
  const [formError, setFormError] = useState('')
  const [done, setDone] = useState('')

  const form = useForm<FormValues>({
    resolver: zodResolver(schema),
    defaultValues: { username: '', full_name: '', rank: '', position: '', phone: '', password: '', confirm_password: '' },
  })
  const { errors } = form.formState

  const register = useMutation({
    mutationFn: (v: FormValues) =>
      authApi.register({
        username: v.username,
        password: v.password,
        full_name: v.full_name,
        rank: v.rank,
        position: v.position,
        phone: v.phone,
      }),
    onSuccess: (res) => setDone(res.message),
    onError: (e) => setFormError(applyServerErrors(e, form.setError)),
  })

  if (done) {
    return (
      <Card>
        <CardHeader>
          <CardTitle className="text-xl">Đã gửi đăng ký</CardTitle>
        </CardHeader>
        <CardContent className="grid gap-4">
          <FormAlert variant="success" message={done} />
          <Button asChild>
            <Link to="/login">Về trang đăng nhập</Link>
          </Button>
        </CardContent>
      </Card>
    )
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle className="text-xl">Đăng ký tài khoản</CardTitle>
        <CardDescription>Tài khoản cần quản trị viên duyệt trước khi sử dụng</CardDescription>
      </CardHeader>
      <CardContent>
        <form
          noValidate
          className="grid gap-4"
          onSubmit={form.handleSubmit((v) => {
            setFormError('')
            register.mutate(v)
          })}
        >
          <FormAlert message={formError} />
          <FormField id="full_name" label="Họ và tên" required error={errors.full_name?.message}>
            <Input id="full_name" autoComplete="name" autoFocus {...form.register('full_name')} />
          </FormField>
          <div className="grid gap-4 sm:grid-cols-2">
            <FormField id="rank" label="Cấp bậc" error={errors.rank?.message}>
              <Input id="rank" {...form.register('rank')} />
            </FormField>
            <FormField id="position" label="Chức vụ" error={errors.position?.message}>
              <Input id="position" {...form.register('position')} />
            </FormField>
          </div>
          <FormField id="phone" label="Số điện thoại" error={errors.phone?.message}>
            <Input id="phone" type="tel" autoComplete="tel" {...form.register('phone')} />
          </FormField>
          <FormField
            id="username"
            label="Tên đăng nhập"
            required
            error={errors.username?.message}
            hint="Chữ không dấu, số, dấu chấm, gạch dưới (3-50 ký tự)"
          >
            <Input id="username" autoComplete="username" {...form.register('username')} />
          </FormField>
          <FormField
            id="password"
            label="Mật khẩu"
            required
            error={errors.password?.message}
            hint={`Ít nhất ${minLength} ký tự, có cả chữ và số`}
          >
            <PasswordInput id="password" autoComplete="new-password" {...form.register('password')} />
          </FormField>
          <FormField id="confirm_password" label="Nhập lại mật khẩu" required error={errors.confirm_password?.message}>
            <PasswordInput id="confirm_password" autoComplete="new-password" {...form.register('confirm_password')} />
          </FormField>
          <Button type="submit" disabled={register.isPending}>
            {register.isPending ? 'Đang gửi…' : 'Đăng ký'}
          </Button>
          <p className="text-center text-sm text-muted-foreground">
            Đã có tài khoản?{' '}
            <Link to="/login" className="font-medium text-foreground hover:underline">
              Đăng nhập
            </Link>
          </p>
        </form>
      </CardContent>
    </Card>
  )
}

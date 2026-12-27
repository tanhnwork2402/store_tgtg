import { useState } from 'react'
import { zodResolver } from '@hookform/resolvers/zod'
import { useMutation } from '@tanstack/react-query'
import { useForm } from 'react-hook-form'
import { Link, useLocation, useNavigate } from 'react-router'
import type { z } from 'zod'

import { FormAlert } from '@/components/common/FormAlert'
import { FormField } from '@/components/common/FormField'
import { PasswordInput } from '@/components/common/PasswordInput'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { applyServerErrors } from '@/lib/form'

import { authApi, toCurrentUser } from '../api'
import { loginSchema } from '../schemas'
import { useSetAuthUser } from '../useAuth'

type FormValues = z.infer<typeof loginSchema>

export default function LoginPage() {
  const navigate = useNavigate()
  const location = useLocation()
  const setUser = useSetAuthUser()
  // Thông báo khi bị đăng xuất tự động (hết phiên) - đọc 1 lần rồi xoá.
  const [notice] = useState(() => {
    const msg = sessionStorage.getItem('auth_notice') ?? ''
    sessionStorage.removeItem('auth_notice')
    return msg
  })
  const [formError, setFormError] = useState('')

  const form = useForm<FormValues>({ resolver: zodResolver(loginSchema), defaultValues: { username: '', password: '' } })
  const { errors } = form.formState

  const login = useMutation({
    mutationFn: (v: FormValues) => authApi.login(v.username, v.password),
    onSuccess: (r) => {
      const user = r.user
      setUser(toCurrentUser(r))
      const from = (location.state as { from?: string } | null)?.from
      navigate(user.must_change_password ? '/change-password' : (from ?? '/'), { replace: true })
    },
    onError: (e) => {
      setFormError(applyServerErrors(e, form.setError))
      form.resetField('password')
      form.setFocus('password')
    },
  })

  return (
    <Card>
      <CardHeader>
        <CardTitle className="text-xl">Đăng nhập</CardTitle>
        <CardDescription>Nhập tên đăng nhập và mật khẩu được cấp</CardDescription>
      </CardHeader>
      <CardContent>
        <form
          noValidate
          className="grid gap-4"
          onSubmit={form.handleSubmit((v) => {
            setFormError('')
            login.mutate(v)
          })}
        >
          <FormAlert message={formError || notice} />
          <FormField id="username" label="Tên đăng nhập" error={errors.username?.message}>
            <Input id="username" autoComplete="username" autoFocus {...form.register('username')} />
          </FormField>
          <FormField id="password" label="Mật khẩu" error={errors.password?.message}>
            <PasswordInput id="password" autoComplete="current-password" {...form.register('password')} />
          </FormField>
          <div className="-mt-1 text-right">
            <Link to="/forgot-password" className="text-sm text-muted-foreground hover:text-foreground hover:underline">
              Quên mật khẩu?
            </Link>
          </div>
          <Button type="submit" disabled={login.isPending}>
            {login.isPending ? 'Đang đăng nhập…' : 'Đăng nhập'}
          </Button>
          <p className="text-center text-sm text-muted-foreground">
            Chưa có tài khoản?{' '}
            <Link to="/register" className="font-medium text-foreground hover:underline">
              Đăng ký
            </Link>
          </p>
        </form>
      </CardContent>
    </Card>
  )
}

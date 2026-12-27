import { useState } from 'react'
import { zodResolver } from '@hookform/resolvers/zod'
import { useMutation } from '@tanstack/react-query'
import { useForm } from 'react-hook-form'
import { Link } from 'react-router'
import type { z } from 'zod'

import { FormAlert } from '@/components/common/FormAlert'
import { FormField } from '@/components/common/FormField'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { applyServerErrors } from '@/lib/form'

import { authApi } from '../api'
import { forgotSchema } from '../schemas'

type FormValues = z.infer<typeof forgotSchema>

export default function ForgotPasswordPage() {
  const [formError, setFormError] = useState('')
  const [done, setDone] = useState('')
  const form = useForm<FormValues>({ resolver: zodResolver(forgotSchema), defaultValues: { username: '', note: '' } })
  const { errors } = form.formState

  const send = useMutation({
    mutationFn: (v: FormValues) => authApi.forgotPassword(v.username, v.note),
    onSuccess: (res) => setDone(res.message),
    onError: (e) => setFormError(applyServerErrors(e, form.setError)),
  })

  return (
    <Card>
      <CardHeader>
        <CardTitle className="text-xl">Quên mật khẩu</CardTitle>
        <CardDescription>
          Gửi yêu cầu cho quản trị viên. Quản trị viên sẽ cấp mật khẩu tạm, bạn đổi mật khẩu ở lần đăng nhập sau.
        </CardDescription>
      </CardHeader>
      <CardContent>
        {done ? (
          <div className="grid gap-4">
            <FormAlert variant="success" message={done} />
            <Button asChild>
              <Link to="/login">Về trang đăng nhập</Link>
            </Button>
          </div>
        ) : (
          <form
            noValidate
            className="grid gap-4"
            onSubmit={form.handleSubmit((v) => {
              setFormError('')
              send.mutate(v)
            })}
          >
            <FormAlert message={formError} />
            <FormField id="username" label="Tên đăng nhập" required error={errors.username?.message}>
              <Input id="username" autoComplete="username" autoFocus {...form.register('username')} />
            </FormField>
            <FormField id="note" label="Ghi chú cho quản trị viên" error={errors.note?.message}>
              <Input id="note" placeholder="Ví dụ: Đội 2, ca sáng" {...form.register('note')} />
            </FormField>
            <Button type="submit" disabled={send.isPending}>
              {send.isPending ? 'Đang gửi…' : 'Gửi yêu cầu'}
            </Button>
            <Link to="/login" className="text-center text-sm text-muted-foreground hover:text-foreground hover:underline">
              Quay lại đăng nhập
            </Link>
          </form>
        )}
      </CardContent>
    </Card>
  )
}

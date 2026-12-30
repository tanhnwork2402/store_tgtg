import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Activity, ChevronRight, KeyRound, Loader2, Printer, RotateCcw, Save, ShieldCheck, Timer } from 'lucide-react'
import { Link } from 'react-router'
import { toast } from 'sonner'

import { PageHeader } from '@/components/common/PageHeader'
import { PageLoader } from '@/components/common/PageLoader'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { PERM, useCan } from '@/features/auth/permissions'
import { ApiError, errorMessage } from '@/lib/api'

import { systemApi, systemKeys, type SystemSettings } from './api'

type Key = keyof SystemSettings

/** Mô tả từng ô; min/max khớp backend internal/system/settings.go. */
const FIELDS: Record<Key, { label: string; unit: string; min: number; max: number; hint: string }> = {
  password_min_length: {
    label: 'Độ dài tối thiểu của mật khẩu',
    unit: 'ký tự',
    min: 6,
    max: 64,
    hint: 'Mật khẩu luôn phải có cả chữ và số. Áp dụng khi đặt / đổi mật khẩu mới, mật khẩu cũ vẫn dùng được.',
  },
  max_failed_logins: {
    label: 'Số lần nhập sai thì khoá tạm',
    unit: 'lần',
    min: 0,
    max: 100,
    hint: '0 = không khoá. Tài khoản quản trị gốc không bao giờ bị khoá.',
  },
  lockout_minutes: {
    label: 'Thời gian khoá tạm',
    unit: 'phút',
    min: 1,
    max: 1440,
    hint: 'Hết thời gian này tài khoản tự mở khoá; người quản lý cũng có thể mở khoá sớm.',
  },
  session_idle_minutes: {
    label: 'Tự đăng xuất khi không thao tác',
    unit: 'phút',
    min: 0,
    max: 1440,
    hint: '0 = không tự đăng xuất.',
  },
  session_max_hours: {
    label: 'Thời gian tối đa của 1 phiên đăng nhập',
    unit: 'giờ',
    min: 1,
    max: 8760,
    hint: '720 giờ = 30 ngày. Hết thời gian phải đăng nhập lại.',
  },
}

const DEFAULTS: SystemSettings = {
  password_min_length: 8,
  max_failed_logins: 10,
  lockout_minutes: 15,
  session_idle_minutes: 0,
  session_max_hours: 720,
}

export default function SettingsPage() {
  const q = useQuery({ queryKey: systemKeys.settings, queryFn: systemApi.settings })
  if (q.isPending) return <PageLoader />
  if (q.error) return <p className="text-sm text-destructive">{errorMessage(q.error)}</p>
  return <SettingsForm initial={q.data} />
}

function SettingsForm({ initial }: { initial: SystemSettings }) {
  const can = useCan()
  const qc = useQueryClient()
  // Giữ dạng chuỗi để người dùng xoá trắng ô rồi gõ lại được.
  const [v, setV] = useState<Record<Key, string>>(() => toText(initial))
  const [errors, setErrors] = useState<Record<string, string>>({})
  const dirty = (Object.keys(FIELDS) as Key[]).some((k) => v[k] !== String(initial[k]))

  const save = useMutation({
    mutationFn: () => systemApi.saveSettings(fromText(v)),
    onSuccess: (saved) => {
      qc.setQueryData(systemKeys.settings, saved)
      void qc.invalidateQueries({ queryKey: ['auth'] })
      setV(toText(saved))
      setErrors({})
      toast.success('Đã lưu cấu hình. Chính sách mới có hiệu lực ngay.')
    },
    onError: (e) => {
      setErrors(e instanceof ApiError ? e.fields : {})
      toast.error(errorMessage(e))
    },
  })

  const field = (k: Key) => {
    const f = FIELDS[k]
    return (
      <div className="grid content-start gap-1.5">
        <Label htmlFor={k}>{f.label}</Label>
        <div className="flex items-center gap-2">
          <Input
            id={k}
            type="number"
            inputMode="numeric"
            min={f.min}
            max={f.max}
            className="w-32 tabular-nums"
            value={v[k]}
            aria-invalid={!!errors[k]}
            onChange={(e) => setV({ ...v, [k]: e.target.value })}
          />
          <span className="text-sm text-muted-foreground">{f.unit}</span>
        </div>
        {errors[k] ? (
          <p className="text-sm text-destructive">{errors[k]}</p>
        ) : (
          <p className="text-xs text-muted-foreground">{f.hint}</p>
        )}
      </div>
    )
  }

  return (
    <>
      <PageHeader
        title="Cấu hình hệ thống"
        description="Chính sách mật khẩu và phiên đăng nhập. Mỗi lần lưu đều được ghi vào nhật ký hệ thống."
        actions={
          <>
            <Button variant="outline" onClick={() => setV(toText(DEFAULTS))} title="Điền lại giá trị mặc định (chưa lưu)">
              <RotateCcw /> Mặc định
            </Button>
            <Button onClick={() => save.mutate()} disabled={save.isPending || !dirty}>
              {save.isPending ? <Loader2 className="animate-spin" /> : <Save />} Lưu cấu hình
            </Button>
          </>
        }
      />
      <div className="grid gap-6 lg:grid-cols-[1fr_20rem]">
        <div className="grid content-start gap-6">
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                <KeyRound className="size-4 text-primary" /> Mật khẩu & khoá tài khoản
              </CardTitle>
              <CardDescription>Chống đoán mật khẩu: nhập sai nhiều lần liên tiếp thì tài khoản bị khoá tạm.</CardDescription>
            </CardHeader>
            <CardContent className="grid gap-6 sm:grid-cols-2">
              {field('password_min_length')}
              <div className="hidden sm:block" />
              {field('max_failed_logins')}
              {field('lockout_minutes')}
            </CardContent>
          </Card>
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                <Timer className="size-4 text-primary" /> Phiên đăng nhập
              </CardTitle>
              <CardDescription>Áp dụng cho mọi người dùng, kể cả các phiên đang mở.</CardDescription>
            </CardHeader>
            <CardContent className="grid gap-6 sm:grid-cols-2">
              {field('session_idle_minutes')}
              {field('session_max_hours')}
            </CardContent>
          </Card>
        </div>
        <div className="grid content-start gap-3">
          <h2 className="text-sm font-medium text-muted-foreground">Cấu hình khác</h2>
          {can(PERM.reportView) && (
            <LinkCard to="/reports/config" icon={Printer} title="Cấu hình in báo cáo" text="Tên cơ quan, địa danh, người ký" />
          )}
          {can(PERM.roleManage) && (
            <LinkCard to="/admin/roles" icon={ShieldCheck} title="Vai trò & quyền" text="Quyền của từng vai trò" />
          )}
          <LinkCard to="/system/health" icon={Activity} title="Kiểm tra hệ thống" text="Kết nối CSDL, phiên bản" />
        </div>
      </div>
    </>
  )
}

function LinkCard({ to, icon: Icon, title, text }: { to: string; icon: typeof Printer; title: string; text: string }) {
  return (
    <Link to={to} className="flex items-center gap-3 rounded-xl border bg-card p-4 shadow-xs transition-colors hover:bg-muted/50">
      <span className="grid size-9 place-items-center rounded-lg bg-primary/10 text-primary">
        <Icon className="size-4" />
      </span>
      <span className="grid flex-1">
        <span className="text-sm font-medium">{title}</span>
        <span className="text-xs text-muted-foreground">{text}</span>
      </span>
      <ChevronRight className="size-4 text-muted-foreground" />
    </Link>
  )
}

function toText(s: SystemSettings): Record<Key, string> {
  return Object.fromEntries(Object.entries(s).map(([k, n]) => [k, String(n)])) as Record<Key, string>
}

/** Ô trống / không phải số gửi -1 để backend báo lỗi đúng ô. */
function fromText(v: Record<Key, string>): SystemSettings {
  return Object.fromEntries(
    Object.entries(v).map(([k, s]) => [k, /^\d+$/.test(s.trim()) ? Number(s.trim()) : -1]),
  ) as SystemSettings
}

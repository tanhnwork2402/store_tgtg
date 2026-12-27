import { useQuery } from '@tanstack/react-query'
import { CheckCircle2, Database, ShieldCheck, XCircle } from 'lucide-react'
import { Link } from 'react-router'

import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { Badge } from '@/components/ui/badge'
import { Card, CardAction, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import type { User } from '@/features/auth/api'
import { fetchHealth } from '@/features/system/api'

function Row({ label, value }: { label: string; value: React.ReactNode }) {
  return (
    <div className="flex items-center justify-between gap-3 py-2 text-sm">
      <span className="text-muted-foreground">{label}</span>
      <span className="text-right font-medium">{value}</span>
    </div>
  )
}

export function AccountCard({ user }: { user: User }) {
  const initials = user.full_name
    .trim()
    .split(/\s+/)
    .slice(-2)
    .map((w) => w[0])
    .join('')
    .toUpperCase()
  return (
    <Card>
      <CardHeader>
        <CardTitle className="text-base">Tài khoản của bạn</CardTitle>
      </CardHeader>
      <CardContent>
        <div className="flex items-center gap-3">
          <Avatar className="size-12">
            <AvatarFallback className="bg-primary text-primary-foreground">{initials}</AvatarFallback>
          </Avatar>
          <div className="min-w-0">
            <p className="truncate font-medium">{user.full_name}</p>
            <p className="truncate text-sm text-muted-foreground">@{user.username}</p>
          </div>
        </div>
        <div className="mt-4 divide-y">
          <Row label="Cấp bậc" value={user.rank ?? '—'} />
          <Row label="Chức vụ" value={user.position ?? '—'} />
          <Row
            label="Loại tài khoản"
            value={
              user.is_system ? (
                <Badge className="gap-1">
                  <ShieldCheck className="size-3" /> Quản trị gốc
                </Badge>
              ) : (
                <Badge variant="secondary">Người dùng</Badge>
              )
            }
          />
        </div>
      </CardContent>
    </Card>
  )
}

export function SystemStatusCard() {
  const q = useQuery({ queryKey: ['system', 'health', 'dashboard'], queryFn: ({ signal }) => fetchHealth(signal), retry: false })
  const ok = q.data?.status === 'ok'
  return (
    <Card>
      <CardHeader>
        <CardTitle className="text-base">Tình trạng hệ thống</CardTitle>
        <CardAction>
          <Link to="/system/health" className="text-xs text-primary hover:underline">
            Chi tiết
          </Link>
        </CardAction>
      </CardHeader>
      <CardContent>
        {q.isPending ? (
          <div className="grid gap-2">
            <Skeleton className="h-5" />
            <Skeleton className="h-5" />
            <Skeleton className="h-5" />
          </div>
        ) : (
          <>
            <div
              className={`flex items-center gap-2 rounded-lg p-3 text-sm ${ok ? 'bg-emerald-50 text-emerald-700' : 'bg-red-50 text-red-700'}`}
            >
              {ok ? <CheckCircle2 className="size-4" /> : <XCircle className="size-4" />}
              {ok ? 'Hoạt động bình thường' : (q.data?.database.error ?? q.error?.message ?? 'Có sự cố')}
            </div>
            <div className="mt-2 divide-y">
              <Row
                label="Cơ sở dữ liệu"
                value={
                  <span className="inline-flex items-center gap-1">
                    <Database className="size-3.5 text-muted-foreground" />
                    {q.data?.database.name ?? '—'}
                  </span>
                }
              />
              <Row label="PostgreSQL" value={q.data?.database.server_version ?? '—'} />
              <Row label="Phiên bản ứng dụng" value={q.data?.app_version ?? '—'} />
            </div>
          </>
        )}
      </CardContent>
    </Card>
  )
}

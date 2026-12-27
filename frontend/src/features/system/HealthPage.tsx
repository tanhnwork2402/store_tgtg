import { useQuery } from '@tanstack/react-query'
import { CheckCircle2, Database, RefreshCw, Server, XCircle } from 'lucide-react'

import { PageHeader } from '@/components/common/PageHeader'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'

import { fetchHealth } from './api'

type State =
  | { kind: 'loading' }
  | { kind: 'ok'; data: Awaited<ReturnType<typeof fetchHealth>>; checkedAt: Date }
  | { kind: 'error'; message: string; checkedAt: Date }

export default function HealthPage() {
  const q = useQuery({
    queryKey: ['system', 'health'],
    queryFn: ({ signal }) => fetchHealth(signal),
    retry: false,
    gcTime: 0, // luôn kiểm tra mới khi mở trang
  })
  const state: State = q.isFetching
    ? { kind: 'loading' }
    : q.isError
      ? { kind: 'error', message: q.error.message, checkedAt: new Date(q.errorUpdatedAt) }
      : q.data
        ? { kind: 'ok', data: q.data, checkedAt: new Date(q.dataUpdatedAt) }
        : { kind: 'loading' }
  const check = () => void q.refetch()

  const db = state.kind === 'ok' ? state.data.database : null
  const allOk = state.kind === 'ok' && state.data.status === 'ok'

  return (
    <div className="w-full">
      <div className="flex flex-col gap-4">
        <PageHeader
          title="Kiểm tra hệ thống"
          description="Tình trạng máy chủ ứng dụng và cơ sở dữ liệu"
          actions={
            <Button variant="outline" onClick={check} disabled={state.kind === 'loading'}>
              <RefreshCw className={state.kind === 'loading' ? 'animate-spin' : ''} />
              Kiểm tra lại
            </Button>
          }
        />

        {state.kind === 'error' && (
          <Alert variant="destructive">
            <XCircle />
            <AlertTitle>{state.message}</AlertTitle>
            <AlertDescription>Hãy kiểm tra chương trình máy chủ (file .exe) đang chạy.</AlertDescription>
          </Alert>
        )}
        {state.kind === 'ok' && (
          allOk ? (
            <Alert>
              <CheckCircle2 className="text-emerald-600" />
              <AlertTitle>Hệ thống sẵn sàng</AlertTitle>
              <AlertDescription>Máy chủ ứng dụng và cơ sở dữ liệu đều hoạt động bình thường.</AlertDescription>
            </Alert>
          ) : (
            <Alert variant="destructive">
              <XCircle />
              <AlertTitle>{db?.error ?? 'Cơ sở dữ liệu gặp sự cố'}</AlertTitle>
              <AlertDescription>Kiểm tra dịch vụ PostgreSQL đã chạy chưa, rồi bấm "Kiểm tra lại".</AlertDescription>
            </Alert>
          )
        )}

        <div className="grid gap-4 sm:grid-cols-2">
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                <Server className="size-4" /> Máy chủ ứng dụng
              </CardTitle>
              <CardDescription>Backend Go</CardDescription>
            </CardHeader>
            <CardContent>
              <dl className="grid gap-2 text-sm">
                <Row label="Trạng thái" value={<StatusBadge ok={state.kind === 'ok'} loading={state.kind === 'loading'} />} />
                <Row label="Phiên bản" value={state.kind === 'ok' ? state.data.app_version : '-'} />
                <Row
                  label="Giờ máy chủ"
                  value={state.kind === 'ok' ? new Date(state.data.server_time).toLocaleString('vi-VN') : '-'}
                />
              </dl>
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                <Database className="size-4" /> Cơ sở dữ liệu
              </CardTitle>
              <CardDescription>PostgreSQL</CardDescription>
            </CardHeader>
            <CardContent>
              <dl className="grid gap-2 text-sm">
                <Row
                  label="Kết nối"
                  value={<StatusBadge ok={!!db?.connected} loading={state.kind === 'loading'} />}
                />
                <Row label="Tên CSDL" value={db?.name ?? '-'} />
                <Row label="User ứng dụng" value={db?.user ?? '-'} />
                <Row label="Phiên bản PostgreSQL" value={db?.server_version ?? '-'} />
                <Row label="Phiên bản migration" value={db ? String(db.migration_version) : '-'} />
              </dl>
            </CardContent>
          </Card>
        </div>

        {state.kind !== 'loading' && (
          <p className="text-center text-xs text-muted-foreground">
            Kiểm tra lúc {state.checkedAt.toLocaleTimeString('vi-VN')}
          </p>
        )}
      </div>
    </div>
  )
}

function Row({ label, value }: { label: string; value: React.ReactNode }) {
  return (
    <div className="flex items-center justify-between gap-4">
      <dt className="text-muted-foreground">{label}</dt>
      <dd className="text-right font-medium">{value}</dd>
    </div>
  )
}

function StatusBadge({ ok, loading }: { ok: boolean; loading: boolean }) {
  if (loading) return <Badge variant="secondary">Đang kiểm tra…</Badge>
  return ok ? (
    <Badge className="bg-emerald-600 text-white hover:bg-emerald-600">Hoạt động</Badge>
  ) : (
    <Badge variant="destructive">Lỗi</Badge>
  )
}

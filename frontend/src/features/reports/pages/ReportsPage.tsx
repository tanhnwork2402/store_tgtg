import { useQuery } from '@tanstack/react-query'
import { FileBarChart2, Loader2, Maximize2, Settings2 } from 'lucide-react'
import { Link, useNavigate, useSearchParams } from 'react-router'

import { PageHeader } from '@/components/common/PageHeader'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { PERM, useCan } from '@/features/auth/permissions'
import { todayISO } from '@/features/orders/helpers'
import { errorMessage } from '@/lib/api'
import { cn } from '@/lib/utils'

import { reportKeys, reportQuery, reportsApi, type ReportParams } from '../api'
import { ExportButtons } from '../components/ExportButtons'
import { ReportDocument } from '../components/ReportDocument'
import { ReportFilters } from '../components/ReportFilters'
import { paramsError, paramsFor, paramsFromSearch, reportDef, REPORTS } from '../defs'

/** Danh sách báo cáo + bộ lọc + xem trước. Bộ lọc nằm trên URL (quay lại từ trang in vẫn giữ). */
export default function ReportsPage() {
  const can = useCan()
  const navigate = useNavigate()
  const [sp, setSp] = useSearchParams()
  const today = todayISO()
  const def = reportDef(sp.get('r')) ?? REPORTS[0]
  const all = paramsFromSearch(sp, today)
  const params = paramsFor(def, all)
  const invalid = paramsError(def, params)
  const q = reportQuery(params)

  const doc = useQuery({
    queryKey: reportKeys.doc(def.key, q),
    queryFn: () => reportsApi.doc(def.key, params),
    enabled: !invalid,
  })

  const update = (patch: Partial<ReportParams> & { r?: string }) => {
    const next = new URLSearchParams(sp)
    for (const [k, v] of Object.entries(patch)) {
      if (v === undefined || v === null || v === '' || v === false) next.delete(k)
      else next.set(k, v === true ? '1' : String(v))
    }
    setSp(next, { replace: true })
  }
  const viewPath = `/reports/view/${def.key}${q}`

  return (
    <>
      <PageHeader
        title="Báo cáo & bảng kê"
        description="Chọn mẫu, đặt bộ lọc rồi xem trước, in, xuất PDF hoặc Excel. Số liệu chỉ tính phiếu đã lập (không tính phiếu đã huỷ)."
        actions={
          <Button asChild variant="outline">
            <Link to="/reports/config">
              <Settings2 /> Cấu hình in (người ký)
            </Link>
          </Button>
        }
      />
      <div className="grid gap-6 xl:grid-cols-[320px_minmax(0,1fr)]">
        <div className="grid content-start gap-2" role="radiogroup" aria-label="Mẫu báo cáo">
          {REPORTS.map((r) => (
            <button
              key={r.key}
              type="button"
              role="radio"
              aria-checked={r.key === def.key}
              onClick={() => update({ r: r.key })}
              className={cn(
                'rounded-lg border bg-card p-3 text-left transition-colors hover:bg-accent/60',
                r.key === def.key && 'border-primary bg-primary/5 ring-1 ring-primary',
              )}
            >
              <div className="flex items-start justify-between gap-2">
                <span className="font-medium">{r.title}</span>
                <Badge variant="secondary" className="shrink-0">
                  {r.sample}
                </Badge>
              </div>
              <p className="mt-1 text-xs text-muted-foreground">{r.description}</p>
            </button>
          ))}
        </div>

        <div className="grid min-w-0 content-start gap-4">
          <Card>
            <CardHeader>
              <CardTitle>{def.title}</CardTitle>
              <CardDescription>{def.description}</CardDescription>
            </CardHeader>
            <CardContent className="grid gap-4">
              <ReportFilters def={def} value={all} onChange={update} today={today} />
              {invalid && (
                <Alert>
                  <AlertDescription>{invalid}</AlertDescription>
                </Alert>
              )}
              <div className="flex flex-wrap items-center justify-between gap-2 border-t pt-4">
                <Button variant="ghost" size="sm" disabled={!!invalid} onClick={() => navigate(viewPath)}>
                  <Maximize2 /> Xem toàn trang
                </Button>
                <ExportButtons
                  path={`/reports/${def.key}${q}`}
                  name={doc.data?.title ?? def.title}
                  canExport={can(PERM.reportExport)}
                  disabled={!!invalid}
                  onPrint={() => navigate(`${viewPath}${q ? '&' : '?'}auto=1`)}
                />
              </div>
            </CardContent>
          </Card>

          <div className="min-h-64 overflow-auto rounded-lg border bg-muted/50 p-4">
            {invalid ? (
              <EmptyPreview text="Chọn đủ bộ lọc để xem trước" />
            ) : doc.isPending ? (
              <div className="flex h-64 items-center justify-center text-muted-foreground">
                <Loader2 className="mr-2 size-4 animate-spin" /> Đang lập báo cáo…
              </div>
            ) : doc.error ? (
              <Alert variant="destructive">
                <AlertDescription>{errorMessage(doc.error)}</AlertDescription>
              </Alert>
            ) : (
              <div className={cn('origin-top transition-opacity', doc.isFetching && 'opacity-60')}>
                <ReportDocument doc={doc.data} />
              </div>
            )}
          </div>
        </div>
      </div>
    </>
  )
}

function EmptyPreview({ text }: { text: string }) {
  return (
    <div className="flex h-64 flex-col items-center justify-center gap-2 text-sm text-muted-foreground">
      <FileBarChart2 className="size-8" />
      {text}
    </div>
  )
}

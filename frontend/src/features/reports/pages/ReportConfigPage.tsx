import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Loader2, Save } from 'lucide-react'
import { toast } from 'sonner'

import { BackLink } from '@/components/common/BackLink'
import { PageHeader } from '@/components/common/PageHeader'
import { PageLoader } from '@/components/common/PageLoader'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { PERM, useCan } from '@/features/auth/permissions'
import { ApiError, errorMessage } from '@/lib/api'

import { reportKeys, reportsApi, type ReportConfig, type Signer } from '../api'

/** Tên mẫu có chỗ ký (khớp mã trong backend internal/report/config.go). */
const SIGN_TEMPLATES: { key: string; title: string }[] = [
  { key: 'revenue', title: 'Báo cáo doanh thu theo kỳ' },
  { key: 'price_list', title: 'Bảng niêm yết giá (mẫu 3)' },
  { key: 'purchase_proposal', title: 'Báo cáo đề xuất mua hàng hộ (mẫu 4)' },
  { key: 'cooked_stats', title: 'Thống kê thực phẩm nấu chín (mẫu 11)' },
  { key: 'delivery_center', title: 'Bảng kê giao hàng phiếu - Trung tâm (mẫu 6, 9)' },
  { key: 'delivery_branch', title: 'Bảng kê giao hàng phiếu - Chi nhánh (mẫu 7, 10)' },
  { key: 'ticket_general', title: 'Phiếu bán hàng tổng hợp (mẫu 5)' },
  { key: 'ticket_cooked', title: 'Phiếu gửi quà thực phẩm chín TG9 (mẫu 8)' },
]

export default function ReportConfigPage() {
  const cfg = useQuery({ queryKey: reportKeys.config, queryFn: reportsApi.config })
  if (cfg.isPending) return <PageLoader />
  if (cfg.error) return <p className="text-sm text-destructive">{errorMessage(cfg.error)}</p>
  return <ConfigForm initial={cfg.data} />
}

function ConfigForm({ initial }: { initial: ReportConfig }) {
  const canEdit = useCan()(PERM.reportExport)
  const qc = useQueryClient()
  const [c, setC] = useState<ReportConfig>(initial)
  const [zones, setZones] = useState(initial.zones.join(', '))
  const [errors, setErrors] = useState<Record<string, string>>({})
  const save = useMutation({
    mutationFn: () =>
      reportsApi.saveConfig({
        ...c,
        zones: zones
          .split(/[,\n]/)
          .map((z) => z.trim())
          .filter(Boolean),
      }),
    onSuccess: (saved) => {
      setC(saved)
      setZones(saved.zones.join(', '))
      setErrors({})
      qc.setQueryData(reportKeys.config, saved)
      void qc.invalidateQueries({ queryKey: reportKeys.all })
      toast.success('Đã lưu cấu hình in. Các báo cáo, phiếu in sau sẽ dùng thông tin mới.')
    },
    onError: (e) => {
      setErrors(e instanceof ApiError ? e.fields : {})
      toast.error(errorMessage(e))
    },
  })
  const text = (k: 'agency' | 'unit' | 'team' | 'place') => ({
    value: c[k],
    disabled: !canEdit,
    onChange: (e: React.ChangeEvent<HTMLInputElement>) => setC({ ...c, [k]: e.target.value }),
  })
  const setSigner = (tpl: string, i: number, patch: Partial<Signer>) =>
    setC({ ...c, signers: { ...c.signers, [tpl]: c.signers[tpl].map((s, k) => (k === i ? { ...s, ...patch } : s)) } })

  return (
    <>
      <BackLink to="/reports">Báo cáo & bảng kê</BackLink>
      <PageHeader
        title="Cấu hình in báo cáo"
        description="Tên cơ quan, địa danh và người ký trên từng mẫu. Ô nào để trống thì bản in để trống (ký, ghi tay)."
        actions={
          canEdit && (
            <Button onClick={() => save.mutate()} disabled={save.isPending}>
              {save.isPending ? <Loader2 className="animate-spin" /> : <Save />} Lưu cấu hình
            </Button>
          )
        }
      />
      {!canEdit && (
        <Alert className="mb-4">
          <AlertDescription>Bạn chỉ được xem. Cần quyền "Xuất báo cáo" để sửa.</AlertDescription>
        </Alert>
      )}
      <div className="grid gap-6">
        <Card>
          <CardHeader>
            <CardTitle>Đầu văn bản</CardTitle>
            <CardDescription>In ở góc trái các văn bản hành chính và bảng kê.</CardDescription>
          </CardHeader>
          <CardContent className="grid gap-4 sm:grid-cols-2">
            <Fld id="agency" label="Cơ quan cấp trên" error={errors.agency}>
              <Input id="agency" {...text('agency')} />
            </Fld>
            <Fld id="unit" label="Đơn vị" error={errors.unit}>
              <Input id="unit" {...text('unit')} />
            </Fld>
            <Fld id="team" label="Đội (bảng kê giao hàng phiếu)" error={errors.team}>
              <Input id="team" {...text('team')} />
            </Fld>
            <Fld id="place" label='Địa danh ("Đồng Tháp, ngày ...")' error={errors.place}>
              <Input id="place" {...text('place')} />
            </Fld>
            <Fld id="form_code" label="Ký hiệu mẫu TG9 (góc phải, mỗi dòng 1 hàng)" error={errors.form_code}>
              <Textarea
                id="form_code"
                rows={3}
                value={c.form_code}
                disabled={!canEdit}
                onChange={(e) => setC({ ...c, form_code: e.target.value })}
              />
            </Fld>
            <Fld id="zones" label="Danh sách khu (bảng đếm phiếu ở Trung tâm, cách nhau dấu phẩy)" error={errors.zones}>
              <Textarea id="zones" rows={3} value={zones} disabled={!canEdit} onChange={(e) => setZones(e.target.value)} />
            </Fld>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Người ký trên từng mẫu</CardTitle>
            <CardDescription>
              Chức danh nhiều dòng thì xuống dòng (ví dụ "KT. GIÁM THỊ" ↵ "PHÓ GIÁM THỊ"). Họ tên ghi kèm cấp bậc (ví dụ "Thiếu tá
              Nguyễn Văn A"). Ô "Tự điền" = để trống họ tên thì in tên người lập báo cáo / người lập phiếu.
            </CardDescription>
          </CardHeader>
          <CardContent className="grid gap-6">
            {SIGN_TEMPLATES.filter((t) => c.signers[t.key]).map((t) => (
              <section key={t.key} className="grid gap-2">
                <h3 className="text-sm font-semibold">{t.title}</h3>
                {errors[t.key] && <p className="text-sm text-destructive">{errors[t.key]}</p>}
                <div className="grid gap-2">
                  {c.signers[t.key].map((s, i) => (
                    <div key={i} className="grid gap-2 rounded-md border p-2 md:grid-cols-[1fr_1fr_1.2fr_auto] md:items-start">
                      <Textarea
                        aria-label="Chức danh"
                        placeholder="Chức danh"
                        rows={s.title.includes('\n') ? 2 : 1}
                        className="min-h-9 font-semibold"
                        value={s.title}
                        disabled={!canEdit}
                        onChange={(e) => setSigner(t.key, i, { title: e.target.value })}
                      />
                      <Input
                        aria-label="Ghi chú dưới chức danh"
                        placeholder="Ghi chú, ví dụ (Ký, ghi rõ họ tên)"
                        className="italic"
                        value={s.note}
                        disabled={!canEdit}
                        onChange={(e) => setSigner(t.key, i, { note: e.target.value })}
                      />
                      <Input
                        aria-label="Họ tên người ký"
                        placeholder={s.auto ? 'Trống = tên người lập' : 'Họ tên (để trống = ký tay)'}
                        value={s.name}
                        disabled={!canEdit}
                        onChange={(e) => setSigner(t.key, i, { name: e.target.value })}
                      />
                      <label className="flex h-9 items-center gap-2 text-sm whitespace-nowrap text-muted-foreground">
                        <input
                          type="checkbox"
                          className="size-4 accent-primary"
                          checked={s.auto}
                          disabled={!canEdit}
                          onChange={(e) => setSigner(t.key, i, { auto: e.target.checked })}
                        />
                        Tự điền
                      </label>
                    </div>
                  ))}
                </div>
              </section>
            ))}
          </CardContent>
        </Card>
      </div>
    </>
  )
}

function Fld({ id, label, error, children }: { id: string; label: string; error?: string; children: React.ReactNode }) {
  return (
    <div className="grid content-start gap-1.5">
      <Label htmlFor={id}>{label}</Label>
      {children}
      {error && <p className="text-sm text-destructive">{error}</p>}
    </div>
  )
}

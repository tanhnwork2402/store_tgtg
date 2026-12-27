import { useQuery } from '@tanstack/react-query'
import { useParams, useSearchParams } from 'react-router'

import { PageLoader } from '@/components/common/PageLoader'
import { PERM, useCan } from '@/features/auth/permissions'
import { todayISO } from '@/features/orders/helpers'
import { errorMessage } from '@/lib/api'

import { reportKeys, reportQuery, reportsApi } from '../api'
import { DocViewer } from '../components/DocViewer'
import { paramsFor, paramsFromSearch, reportDef } from '../defs'

/** Xem / in 1 báo cáo đúng khổ giấy. ?auto=1 => tự mở hộp thoại in. */
export default function ReportViewPage() {
  const can = useCan()
  const [sp] = useSearchParams()
  const def = reportDef(useParams().key)
  const params = def ? paramsFor(def, paramsFromSearch(sp, todayISO())) : {}
  const q = reportQuery(params)
  const doc = useQuery({
    queryKey: reportKeys.doc(def?.key ?? '', q),
    queryFn: () => reportsApi.doc(def!.key, params),
    enabled: !!def,
  })
  if (!def) return <p className="p-6 text-sm text-destructive">Không có báo cáo này.</p>
  if (doc.isPending) return <PageLoader />
  if (doc.error) return <p className="p-6 text-sm text-destructive">{errorMessage(doc.error)}</p>

  return (
    <DocViewer
      doc={doc.data}
      back={{ to: `/reports${q ? q + '&' : '?'}r=${def.key}`, label: 'Quay lại báo cáo' }}
      exportPath={`/reports/${def.key}${q}`}
      canExport={can(PERM.reportExport)}
      autoPrint={sp.get('auto') === '1'}
    />
  )
}

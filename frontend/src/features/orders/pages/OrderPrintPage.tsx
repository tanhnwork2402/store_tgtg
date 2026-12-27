import { useEffect } from 'react'
import { useQuery } from '@tanstack/react-query'
import { FilePlus2 } from 'lucide-react'
import { Link, useParams, useSearchParams } from 'react-router'

import { PageLoader } from '@/components/common/PageLoader'
import { Button } from '@/components/ui/button'
import { PERM, useCan } from '@/features/auth/permissions'
import { reportKeys, reportsApi } from '@/features/reports/api'
import { DocViewer } from '@/features/reports/components/DocViewer'
import { errorMessage } from '@/lib/api'

import { NEW_PATH, orderKeys, ordersApi } from '../api'

/**
 * Trang in phiếu (không có menu). Mẫu in do backend dựng (cùng nội dung với PDF / Excel):
 * phiếu hàng tổng hợp = mẫu "PHIẾU BÁN HÀNG" A5, 2 liên trên 1 tờ A4 ngang; thực phẩm chín = mẫu TG9 A4 dọc.
 * ?auto=1 => tự mở hộp thoại in khi tải xong (sau khi "Lưu và in").
 */
export default function OrderPrintPage() {
  const id = Number(useParams().id)
  const [params] = useSearchParams()
  const can = useCan()
  const order = useQuery({ queryKey: orderKeys.detail(id), queryFn: () => ordersApi.get(id) })
  const doc = useQuery({ queryKey: reportKeys.order(id), queryFn: () => reportsApi.order(id) })
  const loaded = !!order.data && !!doc.data

  // Mỗi lần mở hộp thoại in (nút In, Ctrl+P) => ghi nhận số lần in + nhật ký.
  useEffect(() => {
    if (!loaded) return
    const onPrint = () => void ordersApi.printed(id).catch(() => undefined)
    window.addEventListener('beforeprint', onPrint)
    return () => window.removeEventListener('beforeprint', onPrint)
  }, [id, loaded])

  if (order.isPending || doc.isPending) return <PageLoader />
  const err = order.error ?? doc.error
  if (err) return <p className="p-6 text-sm text-destructive">{errorMessage(err)}</p>
  const o = order.data!

  return (
    <DocViewer
      doc={doc.data!}
      back={{ to: `/orders/${o.id}`, label: 'Quay lại phiếu' }}
      info={`${o.order_no} · đã in ${o.printed_count} lần`}
      exportPath={`/reports/orders/${o.id}`}
      canExport
      autoPrint={loaded && params.get('auto') === '1'}
      extra={
        can(PERM.orderCreate) && (
          <Button asChild variant="outline" size="sm">
            <Link to={NEW_PATH[o.order_type]}>
              <FilePlus2 /> Lập phiếu mới
            </Link>
          </Button>
        )
      }
    />
  )
}

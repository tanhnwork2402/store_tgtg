import { useState } from 'react'
import { FileSpreadsheet, FileText, Loader2, Printer } from 'lucide-react'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import { errorMessage } from '@/lib/api'

import { downloadFile } from '../api'

type Props = {
  /** Đường dẫn API (không có /api), chưa có ?format= / &format=. */
  path: string
  name: string
  onPrint?: () => void
  canExport?: boolean
  disabled?: boolean
  size?: 'sm' | 'default'
}

/** 3 nút In / Xuất PDF / Xuất Excel dùng chung cho báo cáo và phiếu. */
export function ExportButtons({ path, name, onPrint, canExport = true, disabled, size = 'sm' }: Props) {
  const [busy, setBusy] = useState<'pdf' | 'xlsx' | null>(null)
  const run = async (format: 'pdf' | 'xlsx') => {
    setBusy(format)
    try {
      const sep = path.includes('?') ? '&' : '?'
      const file = await downloadFile(`${path}${sep}format=${format}`, `${name}.${format}`)
      toast.success('Đã tải về: ' + file)
    } catch (e) {
      toast.error(errorMessage(e))
    } finally {
      setBusy(null)
    }
  }
  return (
    <div className="flex flex-wrap gap-2">
      {canExport && (
        <>
          <Button variant="outline" size={size} disabled={disabled || busy !== null} onClick={() => void run('xlsx')}>
            {busy === 'xlsx' ? <Loader2 className="animate-spin" /> : <FileSpreadsheet />} Xuất Excel
          </Button>
          <Button variant="outline" size={size} disabled={disabled || busy !== null} onClick={() => void run('pdf')}>
            {busy === 'pdf' ? <Loader2 className="animate-spin" /> : <FileText />} Xuất PDF
          </Button>
        </>
      )}
      {onPrint && (
        <Button size={size} disabled={disabled} onClick={onPrint}>
          <Printer /> In
        </Button>
      )}
    </div>
  )
}

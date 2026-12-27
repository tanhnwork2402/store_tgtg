import { useEffect, type ReactNode } from 'react'
import { ArrowLeft } from 'lucide-react'
import { Link } from 'react-router'

import { Button } from '@/components/ui/button'

import type { ReportDoc } from '../api'
import { ExportButtons } from './ExportButtons'
import { printCss } from '../print'
import { ReportDocument } from './ReportDocument'

const SCREEN_CSS = `
@media print {
  html, body { background: #fff !important; }
  .no-print { display: none !important; }
  .report-page { margin: 0 !important; box-shadow: none !important; padding: 0 !important; width: auto !important; min-height: 0 !important; }
  .report-page.grid { width: 297mm !important; }
  .report-page.grid > div { padding: 13mm 8mm 8mm !important; }
}
`

type Props = {
  doc: ReportDoc
  back: { to: string; label: string }
  info?: ReactNode
  extra?: ReactNode
  /** Đường dẫn API để xuất PDF/Excel (chưa có format). */
  exportPath: string
  canExport: boolean
  /** true => tự mở hộp thoại in khi tải xong (?auto=1). */
  autoPrint?: boolean
}

/** Trang xem toàn khổ giấy + thanh công cụ (không có menu) để in đúng khổ. */
export function DocViewer({ doc, back, info, extra, exportPath, canExport, autoPrint }: Props) {
  useEffect(() => {
    if (!autoPrint) return
    const t = setTimeout(() => window.print(), 400)
    return () => clearTimeout(t)
  }, [autoPrint])

  const paper = doc.page.two_up ? 'A4 ngang, 2 liên A5' : `${doc.page.size} ${doc.page.landscape ? 'ngang' : 'dọc'}`
  return (
    <div className="min-h-svh bg-muted/60 pb-8">
      <style>{printCss(doc) + SCREEN_CSS}</style>
      <div className="no-print sticky top-0 z-10 flex flex-wrap items-center justify-between gap-2 border-b bg-background px-4 py-2">
        <div className="flex min-w-0 items-center gap-2">
          <Button asChild variant="ghost" size="sm">
            <Link to={back.to}>
              <ArrowLeft /> {back.label}
            </Link>
          </Button>
          <span className="truncate text-sm text-muted-foreground">
            {info ?? doc.title} · Khổ {paper}
          </span>
        </div>
        <div className="flex flex-wrap gap-2">
          {extra}
          <ExportButtons path={exportPath} name={doc.title} canExport={canExport} onPrint={() => window.print()} />
        </div>
      </div>
      <div className="overflow-x-auto px-4">
        <ReportDocument doc={doc} className="mt-6" />
      </div>
    </div>
  )
}

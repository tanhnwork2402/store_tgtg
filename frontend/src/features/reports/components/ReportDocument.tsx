import type { CSSProperties, ReactNode } from 'react'

import { cn } from '@/lib/utils'

import type { Block, Cell, Field, Header, Line, ReportDoc, SignCol, Table } from '../api'
import { FONT, MARGIN } from '../print'

/**
 * Vẽ văn bản in (Doc từ backend) thành HTML: dùng để xem trước và in bằng trình duyệt.
 * Cùng 1 Doc với bản PDF / Excel nên nội dung luôn khớp. Kích thước theo mm / pt như giấy thật.
 * Font Times New Roman (có sẵn trên Windows; Linux dùng Liberation Serif cùng kích thước) => không cần tải font.
 */

export function ReportDocument({ doc, className }: { doc: ReportDoc; className?: string }) {
  if (doc.page.two_up) {
    const labels = doc.page.copy_labels ?? []
    return (
      <div
        className={cn('report-page mx-auto grid min-h-[210mm] w-[297mm] grid-cols-2 bg-white text-black shadow-lg', className)}
        style={{ fontFamily: FONT }}
      >
        {[0, 1].map((i) => (
          <div
            key={i}
            className={cn('relative px-[8mm] pt-[13mm] pb-[8mm]', i === 0 && 'border-r border-dashed border-gray-400')}
          >
            <div className="absolute top-[5mm] right-[8mm] text-[9pt] italic">{labels[i]}</div>
            <Blocks blocks={doc.blocks} base={10.5} />
          </div>
        ))}
      </div>
    )
  }
  const width = doc.page.size === 'A5' ? (doc.page.landscape ? 210 : 148) : doc.page.landscape ? 297 : 210
  return (
    <div
      className={cn('report-page mx-auto bg-white text-black shadow-lg', className)}
      style={{
        fontFamily: FONT,
        width: `${width}mm`,
        minHeight: `${doc.page.size === 'A5' ? 210 : 297}mm`,
        padding: `${MARGIN.top}mm ${MARGIN.right}mm ${MARGIN.bottom}mm ${MARGIN.left}mm`,
      }}
    >
      <Blocks blocks={doc.blocks} base={doc.page.size === 'A5' ? 10.5 : 12} />
    </div>
  )
}

function Blocks({ blocks, base }: { blocks: Block[]; base: number }) {
  return (
    <div style={{ fontSize: `${base}pt`, lineHeight: 1.32 }}>
      {blocks.map((b, i) => (
        <BlockView key={i} block={b} base={base} />
      ))}
    </div>
  )
}

function BlockView({ block: b, base }: { block: Block; base: number }) {
  switch (b.type) {
    case 'header':
      return b.header ? <HeaderView h={b.header} /> : null
    case 'text':
      return <Lines lines={b.lines ?? []} />
    case 'fields':
      return <FieldsView rows={b.fields ?? []} />
    case 'table':
      return b.table ? <TableView t={b.table} base={base} /> : null
    case 'signatures':
      return b.signatures ? <Signatures cols={b.signatures.cols} gap={b.signatures.gap} base={base} /> : null
    case 'split':
      return (
        <div className="flex items-start gap-[4mm]" style={{ breakInside: 'avoid' }}>
          {(b.split ?? []).map((p, i) => (
            <div key={i} style={{ width: `calc(${p.width * 100}% - 2mm)` }}>
              {p.blocks.map((x, k) => (
                <BlockView key={k} block={x} base={base} />
              ))}
            </div>
          ))}
        </div>
      )
    case 'spacer':
      return <div style={{ height: `${b.space ?? 0}mm` }} />
  }
  return null
}

function lineStyle(l: Line): CSSProperties {
  return {
    fontWeight: l.bold ? 700 : undefined,
    fontStyle: l.italic ? 'italic' : undefined,
    textDecoration: l.underline ? 'underline' : undefined,
    textAlign: l.align ?? 'left',
    fontSize: l.size ? `${l.size}pt` : undefined,
    whiteSpace: 'pre-wrap',
  }
}

function Lines({ lines }: { lines: Line[] }) {
  return (
    <>
      {lines.map((l, i) => (
        <p key={i} style={lineStyle(l)}>
          {l.text || ' '}
        </p>
      ))}
    </>
  )
}

function HeaderView({ h }: { h: Header }) {
  const parts: { lines: Line[]; width: string; rule?: boolean }[] = h.center?.length
    ? [
        { lines: h.left ?? [], width: '30%', rule: h.rule_left },
        { lines: h.center, width: '40%' },
        { lines: h.right ?? [], width: '30%', rule: h.rule_right },
      ]
    : [
        { lines: h.left ?? [], width: '42%', rule: h.rule_left },
        { lines: h.right ?? [], width: '58%', rule: h.rule_right },
      ]
  return (
    <div className="mb-[1mm] flex items-start" style={{ breakInside: 'avoid' }}>
      {parts.map((p, i) => (
        <div key={i} style={{ width: p.width }}>
          <Lines lines={p.lines} />
          {p.rule && p.lines.length > 0 && (
            <div className="mx-auto mt-[0.8mm] mb-[1.2mm] w-[40%] max-w-[40mm] border-t border-black" />
          )}
        </div>
      ))}
    </div>
  )
}

function FieldsView({ rows }: { rows: Field[][] }) {
  return (
    <div>
      {rows.map((row, i) => (
        <div key={i} className="flex py-[0.4mm]" style={{ breakInside: 'avoid' }}>
          {row.map((f, k) => (
            <div key={k} className="flex min-w-0 items-baseline pr-[1.5mm]" style={{ width: `${f.width * 100}%` }}>
              <span className="shrink-0 whitespace-pre">{f.label}: </span>
              {f.value.trim() ? (
                <b className="min-w-0 break-words">{f.value}</b>
              ) : (
                <span className="mb-[1mm] min-w-[5mm] flex-1 border-b border-dotted border-black" />
              )}
            </div>
          ))}
        </div>
      ))}
    </div>
  )
}

function cellStyle(c: Cell, align: string | undefined, italic?: boolean): CSSProperties {
  return {
    textAlign: (c.align ?? align ?? 'left') as CSSProperties['textAlign'],
    fontWeight: c.bold ? 700 : undefined,
    fontStyle: c.italic || italic ? 'italic' : undefined,
  }
}

function TableView({ t, base }: { t: Table; base: number }) {
  const total = t.cols.reduce((s, c) => s + c.width, 0)
  // căn lề cột cho ô gộp 1 cột: theo cột của ô
  const renderCells = (cells: Cell[], head: boolean): ReactNode[] => {
    let col = 0
    const out: ReactNode[] = []
    cells.forEach((c, i) => {
      if (col >= t.cols.length) return
      const span = Math.min(Math.max(c.span ?? 1, 1), t.cols.length - col)
      const align = span === 1 ? t.cols[col].align : undefined
      const Tag = head ? 'th' : 'td'
      out.push(
        <Tag
          key={i}
          colSpan={span > 1 ? span : undefined}
          className="border border-black px-[1mm] py-[1mm] align-middle whitespace-pre-wrap"
          style={cellStyle(c, head ? 'center' : align, head && t.head_italic)}
        >
          {c.text}
        </Tag>,
      )
      col += span
    })
    for (; col < t.cols.length; col++) {
      out.push(<td key={`e${col}`} className="border border-black px-[1mm] py-[1mm]" />)
    }
    return out
  }
  return (
    <table
      className="my-[0.5mm] mb-[1.5mm] w-full border-collapse"
      style={{ fontSize: `${t.font_size || base - 1}pt`, tableLayout: 'fixed' }}
    >
      <colgroup>
        {t.cols.map((c, i) => (
          <col key={i} style={{ width: `${(c.width / total) * 100}%` }} />
        ))}
      </colgroup>
      {/* thead: trình duyệt tự lặp lại tiêu đề cột ở mỗi trang in */}
      <thead style={{ display: 'table-header-group' }}>
        {t.head.map((r, i) => (
          <tr key={i}>{renderCells(r, true)}</tr>
        ))}
      </thead>
      <tbody>
        {(t.rows ?? []).map((r, i) => (
          <tr key={i} style={{ breakInside: 'avoid' }}>
            {renderCells(
              r.cells.map((c) => (c.text === '' && !r.kind ? { ...c, text: ' ' } : c)),
              false,
            )}
          </tr>
        ))}
      </tbody>
    </table>
  )
}

function Signatures({ cols, gap, base }: { cols: SignCol[]; gap: number; base: number }) {
  // 3 hàng lưới: chức danh / chỗ ký / họ tên => họ tên các cột thẳng hàng
  return (
    <div
      className="grid text-center"
      style={{ gridTemplateColumns: `repeat(${cols.length}, minmax(0, 1fr))`, breakInside: 'avoid', marginBottom: '1mm' }}
    >
      {cols.map((c, i) => (
        <div key={`t${i}`}>
          {(c.title ?? []).map((t, k) => (
            <p key={k} className="font-bold">
              {t}
            </p>
          ))}
          {c.note && (
            <p className="italic" style={{ fontSize: `${base - 1.5}pt` }}>
              {c.note}
            </p>
          )}
        </div>
      ))}
      {cols.map((_, i) => (
        <div key={`g${i}`} style={{ height: `${gap}mm` }} />
      ))}
      {cols.map((c, i) => (
        <p key={`n${i}`} className="font-bold">
          {c.name}
        </p>
      ))}
    </div>
  )
}

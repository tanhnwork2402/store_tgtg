import type { ReportDoc } from './api'

export const FONT = "'Times New Roman', 'Liberation Serif', 'Tinos', serif"

/** Lề trang (mm), giống bản PDF. */
export const MARGIN = { top: 12, right: 12, bottom: 14, left: 20 }

/** CSS khổ giấy cho trang in (đặt trong <style>). */
export function printCss(doc: ReportDoc): string {
  if (doc.page.two_up) {
    return `@page { size: A4 landscape; margin: 0; }`
  }
  const size = `${doc.page.size} ${doc.page.landscape ? 'landscape' : 'portrait'}`
  const numbers = doc.page_numbers
    ? `@bottom-left { content: "Trang " counter(page) "/" counter(pages); font: italic 9pt ${FONT}; }`
    : ''
  return `@page { size: ${size}; margin: ${MARGIN.top}mm ${MARGIN.right}mm ${MARGIN.bottom}mm ${MARGIN.left}mm; ${numbers} }`
}

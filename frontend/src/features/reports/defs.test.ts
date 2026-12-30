import { describe, expect, it } from 'vitest'

import { fileNameFrom, reportQuery } from './api'
import { monthRange, paramsError, paramsFor, paramsFromSearch, reportDef } from './defs'

describe('báo cáo: tham số', () => {
  it('đọc tham số từ URL, mặc định hôm nay', () => {
    const p = paramsFromSearch(new URLSearchParams('from=2026-12-01&location_id=3&hide_zero=1'), '2026-12-27')
    expect(p).toMatchObject({ from: '2026-12-01', to: '2026-12-27', location_id: 3, date: '2026-12-27', hide_zero: true })
    expect(paramsFromSearch(new URLSearchParams('location_id=abc'), '2026-12-27').location_id).toBeNull()
  })

  it('chỉ giữ tham số báo cáo dùng tới', () => {
    const all = { from: '2026-12-01', to: '2026-12-08', location_id: 2, type: '', date: '2026-12-27', hide_zero: true }
    expect(paramsFor(reportDef('price-list')!, all)).toEqual({ date: '2026-12-27', type: 'TH' })
    expect(reportQuery(paramsFor(reportDef('purchase-proposal')!, all), 'pdf')).toBe(
      '?from=2026-12-01&to=2026-12-08&location_id=2&format=pdf',
    )
    // bảng kê hàng hoá căn tin có tuỳ chọn ẩn hàng không bán
    expect(reportQuery(paramsFor(reportDef('goods-summary')!, all), 'pdf')).toBe(
      '?from=2026-12-01&to=2026-12-08&location_id=2&hide_zero=1&format=pdf',
    )
  })

  it('kiểm tra bộ lọc', () => {
    const d = reportDef('delivery-list')!
    expect(paramsError(d, { from: '2026-12-01', to: '2026-12-01' })).toBe('Chọn chi nhánh / trung tâm')
    expect(paramsError(d, { from: '2026-12-02', to: '2026-12-01', location_id: 1 })).toMatch(/Đến ngày/)
    expect(paramsError(d, { from: '2026-12-01', to: '2026-12-01', location_id: 1 })).toBeNull()
  })

  it('khoảng tháng nhanh', () => {
    expect(monthRange('2026-12-27')).toEqual(['2026-12-01', '2026-12-27'])
    expect(monthRange('2026-12-27', -1)).toEqual(['2026-11-01', '2026-11-30'])
    expect(monthRange('2027-01-05', -1)).toEqual(['2026-12-01', '2026-12-31'])
    expect(monthRange('2028-03-10', -1)).toEqual(['2028-02-01', '2028-02-29'])
  })

  it('tên file tải về', () => {
    expect(fileNameFrom(`attachment; filename="Bang ke.pdf"; filename*=UTF-8''B%E1%BA%A3ng%20k%C3%AA.pdf`, 'x')).toBe(
      'Bảng kê.pdf',
    )
    expect(fileNameFrom('attachment; filename="Bang ke.pdf"', 'x')).toBe('Bang ke.pdf')
    expect(fileNameFrom(null, 'x.pdf')).toBe('x.pdf')
  })
})

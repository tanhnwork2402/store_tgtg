import { describe, expect, it } from 'vitest'

import { actionLabel, diffRows, entityLabel, formatValue } from './labels'

describe('nhãn nhật ký', () => {
  it('mã chưa có nhãn thì giữ nguyên', () => {
    expect(actionLabel('RESTORE')).toBe('Khôi phục')
    expect(actionLabel('LA_LAM')).toBe('LA_LAM')
    expect(entityLabel('products')).toBe('Hàng hoá')
    expect(entityLabel(null)).toBe('')
  })

  it('định dạng giá trị', () => {
    expect(formatValue(null)).toBe('—')
    expect(formatValue(true)).toBe('Có')
    expect(formatValue(0)).toBe('0')
    expect(formatValue({ a: 1 })).toBe('{"a":1}')
    expect(formatValue('2026-12-27T06:15:24.563697+00:00')).toMatch(/^\d{2}:\d{2}:24 \d{2}\/12\/2026$/)
    expect(formatValue('2026-12-27')).toBe('2026-12-27') // ngày thuần giữ nguyên
  })
})

describe('diffRows', () => {
  const upd = {
    old_data: { id: 1, name: 'Mì', unit_price: 5000, is_active: true },
    new_data: { id: 1, name: 'Mì gói', unit_price: 6000, is_active: true },
    changed_fields: ['name', 'unit_price', 'password_hash'],
  }

  it('UPDATE: chỉ hiện cột đã đổi; cột bị ẩn (mật khẩu) ghi "(đã ẩn)"', () => {
    const rows = diffRows(upd)
    expect(rows.map((r) => r.field)).toEqual(['name', 'unit_price', 'password_hash'])
    expect(rows[1]).toMatchObject({ old: '5000', new: '6000', changed: true })
    expect(rows[2].new).toBe('(đã ẩn)')
  })

  it('UPDATE + all: hiện mọi cột', () => {
    expect(diffRows(upd, true).map((r) => r.field)).toContain('is_active')
  })

  it('INSERT: không có dữ liệu cũ, hiện mọi cột', () => {
    const rows = diffRows({ old_data: null, new_data: { id: 2, name: 'Bánh' }, changed_fields: [] })
    expect(rows).toHaveLength(2)
    expect(rows[1]).toMatchObject({ old: '', new: 'Bánh' })
  })
})

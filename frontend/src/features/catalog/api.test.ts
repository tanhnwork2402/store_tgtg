import { describe, expect, it } from 'vitest'

import { flattenTree, formatMoney, formatQuantity } from './api'

describe('formatQuantity (quy đổi đơn vị)', () => {
  it('chia lấy phần nguyên và phần dư', () => {
    expect(formatQuantity(45, 'Gói', 'Thùng', 20)).toBe('2 thùng 5 gói')
    expect(formatQuantity(40, 'Gói', 'Thùng', 20)).toBe('2 thùng')
    expect(formatQuantity(7, 'Gói', 'Thùng', 20)).toBe('7 gói')
  })
  it('không có đơn vị lớn', () => {
    expect(formatQuantity(3, 'Suất', null, 1)).toBe('3 suất')
  })
})

describe('formatMoney', () => {
  it('định dạng tiền Việt', () => {
    expect(formatMoney(35000)).toMatch(/^35\.000 ₫$/)
    expect(formatMoney(null)).toBe('—')
  })
})

describe('flattenTree', () => {
  it('cha trước con, có độ sâu', () => {
    const r = flattenTree([
      { id: 3, parent_id: 1 },
      { id: 1, parent_id: null },
      { id: 2, parent_id: null },
      { id: 4, parent_id: 3 },
    ])
    expect(r.map((x) => [x.id, x.depth])).toEqual([
      [1, 0],
      [3, 1],
      [4, 2],
      [2, 0],
    ])
  })
})

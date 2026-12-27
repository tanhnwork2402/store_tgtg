import { describe, expect, it } from 'vitest'

import { emptyValues, orderSchema, valuesToInput, type OrderValues } from './schema'

const filled = (): OrderValues => {
  const v = emptyValues(1)
  v.order_date = '2026-01-05'
  v.sender = { ...v.sender, full_name: 'Nguyễn Thị Hoa', permanent_address: 'Cao Lãnh', relationship_type_id: 2, birth: '' }
  v.detainee = { ...v.detainee, full_name: 'Trần Văn Bình', birth: '1995' }
  v.items = [
    {
      product_id: 7,
      product_name: 'Mì',
      small_unit: 'Gói',
      large_unit: 'Thùng',
      conversion_rate: 30,
      unit_price: 4500,
      quantity: 65,
      supplier_id: null,
    },
  ]
  return v
}

describe('form phiếu', () => {
  it('dữ liệu gửi API: tách ngày sinh, không có trường thừa', () => {
    const input = valuesToInput(filled(), 'GENERAL')
    expect(input.detainee).toMatchObject({ birth_date: '', birth_year: 1995 })
    expect('birth' in input.sender).toBe(false)
    expect('birth' in input.detainee).toBe(false)
    expect(input.items).toEqual([{ id: undefined, product_id: 7, quantity: 65, supplier_id: null }])
  })

  it('phiếu tổng hợp hợp lệ', () => {
    expect(orderSchema('GENERAL').safeParse(filled()).success).toBe(true)
  })

  it('phiếu TP chín bắt buộc giấy tờ, nơi mua; số giam tuỳ chọn', () => {
    const r = orderSchema('COOKED_FOOD').safeParse(filled())
    expect(r.success).toBe(false)
    const paths = r.error!.issues.map((i) => i.path.join('.'))
    expect(paths).toEqual(expect.arrayContaining(['sender.birth', 'sender.gender', 'sender.id_number', 'items.0.supplier_id']))
    expect(paths).not.toContain('detainee.detention_no')
  })

  it('phiếu không có hàng', () => {
    const v = filled()
    v.items = []
    const r = orderSchema('GENERAL').safeParse(v)
    expect(r.error?.issues.map((i) => i.path.join('.'))).toContain('items')
  })
})

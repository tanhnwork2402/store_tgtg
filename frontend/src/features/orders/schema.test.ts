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
    expect('id_issue' in input.sender).toBe(false)
    expect(input.items).toEqual([{ id: undefined, product_id: 7, quantity: 65, supplier_id: null }])
  })

  it('phiếu tổng hợp hợp lệ', () => {
    expect(orderSchema('GENERAL').safeParse(filled()).success).toBe(true)
  })

  it('phiếu TP chín bắt buộc giấy tờ, nơi mua; số giam tuỳ chọn', () => {
    const r = orderSchema('COOKED_FOOD').safeParse(filled())
    expect(r.success).toBe(false)
    const paths = r.error!.issues.map((i) => i.path.join('.'))
    expect(paths).toEqual(
      expect.arrayContaining(['sender.birth', 'sender.gender', 'sender.id_number', 'sender.id_issue', 'items.0.supplier_id']),
    )
    expect(paths).not.toContain('detainee.detention_no')
  })

  it('phiếu không có hàng', () => {
    const v = filled()
    v.items = []
    const r = orderSchema('GENERAL').safeParse(v)
    expect(r.error?.issues.map((i) => i.path.join('.'))).toContain('items')
  })

  const cookedFilled = (): OrderValues => {
    const v = filled()
    v.sender = { ...v.sender, gender: 'FEMALE', id_number: '087175000111', id_issue_place: 'Cục CS QLHC về TTXH' }
    v.detainee = { ...v.detainee, gender: 'MALE', permanent_address: 'Sa Đéc' }
    v.items[0].supplier_id = 3
    return v
  }

  it('phiếu TP chín: ngày sinh, ngày cấp nhập ngày đầy đủ hoặc chỉ năm', () => {
    const v = cookedFilled()
    v.sender.birth = '1975'
    v.sender.id_issue = '2021'
    v.detainee.birth = '2/1/1995'
    expect(orderSchema('COOKED_FOOD').safeParse(v).success).toBe(true)
    let input = valuesToInput(v, 'COOKED_FOOD')
    expect(input.sender).toMatchObject({ birth_date: '', birth_year: 1975, id_issue_date: '', id_issue_year: 2021 })
    expect(input.detainee).toMatchObject({ birth_date: '1995-01-02', birth_year: 1995 })

    v.sender.birth = '12/3/1975'
    v.sender.id_issue = '1/12/2021'
    expect(orderSchema('COOKED_FOOD').safeParse(v).success).toBe(true)
    input = valuesToInput(v, 'COOKED_FOOD')
    expect(input.sender).toMatchObject({ birth_date: '1975-03-12', id_issue_date: '2021-12-01', id_issue_year: 2021 })
  })

  it('phiếu TP chín: ngày cấp sai / ở tương lai bị báo lỗi', () => {
    const v = cookedFilled()
    v.sender.birth = '1975'
    for (const bad of ['31/2/2021', 'abc', '3000', '1/1/3000']) {
      v.sender.id_issue = bad
      const r = orderSchema('COOKED_FOOD').safeParse(v)
      expect(
        r.error?.issues.map((i) => i.path.join('.')),
        bad,
      ).toContain('sender.id_issue')
    }
  })
})

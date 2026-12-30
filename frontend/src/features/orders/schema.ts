import type { FieldValues, Path, UseFormSetError } from 'react-hook-form'
import { z } from 'zod'

import { ApiError, errorMessage } from '@/lib/api'

import type { Order, OrderInput, OrderType } from './api'
import { INVALID_DATE } from './components/DateInput'
import { formatBirth, parseBirth, todayISO } from './helpers'

/** Ngày/năm đã đọc được nhưng ở tương lai hoặc trước 1900 (ngày sinh, ngày cấp). */
function notValidPast(v: { birth_date: string; birth_year: number | null } | null, today: string): boolean {
  if (!v || v.birth_year === null) return false
  if (v.birth_date) return v.birth_date > today || v.birth_year < 1900
  return v.birth_year > Number(today.slice(0, 4)) || v.birth_year < 1900
}

const text = (max: number) => z.string().max(max, `Tối đa ${max} ký tự`)

const itemSchema = z.object({
  id: z.number().optional(),
  product_id: z.number(),
  product_name: z.string(),
  small_unit: z.string(),
  large_unit: z.string().nullable(),
  conversion_rate: z.number(),
  unit_price: z.number(),
  quantity: z.number(),
  supplier_id: z.number().nullable(),
})
export type ItemValues = z.infer<typeof itemSchema>

const baseSchema = z.object({
  location_id: z.number().nullable(),
  order_date: z.string(),
  note: text(1000),
  reason: text(255),
  sender: z.object({
    full_name: text(150),
    birth: z.string(),
    gender: z.string(),
    id_doc_type: z.string(),
    id_number: text(20),
    id_issue: z.string(),
    id_issue_place: text(150),
    permanent_address: text(255),
    relationship_type_id: z.number().nullable(),
  }),
  detainee: z.object({
    full_name: text(150),
    alias: text(150),
    birth: z.string(),
    gender: z.string(),
    permanent_address: text(255),
    offense: text(255),
    detention_no: text(30),
    cell_no: text(30),
    zone: text(50),
  }),
  items: z.array(itemSchema),
})
export type OrderValues = z.infer<typeof baseSchema>

/**
 * Kiểm tra form theo loại phiếu (khớp order.Validate ở backend). Mọi điều kiện "bắt buộc" đặt trong superRefine
 * để báo hết lỗi cùng lúc (zod bỏ qua superRefine nếu kiểu dữ liệu cơ bản đã sai).
 */
export function orderSchema(type: OrderType) {
  const tpc = type === 'COOKED_FOOD'
  return baseSchema.superRefine((v, ctx) => {
    const need = (cond: boolean, path: (string | number)[], message: string) => {
      if (cond) ctx.addIssue({ code: 'custom', path, message })
    }
    const blank = (s: string) => s.trim() === ''
    const today = todayISO()

    need(v.location_id === null, ['location_id'], 'Chọn đơn vị lập phiếu')
    need(blank(v.order_date), ['order_date'], 'Nhập ngày mua')
    need(v.order_date === INVALID_DATE, ['order_date'], 'Ngày không hợp lệ (dd/mm/yyyy)')
    need(v.order_date !== INVALID_DATE && v.order_date > today, ['order_date'], 'Ngày mua không được sau hôm nay')

    const s = v.sender
    need(blank(s.full_name), ['sender', 'full_name'], 'Nhập họ tên người gửi')
    need(s.relationship_type_id === null, ['sender', 'relationship_type_id'], 'Chọn quan hệ với người nhận')
    need(blank(s.permanent_address), ['sender', 'permanent_address'], tpc ? 'Nhập nơi thường trú' : 'Nhập địa chỉ người gửi')
    const sb = parseBirth(s.birth)
    need(sb === null, ['sender', 'birth'], 'Nhập ngày/tháng/năm hoặc năm sinh (VD 12/3/1975 hoặc 1975)')
    need(notValidPast(sb, today), ['sender', 'birth'], 'Ngày sinh không hợp lệ')

    const d = v.detainee
    need(blank(d.full_name), ['detainee', 'full_name'], 'Nhập họ tên người nhận')
    const db = parseBirth(d.birth)
    need(db === null, ['detainee', 'birth'], 'Nhập ngày/tháng/năm hoặc năm sinh')
    need(db !== null && db.birth_year === null, ['detainee', 'birth'], 'Nhập ngày sinh hoặc năm sinh')
    need(notValidPast(db, today), ['detainee', 'birth'], 'Ngày sinh không hợp lệ')

    if (tpc) {
      need(sb !== null && sb.birth_year === null, ['sender', 'birth'], 'Nhập ngày sinh hoặc năm sinh')
      need(blank(s.gender), ['sender', 'gender'], 'Chọn giới tính')
      need(blank(s.id_number), ['sender', 'id_number'], 'Nhập số giấy tờ')
      need(
        !blank(s.id_number) &&
          (s.id_doc_type === 'CCCD' || s.id_doc_type === 'CMND') &&
          !/^\d+$/.test(s.id_number.replace(/\s/g, '')),
        ['sender', 'id_number'],
        'Số CCCD/CMND chỉ gồm chữ số',
      )
      const issue = parseBirth(s.id_issue)
      need(issue === null, ['sender', 'id_issue'], 'Nhập ngày/tháng/năm hoặc năm cấp (VD 1/12/2021 hoặc 2021)')
      need(issue !== null && issue.birth_year === null, ['sender', 'id_issue'], 'Nhập ngày cấp hoặc năm cấp')
      need(notValidPast(issue, today), ['sender', 'id_issue'], 'Ngày cấp không được sau hôm nay')
      need(blank(s.id_issue_place), ['sender', 'id_issue_place'], 'Nhập nơi cấp')
      need(blank(d.gender), ['detainee', 'gender'], 'Chọn giới tính')
      need(blank(d.permanent_address), ['detainee', 'permanent_address'], 'Nhập nơi thường trú')
    }

    need(v.items.length === 0, ['items'], 'Thêm ít nhất 1 mặt hàng')
    v.items.forEach((it, i) => {
      need(it.quantity <= 0, ['items', i, 'quantity'], 'Nhập số lượng')
      need(tpc && it.supplier_id === null, ['items', i, 'supplier_id'], 'Chọn nơi mua')
    })
  })
}

export function emptyValues(locationId: number | null): OrderValues {
  return {
    location_id: locationId,
    order_date: todayISO(),
    note: '',
    reason: '',
    sender: {
      full_name: '',
      birth: '',
      gender: '',
      id_doc_type: 'CCCD',
      id_number: '',
      id_issue: '',
      id_issue_place: '',
      permanent_address: '',
      relationship_type_id: null,
    },
    detainee: {
      full_name: '',
      alias: '',
      birth: '',
      gender: '',
      permanent_address: '',
      offense: '',
      detention_no: '',
      cell_no: '',
      zone: '',
    },
    items: [],
  }
}

/** Phiếu đã lưu => giá trị form (khi sửa). Dòng hàng giữ id để backend giữ đơn giá đã chụp. */
export function orderToValues(o: Order): OrderValues {
  const s = o.sender
  const d = o.detainee
  return {
    location_id: o.location_id,
    order_date: o.order_date,
    note: o.note ?? '',
    reason: '',
    sender: {
      full_name: s.full_name,
      birth: formatBirth(s.birth_date, s.birth_year),
      gender: s.gender ?? '',
      id_doc_type: s.id_doc_type ?? 'CCCD',
      id_number: s.id_number ?? '',
      id_issue: formatBirth(s.id_issue_date, s.id_issue_year),
      id_issue_place: s.id_issue_place ?? '',
      permanent_address: s.permanent_address ?? '',
      relationship_type_id: s.relationship_type_id,
    },
    detainee: {
      full_name: d.full_name,
      alias: d.alias ?? '',
      birth: formatBirth(d.birth_date, d.birth_year),
      gender: d.gender ?? '',
      permanent_address: d.permanent_address ?? '',
      offense: d.offense ?? '',
      detention_no: d.detention_no ?? '',
      cell_no: d.cell_no ?? '',
      zone: d.zone ?? '',
    },
    items: o.items.map((it) => ({
      id: it.id,
      product_id: it.product_id,
      product_name: it.product_name,
      small_unit: it.small_unit_name,
      large_unit: it.large_unit_name,
      conversion_rate: it.conversion_rate,
      unit_price: it.unit_price,
      quantity: it.quantity,
      supplier_id: it.supplier_id,
    })),
  }
}

/** Giá trị form => dữ liệu gửi API. */
export function valuesToInput(v: OrderValues, type: OrderType, version?: number): OrderInput {
  const sb = parseBirth(v.sender.birth) ?? { birth_date: '', birth_year: null }
  const db = parseBirth(v.detainee.birth) ?? { birth_date: '', birth_year: null }
  const issue = parseBirth(v.sender.id_issue) ?? { birth_date: '', birth_year: null }
  // bỏ ô "birth" / "id_issue" của form (backend không nhận trường lạ), thay bằng ngày đầy đủ + năm
  const { birth: _sb, id_issue: _issue, ...sender } = v.sender
  const { birth: _db, ...detainee } = v.detainee
  return {
    order_type: type,
    location_id: v.location_id ?? undefined,
    order_date: v.order_date,
    note: v.note,
    version,
    reason: v.reason,
    sender: {
      ...sender,
      birth_date: sb.birth_date,
      birth_year: sb.birth_year,
      id_issue_date: issue.birth_date,
      id_issue_year: issue.birth_year,
    },
    detainee: { ...detainee, birth_date: db.birth_date, birth_year: db.birth_year },
    items: v.items.map((it) => ({ id: it.id, product_id: it.product_id, quantity: it.quantity, supplier_id: it.supplier_id })),
  }
}

/** Gắn lỗi theo trường từ backend vào form (backend dùng birth_date / birth_year, id_issue_date / id_issue_year; form dùng 1 ô). */
export function applyOrderErrors<T extends FieldValues>(err: unknown, setError: UseFormSetError<T>): string {
  if (err instanceof ApiError && Object.keys(err.fields).length > 0) {
    for (const [field, message] of Object.entries(err.fields)) {
      const name = field.replace(/\.birth_(date|year)$/, '.birth').replace(/\.id_issue_(date|year)$/, '.id_issue')
      setError(name as Path<T>, { type: 'server', message })
    }
    return 'Phiếu chưa hợp lệ, kiểm tra các ô báo đỏ.'
  }
  return errorMessage(err)
}

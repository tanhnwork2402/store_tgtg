import { describe, expect, it } from 'vitest'

import { createUserSchema } from './schemas'

describe('createUserSchema', () => {
  const base = { username: 'chiensi01', full_name: 'Trần Văn A', rank: '', position: '', phone: '', location_id: null, role_ids: [3] }
  it('hợp lệ', () => {
    expect(createUserSchema.safeParse(base).success).toBe(true)
  })
  it('bắt buộc chọn vai trò, tên đăng nhập không dấu', () => {
    const r = createUserSchema.safeParse({ ...base, username: 'có dấu', role_ids: [] })
    expect(r.success).toBe(false)
    const paths = r.error?.issues.map((i) => i.path[0])
    expect(paths).toEqual(expect.arrayContaining(['username', 'role_ids']))
  })
})

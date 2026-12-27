import { describe, expect, it } from 'vitest'

import { changePasswordSchema, passwordSchema, registerSchema } from './schemas'

describe('passwordSchema', () => {
  const s = passwordSchema(8)
  it.each([
    ['abc12345', true],
    ['Mật1khẩu', true],
    ['abc1234', false],
    ['abcdefgh', false],
    ['12345678', false],
  ])('%s => %s', (pw, ok) => {
    expect(s.safeParse(pw).success).toBe(ok)
  })
})

describe('registerSchema', () => {
  const base = { username: 'chiensi01', full_name: 'A', rank: '', position: '', phone: '', password: 'abc12345' }
  it('báo lỗi khi nhập lại mật khẩu không khớp', () => {
    const r = registerSchema(8).safeParse({ ...base, confirm_password: 'khac1234' })
    expect(r.success).toBe(false)
    expect(r.error?.issues[0].path).toEqual(['confirm_password'])
  })
  it('chấp nhận dữ liệu đúng', () => {
    expect(registerSchema(8).safeParse({ ...base, confirm_password: 'abc12345' }).success).toBe(true)
  })
})

describe('changePasswordSchema', () => {
  it('mật khẩu mới phải khác mật khẩu cũ', () => {
    const r = changePasswordSchema(8).safeParse({
      current_password: 'abc12345',
      new_password: 'abc12345',
      confirm_password: 'abc12345',
    })
    expect(r.success).toBe(false)
  })
})

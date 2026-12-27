import { describe, expect, it } from 'vitest'

import { allowedActions, effective, isTempLocked, type UserItem } from './api'

describe('quyền cuối = vai trò + ALLOW - DENY', () => {
  it('theo vai trò', () => {
    expect(effective(true, undefined)).toBe(true)
    expect(effective(false, undefined)).toBe(false)
  })
  it('ALLOW cho thêm, DENY luôn thắng', () => {
    expect(effective(false, 'ALLOW')).toBe(true)
    expect(effective(true, 'DENY')).toBe(false)
  })
})

describe('isTempLocked', () => {
  it('khoá tạm khi locked_until ở tương lai', () => {
    const now = Date.parse('2026-12-10T10:00:00Z')
    expect(isTempLocked({ locked_until: '2026-12-10T10:10:00Z' }, now)).toBe(true)
    expect(isTempLocked({ locked_until: '2026-12-10T09:50:00Z' }, now)).toBe(false)
    expect(isTempLocked({ locked_until: null }, now)).toBe(false)
  })
})

describe('allowedActions', () => {
  const u = (over: Partial<UserItem>): UserItem => ({
    id: 5, username: 'a', full_name: 'A', rank: null, position: null, phone: null, location_id: null, status: 'ACTIVE',
    is_system: false, must_change_password: false, locked_until: null, last_login_at: null, created_at: '', roles: [],
    ...over,
  })
  it('admin gốc và chính mình: không có thao tác', () => {
    expect(allowedActions(u({ is_system: true }), 1)).toEqual([])
    expect(allowedActions(u({}), 5)).toEqual([])
  })
  it('theo trạng thái', () => {
    expect(allowedActions(u({ status: 'PENDING' }), 1)).toEqual(['approve', 'reject'])
    expect(allowedActions(u({ status: 'LOCKED' }), 1)).toContain('unlock')
    expect(allowedActions(u({}), 1)).not.toContain('unlock')
    const now = Date.parse('2026-12-10T10:00:00Z')
    expect(allowedActions(u({ locked_until: '2026-12-10T10:05:00Z' }), 1, now)).toContain('unlock')
  })
})

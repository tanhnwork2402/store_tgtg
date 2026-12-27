import { describe, expect, it } from 'vitest'

import { formatDateTime, initials } from './format'

describe('format', () => {
  it('chữ viết tắt họ tên', () => {
    expect(initials('Nguyễn Văn An')).toBe('VA')
    expect(initials('An')).toBe('A')
  })
  it('ngày giờ rỗng / sai => gạch ngang', () => {
    expect(formatDateTime(null)).toBe('—')
    expect(formatDateTime('xyz')).toBe('—')
    expect(formatDateTime('2026-12-10T07:05:00Z')).toMatch(/10\/12\/2026/)
  })
})

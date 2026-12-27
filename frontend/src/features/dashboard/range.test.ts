import { describe, expect, it } from 'vitest'

import { changePct, compactMoney, matchPreset, presetRange } from './range'

describe('bảng điều khiển: khoảng ngày', () => {
  it('khoảng nhanh', () => {
    const t = '2026-03-05'
    expect(presetRange('today', t)).toEqual([t, t])
    expect(presetRange('yesterday', t)).toEqual(['2026-03-04', '2026-03-04'])
    expect(presetRange('7d', t)).toEqual(['2026-02-27', t])
    expect(presetRange('month', t)).toEqual(['2026-03-01', t])
    expect(presetRange('last-month', t)).toEqual(['2026-02-01', '2026-02-28'])
    expect(presetRange('quarter', t)).toEqual(['2026-01-01', t])
    expect(presetRange('last-year', t)).toEqual(['2025-01-01', '2025-12-31'])
    expect(presetRange('last-month', '2026-01-15')).toEqual(['2025-12-01', '2025-12-31'])
  })
  it('nhận ra khoảng nhanh', () => {
    expect(matchPreset('2026-03-01', '2026-03-05', '2026-03-05')).toBe('month')
    expect(matchPreset('2026-03-02', '2026-03-05', '2026-03-05')).toBeNull()
  })
  it('định dạng gọn, % thay đổi', () => {
    expect(compactMoney(1250000)).toBe('1,25tr')
    expect(compactMoney(35000)).toBe('35k')
    expect(compactMoney(500)).toBe('500')
    expect(changePct(150, 100)).toBe(50)
    expect(changePct(5, 0)).toBeNull()
  })
})

import { describe, expect, it } from 'vitest'

import { formatBirth, formatDate, moneyToWords, parseBirth, splitQuantity, todayISO } from './helpers'

describe('moneyToWords', () => {
  it.each([
    [0, 'Không đồng'],
    [5, 'Năm đồng'],
    [15, 'Mười lăm đồng'],
    [21, 'Hai mươi mốt đồng'],
    [105, 'Một trăm lẻ năm đồng'],
    [4500, 'Bốn nghìn năm trăm đồng'],
    [35000, 'Ba mươi lăm nghìn đồng'],
    [322500, 'Ba trăm hai mươi hai nghìn năm trăm đồng'],
    [1005000, 'Một triệu không trăm lẻ năm nghìn đồng'],
    [2000000, 'Hai triệu đồng'],
    [1250000000, 'Một tỷ hai trăm năm mươi triệu đồng'],
  ])('%i', (n, words) => {
    expect(moneyToWords(n)).toBe(words)
  })
})

describe('ngày tháng', () => {
  it('định dạng ngày', () => {
    expect(formatDate('2026-12-10')).toBe('10/12/2026')
    expect(formatDate(null)).toBe('—')
  })
  it('hôm nay theo giờ Việt Nam', () => {
    // 18:00 UTC ngày 31/12 = 01:00 ngày 01/01 giờ VN
    expect(todayISO(new Date('2026-12-31T18:00:00Z'))).toBe('2027-01-01')
  })
  it('ngày sinh: đủ ngày hoặc chỉ năm', () => {
    expect(parseBirth('12/3/1990')).toEqual({
      birth_date: '1990-03-12',
      birth_year: 1990,
    })
    expect(parseBirth('1990')).toEqual({ birth_date: '', birth_year: 1990 })
    expect(parseBirth('')).toEqual({ birth_date: '', birth_year: null })
    expect(parseBirth('31/2/1990')).toBeNull()
    expect(parseBirth('abc')).toBeNull()
    expect(formatBirth('1990-03-12', 1990)).toBe('12/03/1990')
    expect(formatBirth(null, 1990)).toBe('1990')
  })
})

describe('splitQuantity', () => {
  it('tách thùng / gói', () => {
    expect(splitQuantity(65, 30)).toEqual([2, 5])
    expect(splitQuantity(7, 1)).toEqual([0, 7])
  })
})

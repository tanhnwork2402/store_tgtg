import { describe, expect, it } from 'vitest'

import { parseMoney } from './money'

describe('parseMoney', () => {
  it.each([
    ['', 0],
    ['35000', 35_000],
    ['35.000', 35_000],
    ['1.250.000', 1_250_000],
    ['4500', 4_500],
    ['35', 35_000],
    ['0', 0],
    ['35k', 35_000],
    ['35K', 35_000],
    ['35n', 35_000],
    ['35 nghìn', 35_000],
    ['35k5', 35_500],
    ['2,5k', 2_500],
    ['1tr', 1_000_000],
    ['1tr2', 1_200_000],
    ['1tr25', 1_250_000],
    ['1.2tr', 1_200_000],
    ['1,2 triệu', 1_200_000],
    ['1m5', 1_500_000],
    ['500đ', 500],
    ['500d', 500],
    ['1.500đ', 1_500],
  ])('%s => %d', (input, want) => {
    expect(parseMoney(input)).toBe(want)
  })

  it.each(['abc', '35x', '1.2tr5', '-5', '1.23', '9999999999999'])('không hiểu "%s"', (input) => {
    expect(parseMoney(input)).toBeNull()
  })
})

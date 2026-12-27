import { describe, expect, it } from 'vitest'

import { groupByModule, type Permission } from './api'

const p = (id: number, module: string): Permission => ({
  id,
  code: `c${id}`,
  module,
  name: `Quyền ${id}`,
  description: null,
  sort_order: id,
})

describe('groupByModule', () => {
  it('gom quyền theo nhóm, giữ thứ tự xuất hiện', () => {
    const g = groupByModule([p(1, 'Phiếu'), p(2, 'Phiếu'), p(3, 'Hệ thống'), p(4, 'Phiếu')])
    expect(g.map((x) => x.module)).toEqual(['Phiếu', 'Hệ thống'])
    expect(g[0].items.map((x) => x.id)).toEqual([1, 2, 4])
  })
})

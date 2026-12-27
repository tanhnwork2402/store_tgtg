import { describe, expect, it } from 'vitest'

import { filterNav, NAV, normalizeVi, SEARCH_ENTRIES, searchEntries, titleForPath } from './nav'

describe('nav', () => {
  it('bỏ dấu tiếng Việt để tìm kiếm', () => {
    expect(normalizeVi('  Lập Phiếu Đơn  ')).toBe('lap phieu don')
  })
  it('tìm "hang hoa" ra mục Hàng hoá & giá bán', () => {
    const found = SEARCH_ENTRIES.filter((e) => normalizeVi(e.title).includes('hang hoa'))
    expect(found.map((e) => e.title)).toContain('Hàng hoá & giá bán')
  })
  it('lấy tiêu đề trang theo đường dẫn', () => {
    expect(titleForPath('/system/health')).toBe('Kiểm tra hệ thống')
    expect(titleForPath('/change-password')).toBe('Đổi mật khẩu')
  })
})

describe('filterNav theo quyền', () => {
  const titles = (perms: string[]) =>
    searchEntries(filterNav(NAV, perms)).map((e) => e.title)

  it('không có quyền quản trị => không thấy menu người dùng, vai trò', () => {
    const t = titles(['order.view', 'order.create'])
    expect(t).toContain('Danh sách phiếu')
    expect(t).not.toContain('Người dùng')
    expect(t).not.toContain('Vai trò & quyền')
    expect(t).not.toContain('Doanh thu')
  })
  it('nhóm không còn mục con thì ẩn cả nhóm', () => {
    const nav = filterNav(NAV, [])
    expect(nav.flatMap((s) => s.items).map((i) => i.title)).not.toContain('Người dùng & phân quyền')
    expect(nav.flatMap((s) => s.items).map((i) => i.title)).toContain('Bảng điều khiển')
  })
  it('quyền dạng mảng: có 1 trong các quyền là đủ', () => {
    expect(titles(['product.price_update'])).toContain('Hàng hoá & giá bán')
    expect(titles(['user.manage'])).toEqual(expect.arrayContaining(['Người dùng', 'Yêu cầu đặt lại mật khẩu']))
  })
})

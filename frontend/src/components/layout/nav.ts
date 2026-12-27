import { BarChart3, Building2, LayoutDashboard, Package, ReceiptText, Settings, Users, type LucideIcon } from 'lucide-react'

import { hasPermission, PERM, type PermissionRequirement } from '@/features/auth/permissions'

/**
 * Cấu hình menu bên trái + ô tìm kiếm chức năng.
 * - soon: chức năng chưa làm (hiện mờ, nhãn "Sắp có"). Làm xong thì bỏ soon và khai báo route.
 * - permission: mã quyền cần có (mảng = có 1 trong các quyền). Không có quyền => ẩn khỏi menu và ô tìm kiếm.
 *   Route tương ứng phải bọc RequirePermission cùng mã quyền (app/router.tsx).
 */
export type NavLeaf = { title: string; to: string; soon?: boolean; permission?: PermissionRequirement }
export type NavItem = { title: string; icon: LucideIcon; to?: string; soon?: boolean; children?: NavLeaf[] }
export type NavSection = { label?: string; items: NavItem[] }

export const NAV: NavSection[] = [
  {
    items: [{ title: 'Bảng điều khiển', icon: LayoutDashboard, to: '/' }],
  },
  {
    label: 'Nghiệp vụ',
    items: [
      {
        title: 'Phiếu bán hàng',
        icon: ReceiptText,
        children: [
          { title: 'Lập phiếu hàng tổng hợp', to: '/orders/general/new', permission: PERM.orderCreate },
          { title: 'Lập phiếu thực phẩm chín', to: '/orders/cooked/new', permission: PERM.orderCreate },
          { title: 'Danh sách phiếu', to: '/orders', permission: PERM.orderView },
        ],
      },
      {
        title: 'Hàng hoá',
        icon: Package,
        children: [
          { title: 'Hàng hoá & giá bán', to: '/catalog/products', permission: [PERM.productManage, PERM.productPriceUpdate] },
          { title: 'Loại hàng', to: '/catalog/categories', permission: PERM.productManage },
          { title: 'Quy cách đơn vị', to: '/catalog/units', permission: PERM.productManage },
          { title: 'Nhà cung cấp', to: '/catalog/suppliers', permission: PERM.supplierManage },
        ],
      },
      {
        title: 'Báo cáo thống kê',
        icon: BarChart3,
        children: [
          { title: 'Báo cáo & bảng kê', to: '/reports', permission: PERM.reportView },
          { title: 'Cấu hình in báo cáo', to: '/reports/config', permission: PERM.reportView },
        ],
      },
    ],
  },
  {
    label: 'Hệ thống',
    items: [
      {
        title: 'Người dùng & phân quyền',
        icon: Users,
        children: [
          { title: 'Người dùng', to: '/admin/users', permission: PERM.userManage },
          { title: 'Vai trò & quyền', to: '/admin/roles', permission: PERM.roleManage },
          { title: 'Yêu cầu đặt lại mật khẩu', to: '/admin/password-resets', permission: PERM.userManage },
        ],
      },
      {
        title: 'Danh mục chung',
        icon: Building2,
        children: [
          { title: 'Chi nhánh / trung tâm', to: '/admin/locations', permission: PERM.locationManage },
          { title: 'Quan hệ với người TGTG', to: '/admin/relationships', permission: PERM.relationshipManage },
        ],
      },
      {
        title: 'Quản trị hệ thống',
        icon: Settings,
        children: [
          { title: 'Kiểm tra hệ thống', to: '/system/health' },
          { title: 'Cấu hình', to: '/system/settings', soon: true, permission: PERM.userManage },
          { title: 'Nhật ký hệ thống', to: '/system/audit', soon: true, permission: PERM.auditView },
          { title: 'Thùng rác', to: '/system/trash', soon: true, permission: PERM.auditView },
        ],
      },
    ],
  },
]

/** Menu sau khi bỏ mục không có quyền; nhóm không còn mục con nào thì ẩn cả nhóm, section rỗng thì ẩn. */
export function filterNav(nav: NavSection[], perms: readonly string[]): NavSection[] {
  return nav
    .map((section) => ({
      ...section,
      items: section.items
        .map((item) =>
          item.children ? { ...item, children: item.children.filter((c) => hasPermission(perms, c.permission)) } : item,
        )
        .filter((item) => !item.children || item.children.length > 0),
    }))
    .filter((section) => section.items.length > 0)
}

export type SearchEntry = { title: string; to: string; group: string; icon: LucideIcon; soon: boolean }

/** Danh sách phẳng các chức năng (cho ô tìm kiếm). */
export function searchEntries(nav: NavSection[]): SearchEntry[] {
  return nav.flatMap((section) =>
    section.items.flatMap((item): SearchEntry[] =>
      item.children
        ? item.children.map((c) => ({ title: c.title, to: c.to, group: item.title, icon: item.icon, soon: !!c.soon }))
        : item.to
          ? [{ title: item.title, to: item.to, group: section.label ?? 'Chung', icon: item.icon, soon: !!item.soon }]
          : [],
    ),
  )
}

/** Mọi chức năng, không lọc quyền (dùng để lấy tiêu đề trang). */
export const SEARCH_ENTRIES: SearchEntry[] = searchEntries(NAV)

/** Ghép thêm trang không nằm trong menu (để hiện tiêu đề trên thanh trên). */
export const EXTRA_TITLES: Record<string, string> = {
  '/change-password': 'Đổi mật khẩu',
}

export function titleForPath(pathname: string): string | undefined {
  const exact = SEARCH_ENTRIES.find((e) => e.to === pathname)?.title ?? EXTRA_TITLES[pathname]
  if (exact) return exact
  if (/^\/admin\/users\/\d+$/.test(pathname)) return 'Chi tiết người dùng'
  if (/^\/admin\/roles\/(new|\d+)$/.test(pathname)) return 'Vai trò & quyền'
  if (/^\/orders\/\d+\/edit$/.test(pathname)) return 'Sửa phiếu'
  if (/^\/orders\/\d+$/.test(pathname)) return 'Chi tiết phiếu'
  return undefined
}

/** Bỏ dấu tiếng Việt để tìm "lap phieu" ra "Lập phiếu". */
export function normalizeVi(s: string): string {
  return s.normalize('NFD').replace(/[̀-ͯ]/g, '').replace(/đ/g, 'd').replace(/Đ/g, 'D').toLowerCase().trim()
}

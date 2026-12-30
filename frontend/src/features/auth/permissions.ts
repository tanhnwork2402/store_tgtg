import { useAuth } from './useAuth'

/** Mã quyền: PHẢI khớp bảng permissions / backend internal/rbac. Kiểm tra theo mã, không theo tên vai trò. */
export const PERM = {
  orderView: 'order.view',
  orderCreate: 'order.create',
  orderUpdate: 'order.update',
  orderCancel: 'order.cancel',
  productManage: 'product.manage',
  productPriceUpdate: 'product.price_update',
  supplierManage: 'supplier.manage',
  reportView: 'report.view',
  reportExport: 'report.export',
  locationManage: 'location.manage',
  relationshipManage: 'relationship.manage',
  userManage: 'user.manage',
  roleManage: 'role.manage',
  auditView: 'audit.view',
} as const

export type Permission = (typeof PERM)[keyof typeof PERM]

/** Vào thùng rác: có 1 trong các quyền quản lý dữ liệu (khớp trashKinds ở backend internal/system/trash.go). */
export const TRASH_PERMS = [
  PERM.productManage,
  PERM.supplierManage,
  PERM.locationManage,
  PERM.relationshipManage,
  PERM.userManage,
  PERM.roleManage,
] as const

/** Yêu cầu quyền: 1 mã, hoặc mảng mã = có ÍT NHẤT 1 trong các mã đó. */
export type PermissionRequirement = string | readonly string[]

export function hasPermission(perms: readonly string[] | undefined, need?: PermissionRequirement): boolean {
  if (!need) return true
  if (!perms) return false
  return typeof need === 'string' ? perms.includes(need) : need.some((p) => perms.includes(p))
}

/** Hàm kiểm tra quyền của người đang đăng nhập: const can = useCan(); can(PERM.userManage). */
export function useCan() {
  const { user } = useAuth()
  return (need?: PermissionRequirement) => hasPermission(user?.permissions, need)
}

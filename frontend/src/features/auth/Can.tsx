import type { ReactNode } from 'react'

import { type PermissionRequirement, useCan } from './permissions'

/**
 * Chỉ hiện nội dung khi có quyền. Chỉ để ẩn nút / menu cho gọn:
 * backend vẫn kiểm tra quyền ở mọi API, giao diện không phải là lớp bảo vệ.
 */
export function Can({ perm, children, fallback = null }: { perm: PermissionRequirement; children: ReactNode; fallback?: ReactNode }) {
  return useCan()(perm) ? children : fallback
}

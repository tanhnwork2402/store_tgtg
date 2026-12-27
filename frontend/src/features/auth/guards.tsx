import { Navigate, Outlet, useLocation } from 'react-router'

import { PageLoader } from '@/components/common/PageLoader'
import ForbiddenPage from '@/pages/ForbiddenPage'

import { hasPermission, type PermissionRequirement } from './permissions'
import { useAuth } from './useAuth'

/** Chỉ cho vào khi đã đăng nhập. Bị bắt đổi mật khẩu => chỉ được vào trang đổi mật khẩu. */
export function RequireAuth() {
  const { user, isLoading } = useAuth()
  const location = useLocation()

  if (isLoading) return <PageLoader />
  if (!user) return <Navigate to="/login" replace state={{ from: location.pathname }} />
  if (user.must_change_password && location.pathname !== '/change-password') {
    return <Navigate to="/change-password" replace />
  }
  return <Outlet />
}

/** Trang dành cho khách (đăng nhập, đăng ký...): đã đăng nhập thì chuyển về trang chủ. */
export function GuestOnly() {
  const { user, isLoading } = useAuth()
  if (isLoading) return <PageLoader />
  if (user) return <Navigate to="/" replace />
  return <Outlet />
}

/** Route chỉ cho người có quyền (dùng bên trong RequireAuth). Không có quyền => trang 403. */
export function RequirePermission({ perm }: { perm: PermissionRequirement }) {
  const { user } = useAuth()
  if (!hasPermission(user?.permissions, perm)) return <ForbiddenPage />
  return <Outlet />
}

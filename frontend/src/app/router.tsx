// Các trang lazy khai báo ngay tại đây là chủ đích (file cấu hình route, không phải component).
// oxlint-disable react/only-export-components
import { lazy, Suspense, type ReactNode } from 'react'
import { createBrowserRouter } from 'react-router'

import { PageLoader } from '@/components/common/PageLoader'
import { AppLayout } from '@/components/layout/AppLayout'
import { AuthLayout } from '@/components/layout/AuthLayout'
import { GuestOnly, RequireAuth, RequirePermission } from '@/features/auth/guards'
import { PERM, TRASH_PERMS, type PermissionRequirement } from '@/features/auth/permissions'
import ErrorPage from '@/pages/ErrorPage'
import NotFoundPage from '@/pages/NotFoundPage'

// lazy(): mỗi trang tách thành 1 file JS riêng, chỉ tải khi mở trang => mở ứng dụng nhanh hơn.
const LoginPage = lazy(() => import('@/features/auth/pages/LoginPage'))
const RegisterPage = lazy(() => import('@/features/auth/pages/RegisterPage'))
const ForgotPasswordPage = lazy(() => import('@/features/auth/pages/ForgotPasswordPage'))
const ChangePasswordPage = lazy(() => import('@/features/auth/pages/ChangePasswordPage'))
const HomePage = lazy(() => import('@/pages/HomePage'))
const HealthPage = lazy(() => import('@/features/system/HealthPage'))
const UsersPage = lazy(() => import('@/features/users/pages/UsersPage'))
const UserDetailPage = lazy(() => import('@/features/users/pages/UserDetailPage'))
const PasswordResetsPage = lazy(() => import('@/features/users/pages/PasswordResetsPage'))
const RolesPage = lazy(() => import('@/features/roles/pages/RolesPage'))
const RoleEditPage = lazy(() => import('@/features/roles/pages/RoleEditPage'))
const ProductsPage = lazy(() => import('@/features/catalog/pages/ProductsPage'))
const CategoriesPage = lazy(() => import('@/features/catalog/pages/CategoriesPage'))
const UnitsPage = lazy(() => import('@/features/catalog/pages/UnitsPage'))
const SuppliersPage = lazy(() => import('@/features/catalog/pages/SuppliersPage'))
const LocationsPage = lazy(() => import('@/features/catalog/pages/LocationsPage'))
const RelationshipsPage = lazy(() => import('@/features/catalog/pages/RelationshipsPage'))
const OrdersPage = lazy(() => import('@/features/orders/pages/OrdersPage'))
const OrderFormPage = lazy(() => import('@/features/orders/pages/OrderFormPage'))
const OrderDetailPage = lazy(() => import('@/features/orders/pages/OrderDetailPage'))
const OrderPrintPage = lazy(() => import('@/features/orders/pages/OrderPrintPage'))
const ReportsPage = lazy(() => import('@/features/reports/pages/ReportsPage'))
const ReportViewPage = lazy(() => import('@/features/reports/pages/ReportViewPage'))
const ReportConfigPage = lazy(() => import('@/features/reports/pages/ReportConfigPage'))
const SettingsPage = lazy(() => import('@/features/system/SettingsPage'))
const AuditLogPage = lazy(() => import('@/features/system/AuditLogPage'))
const TrashPage = lazy(() => import('@/features/system/TrashPage'))

const page = (node: ReactNode) => <Suspense fallback={<PageLoader />}>{node}</Suspense>

/** 1 trang cần quyền: bọc RequirePermission (cùng mã quyền với mục menu trong nav.ts). */
const guarded = (perm: PermissionRequirement, path: string, node: ReactNode) => ({
  element: <RequirePermission perm={perm} />,
  children: [{ path, element: page(node) }],
})

export const router = createBrowserRouter([
  {
    errorElement: <ErrorPage />,
    children: [
      // Trang cho khách (chưa đăng nhập)
      {
        element: <GuestOnly />,
        children: [
          {
            element: <AuthLayout />,
            children: [
              { path: '/login', element: page(<LoginPage />) },
              { path: '/register', element: page(<RegisterPage />) },
              { path: '/forgot-password', element: page(<ForgotPasswordPage />) },
            ],
          },
        ],
      },
      // Trang kiểm tra hệ thống công khai (dùng khi chưa đăng nhập được để chẩn đoán)
      { path: '/status', element: <div className="min-h-svh bg-muted/40 px-4 py-10">{page(<HealthPage />)}</div> },
      // Trang cần đăng nhập
      {
        element: <RequireAuth />,
        children: [
          // Trang in phiếu: không có menu, khổ A4 ngang.
          guarded(PERM.orderView, '/orders/:id/print', <OrderPrintPage />),
          // Xem / in báo cáo đúng khổ giấy (giai đoạn 6)
          guarded(PERM.reportView, '/reports/view/:key', <ReportViewPage />),
          {
            element: <AppLayout />,
            children: [
              { path: '/', element: page(<HomePage />) },
              { path: '/change-password', element: page(<ChangePasswordPage />) },
              { path: '/system/health', element: page(<HealthPage />) },
              // Mỗi nhóm trang bọc RequirePermission đúng mã quyền như trong nav.ts (backend cũng kiểm tra lại).
              {
                element: <RequirePermission perm={PERM.userManage} />,
                children: [
                  { path: '/admin/users', element: page(<UsersPage />) },
                  { path: '/admin/users/:id', element: page(<UserDetailPage />) },
                  { path: '/admin/password-resets', element: page(<PasswordResetsPage />) },
                ],
              },
              {
                element: <RequirePermission perm={PERM.roleManage} />,
                children: [
                  { path: '/admin/roles', element: page(<RolesPage />) },
                  { path: '/admin/roles/:id', element: page(<RoleEditPage />) },
                ],
              },
              // Danh mục (giai đoạn 4)
              guarded([PERM.productManage, PERM.productPriceUpdate], '/catalog/products', <ProductsPage />),
              guarded(PERM.productManage, '/catalog/categories', <CategoriesPage />),
              guarded(PERM.productManage, '/catalog/units', <UnitsPage />),
              guarded(PERM.supplierManage, '/catalog/suppliers', <SuppliersPage />),
              guarded(PERM.locationManage, '/admin/locations', <LocationsPage />),
              guarded(PERM.relationshipManage, '/admin/relationships', <RelationshipsPage />),
              // Phiếu bán hàng (giai đoạn 5)
              guarded(PERM.orderView, '/orders', <OrdersPage />),
              guarded(PERM.orderCreate, '/orders/general/new', <OrderFormPage key="general" type="GENERAL" />),
              guarded(PERM.orderCreate, '/orders/cooked/new', <OrderFormPage key="cooked" type="COOKED_FOOD" />),
              guarded(PERM.orderView, '/orders/:id', <OrderDetailPage />),
              guarded(PERM.orderUpdate, '/orders/:id/edit', <OrderFormPage />),
              // Báo cáo (giai đoạn 6)
              guarded(PERM.reportView, '/reports', <ReportsPage />),
              guarded(PERM.reportView, '/reports/config', <ReportConfigPage />),
              guarded(PERM.userManage, '/system/settings', <SettingsPage />),
              guarded(PERM.auditView, '/system/audit', <AuditLogPage />),
              guarded(TRASH_PERMS, '/system/trash', <TrashPage />),
              { path: '*', element: <NotFoundPage /> },
            ],
          },
        ],
      },
    ],
  },
])

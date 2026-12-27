import { PageHeader } from '@/components/common/PageHeader'
import { PERM, useCan } from '@/features/auth/permissions'
import { useAuth } from '@/features/auth/useAuth'
import { QuickActions } from '@/features/dashboard/QuickActions'
import { AccountCard, SystemStatusCard } from '@/features/dashboard/SidePanels'
import { StatsBoard } from '@/features/dashboard/StatsBoard'
import { BRAND } from '@/lib/brand'

function greeting() {
  const h = new Date().getHours()
  if (h < 11) return 'Chào buổi sáng'
  if (h < 14) return 'Chào buổi trưa'
  if (h < 18) return 'Chào buổi chiều'
  return 'Chào buổi tối'
}

/** Bảng điều khiển: thống kê bán hàng (người có quyền xem báo cáo) + lối tắt + thông tin tài khoản. */
export default function HomePage() {
  const { user } = useAuth()
  const can = useCan()
  if (!user) return null
  const stats = can(PERM.reportView)

  return (
    <>
      <PageHeader
        title={`${greeting()}, ${user.full_name}`}
        description={`Tổng quan hoạt động bán hàng · ${BRAND.unitName} - ${BRAND.parentUnit}`}
      />
      {stats && <StatsBoard />}
      <div className="mt-4 grid gap-4 xl:grid-cols-3">
        <div className="grid content-start gap-4 xl:col-span-2">
          <QuickActions />
        </div>
        <div className="grid content-start gap-4">
          <AccountCard user={user} />
          <SystemStatusCard />
        </div>
      </div>
    </>
  )
}

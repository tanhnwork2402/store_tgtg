import { Outlet } from 'react-router'

import { Separator } from '@/components/ui/separator'
import { SidebarInset, SidebarProvider, SidebarTrigger } from '@/components/ui/sidebar'
import { useAuth } from '@/features/auth/useAuth'

import { AppSidebar } from './AppSidebar'
import { GlobalSearch } from './GlobalSearch'
import { FullscreenButton, NotificationsButton, TodayLabel } from './HeaderActions'
import { UserMenu } from './UserMenu'

/** Đọc trạng thái menu (mở / thu gọn) đã lưu từ lần trước. */
function sidebarDefaultOpen() {
  return !document.cookie.split('; ').includes('sidebar_state=false')
}

/** Khung chính sau khi đăng nhập: menu trái + thanh trên + nội dung. */
export function AppLayout() {
  const { user } = useAuth()
  if (!user) return null // RequireAuth đã đảm bảo có user, dòng này chỉ để TypeScript yên tâm

  return (
    <SidebarProvider defaultOpen={sidebarDefaultOpen()}>
      <AppSidebar />
      <SidebarInset className="min-w-0 bg-muted/50">
        <header className="sticky top-0 z-20 flex h-14 shrink-0 items-center gap-2 border-b bg-background/95 px-3 backdrop-blur md:px-4">
          <SidebarTrigger aria-label="Thu gọn / mở rộng menu" />
          <Separator orientation="vertical" className="mr-1 data-[orientation=vertical]:h-5" />
          <GlobalSearch />
          <div className="ml-auto flex items-center gap-1">
            <TodayLabel />
            <Separator orientation="vertical" className="mx-2 hidden data-[orientation=vertical]:h-5 lg:block" />
            <FullscreenButton />
            <NotificationsButton />
            <UserMenu user={user} />
          </div>
        </header>
        <main className="flex-1 p-4 md:p-6">
          <Outlet />
        </main>
      </SidebarInset>
    </SidebarProvider>
  )
}

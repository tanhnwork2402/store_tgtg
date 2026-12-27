import { useEffect, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Bell, CalendarDays, KeyRound, Maximize, Minimize, UserPlus } from 'lucide-react'
import { Link } from 'react-router'

import { Button } from '@/components/ui/button'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import { PERM, useCan } from '@/features/auth/permissions'
import { userKeys, usersApi } from '@/features/users/api'

/** Ngày hôm nay, ví dụ "Thứ Năm, 10/12/2026". */
export function TodayLabel() {
  const [now] = useState(() => new Date())
  const today = now.toLocaleDateString('vi-VN', {
    weekday: 'long',
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
  })
  return (
    <span className="hidden items-center gap-1.5 text-sm text-muted-foreground lg:flex">
      <CalendarDays className="size-4" />
      <span className="first-letter:uppercase">{today}</span>
    </span>
  )
}

/** Nút bật/tắt toàn màn hình (tiện khi lập phiếu tại quầy). */
export function FullscreenButton() {
  const [isFull, setIsFull] = useState(() => !!document.fullscreenElement)
  useEffect(() => {
    const onChange = () => setIsFull(!!document.fullscreenElement)
    document.addEventListener('fullscreenchange', onChange)
    return () => document.removeEventListener('fullscreenchange', onChange)
  }, [])
  const toggle = () => {
    if (document.fullscreenElement) void document.exitFullscreen()
    else void document.documentElement.requestFullscreen().catch(() => undefined)
  }
  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <Button variant="ghost" size="icon" onClick={toggle} aria-label="Toàn màn hình">
          {isFull ? <Minimize /> : <Maximize />}
        </Button>
      </TooltipTrigger>
      <TooltipContent>{isFull ? 'Thoát toàn màn hình' : 'Toàn màn hình'}</TooltipContent>
    </Tooltip>
  )
}

/** Thông báo việc cần xử lý: tài khoản chờ duyệt, yêu cầu đặt lại mật khẩu (chỉ người có quyền user.manage). */
export function NotificationsButton() {
  const canManage = useCan()(PERM.userManage)
  const [open, setOpen] = useState(false)
  const counts = useQuery({
    queryKey: userKeys.pendingCounts,
    queryFn: usersApi.pendingCounts,
    enabled: canManage,
    refetchInterval: 60_000, // kiểm tra lại mỗi phút
  })
  const items = [
    {
      n: counts.data?.pending_users ?? 0,
      to: '/admin/users?status=PENDING',
      icon: UserPlus,
      text: (n: number) => `${n} tài khoản đăng ký đang chờ duyệt`,
    },
    {
      n: counts.data?.pending_resets ?? 0,
      to: '/admin/password-resets',
      icon: KeyRound,
      text: (n: number) => `${n} yêu cầu đặt lại mật khẩu`,
    },
  ].filter((i) => i.n > 0)
  const total = items.reduce((s, i) => s + i.n, 0)

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        <Button variant="ghost" size="icon" aria-label={total ? `Thông báo (${total})` : 'Thông báo'} className="relative">
          <Bell />
          {total > 0 && (
            <span className="absolute top-1 right-1 flex min-w-4 items-center justify-center rounded-full bg-rose-600 px-1 text-[10px] leading-4 font-semibold text-white">
              {total > 99 ? '99+' : total}
            </span>
          )}
        </Button>
      </PopoverTrigger>
      <PopoverContent align="end" className="w-80 p-0">
        <div className="border-b px-4 py-3 text-sm font-semibold">Thông báo</div>
        {items.length === 0 ? (
          <div className="flex flex-col items-center gap-2 px-4 py-8 text-center text-sm text-muted-foreground">
            <Bell className="size-6 opacity-40" />
            Không có thông báo mới
          </div>
        ) : (
          <ul className="py-1">
            {items.map((i) => (
              <li key={i.to}>
                <Link
                  to={i.to}
                  onClick={() => setOpen(false)}
                  className="flex items-center gap-3 px-4 py-3 text-sm hover:bg-muted"
                >
                  <span className="flex size-8 shrink-0 items-center justify-center rounded-full bg-amber-50 text-amber-600">
                    <i.icon className="size-4" />
                  </span>
                  {i.text(i.n)}
                </Link>
              </li>
            ))}
          </ul>
        )}
      </PopoverContent>
    </Popover>
  )
}

import { BarChart3, ClipboardList, CookingPot, FileSearch, Package, ShoppingBasket, type LucideIcon } from 'lucide-react'
import { Link } from 'react-router'

import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { PERM, useCan, type PermissionRequirement } from '@/features/auth/permissions'
import { TONES, type Tone } from '@/lib/tones'
import { cn } from '@/lib/utils'

type Action = {
  title: string
  description: string
  icon: LucideIcon
  to: string
  tone: Tone
  soon?: boolean
  permission?: PermissionRequirement
}

const ACTIONS: Action[] = [
  {
    title: 'Lập phiếu tổng hợp',
    description: 'Hàng sinh hoạt + thực phẩm',
    icon: ShoppingBasket,
    to: '/orders/general/new',
    tone: 'blue',
    permission: PERM.orderCreate,
  },
  {
    title: 'Lập phiếu TP chín',
    description: 'Thực phẩm nấu chín',
    icon: CookingPot,
    to: '/orders/cooked/new',
    tone: 'amber',
    permission: PERM.orderCreate,
  },
  {
    title: 'Tra cứu phiếu',
    description: 'Theo số phiếu, CCCD, số giam',
    icon: FileSearch,
    to: '/orders',
    tone: 'violet',
    permission: PERM.orderView,
  },
  {
    title: 'Hàng hoá & giá',
    description: 'Danh mục, đổi giá',
    icon: Package,
    to: '/catalog/products',
    tone: 'emerald',
    permission: [PERM.productManage, PERM.productPriceUpdate],
  },
  {
    title: 'Báo cáo & bảng kê',
    description: 'Bảng kê, bảng giá, in / PDF / Excel',
    icon: BarChart3,
    to: '/reports',
    tone: 'rose',
    permission: PERM.reportView,
  },
  {
    title: 'Danh sách phiếu',
    description: 'Phiếu đã lập, đã huỷ',
    icon: ClipboardList,
    to: '/orders',
    tone: 'blue',
    permission: PERM.orderView,
  },
]

/** Lối tắt tới các nghiệp vụ dùng nhiều nhất. */
export function QuickActions() {
  const can = useCan()
  const actions = ACTIONS.filter((a) => can(a.permission))
  if (actions.length === 0) return null
  return (
    <Card>
      <CardHeader>
        <CardTitle className="text-base">Thao tác nhanh</CardTitle>
      </CardHeader>
      <CardContent className="grid grid-cols-2 gap-3 sm:grid-cols-3">
        {actions.map((a) => {
          const body = (
            <>
              <div className={cn('flex size-10 items-center justify-center rounded-lg', TONES[a.tone])}>
                <a.icon className="size-5" />
              </div>
              <div className="min-w-0">
                <p className="text-sm font-medium">{a.title}</p>
                <p className="truncate text-xs text-muted-foreground">{a.description}</p>
              </div>
              {a.soon && (
                <span className="absolute top-2 right-2 rounded bg-muted px-1.5 py-0.5 text-[10px] text-muted-foreground">
                  Sắp có
                </span>
              )}
            </>
          )
          const cls = 'relative flex flex-col gap-3 rounded-lg border p-4 text-left transition-colors'
          return a.soon ? (
            <div key={a.title} aria-disabled className={cn(cls, 'cursor-not-allowed opacity-60')}>
              {body}
            </div>
          ) : (
            <Link key={a.title} to={a.to} className={cn(cls, 'hover:border-primary/40 hover:bg-accent')}>
              {body}
            </Link>
          )
        })}
      </CardContent>
    </Card>
  )
}

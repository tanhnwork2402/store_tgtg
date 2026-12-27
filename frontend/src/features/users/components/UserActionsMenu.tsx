import { Ban, Eye, KeyRound, LockKeyhole, LockKeyholeOpen, MoreHorizontal, Trash2, UserCheck } from 'lucide-react'
import { Link } from 'react-router'

import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'

import { allowedActions, type UserAction, type UserItem } from '../api'

const ITEMS: Record<UserAction, { label: string; icon: typeof Eye; danger?: boolean }> = {
  approve: { label: 'Duyệt tài khoản', icon: UserCheck },
  reject: { label: 'Từ chối đăng ký', icon: Ban, danger: true },
  unlock: { label: 'Mở khoá', icon: LockKeyholeOpen },
  reset: { label: 'Đặt lại mật khẩu', icon: KeyRound },
  lock: { label: 'Khoá tài khoản', icon: LockKeyhole, danger: true },
  delete: { label: 'Xoá tài khoản', icon: Trash2, danger: true },
}

export function UserActionsMenu({
  user,
  selfId,
  onAction,
  showView = true,
}: {
  user: UserItem
  selfId?: number
  onAction: (a: UserAction, u: UserItem) => void
  showView?: boolean
}) {
  const actions = allowedActions(user, selfId)
  const safe = actions.filter((a) => !ITEMS[a].danger)
  const danger = actions.filter((a) => ITEMS[a].danger)
  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button variant="ghost" size="icon-sm" aria-label="Thao tác">
          <MoreHorizontal />
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="w-52">
        {showView && (
          <DropdownMenuItem asChild>
            <Link to={`/admin/users/${user.id}`}>
              <Eye /> Xem chi tiết
            </Link>
          </DropdownMenuItem>
        )}
        {safe.map((a) => {
          const { label, icon: Icon } = ITEMS[a]
          return (
            <DropdownMenuItem key={a} onSelect={() => onAction(a, user)}>
              <Icon /> {label}
            </DropdownMenuItem>
          )
        })}
        {danger.length > 0 && (safe.length > 0 || showView) && <DropdownMenuSeparator />}
        {danger.map((a) => {
          const { label, icon: Icon } = ITEMS[a]
          return (
            <DropdownMenuItem key={a} variant="destructive" onSelect={() => onAction(a, user)}>
              <Icon /> {label}
            </DropdownMenuItem>
          )
        })}
        {!showView && actions.length === 0 && (
          <DropdownMenuItem disabled>Không có thao tác</DropdownMenuItem>
        )}
      </DropdownMenuContent>
    </DropdownMenu>
  )
}

import type { ReactNode } from 'react'
import { Eye, EyeOff, MoreHorizontal, Pencil, Trash2 } from 'lucide-react'

import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'

/** Menu thao tác 1 dòng danh mục: Sửa / Ẩn-Hiện / Xoá (+ mục riêng truyền qua extra). */
export function RowMenu({
  active,
  onEdit,
  onToggle,
  onDelete,
  extra,
  protectedRow,
}: {
  active: boolean
  onEdit?: () => void
  onToggle?: () => void
  onDelete?: () => void
  extra?: ReactNode
  /** Mục mặc định của hệ thống: không ẩn, không xoá. */
  protectedRow?: boolean
}) {
  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button variant="ghost" size="icon-sm" aria-label="Thao tác">
          <MoreHorizontal />
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="w-44">
        {onEdit && (
          <DropdownMenuItem onSelect={onEdit}>
            <Pencil /> Sửa
          </DropdownMenuItem>
        )}
        {extra}
        {!protectedRow && onToggle && (
          <DropdownMenuItem onSelect={onToggle}>
            {active ? <EyeOff /> : <Eye />} {active ? 'Ẩn (ngừng dùng)' : 'Hiện lại'}
          </DropdownMenuItem>
        )}
        {!protectedRow && onDelete && (
          <>
            <DropdownMenuSeparator />
            <DropdownMenuItem variant="destructive" onSelect={onDelete}>
              <Trash2 /> Xoá
            </DropdownMenuItem>
          </>
        )}
      </DropdownMenuContent>
    </DropdownMenu>
  )
}

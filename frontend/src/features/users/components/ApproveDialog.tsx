import { useState } from 'react'

import { FormAlert } from '@/components/common/FormAlert'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { ApiError, errorMessage } from '@/lib/api'

import type { UserItem } from '../api'
import { RoleChecklist } from './RoleChecklist'

/** Duyệt tài khoản đăng ký: bắt buộc chọn vai trò. */
export function ApproveDialog({
  user,
  onClose,
  onApprove,
}: {
  user: UserItem | null
  onClose: () => void
  onApprove: (roleIds: number[]) => Promise<unknown>
}) {
  const [roleIds, setRoleIds] = useState<number[]>([])
  const [error, setError] = useState('')
  const [pending, setPending] = useState(false)

  const close = () => {
    if (pending) return
    setRoleIds([])
    setError('')
    onClose()
  }

  const submit = async () => {
    if (roleIds.length === 0) {
      setError('Chọn ít nhất 1 vai trò cho tài khoản')
      return
    }
    setPending(true)
    try {
      await onApprove(roleIds)
      setPending(false)
      setRoleIds([])
      setError('')
      onClose()
    } catch (e) {
      setPending(false)
      setError(e instanceof ApiError && e.fields.role_ids ? e.fields.role_ids : errorMessage(e))
    }
  }

  return (
    <Dialog open={!!user} onOpenChange={(o) => !o && close()}>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>Duyệt tài khoản</DialogTitle>
          <DialogDescription>
            <b className="text-foreground">{user?.full_name}</b> ({user?.username})
            {user?.rank || user?.position ? ` · ${[user?.rank, user?.position].filter(Boolean).join(' · ')}` : ''}. Chọn
            vai trò để cấp quyền sử dụng.
          </DialogDescription>
        </DialogHeader>
        <FormAlert message={error} />
        <RoleChecklist value={roleIds} onChange={setRoleIds} />
        <DialogFooter>
          <Button variant="outline" onClick={close} disabled={pending}>
            Huỷ
          </Button>
          <Button onClick={submit} disabled={pending}>
            {pending ? 'Đang duyệt…' : 'Duyệt và kích hoạt'}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

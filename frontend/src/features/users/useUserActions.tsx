import { useState } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'

import { ReasonDialog } from '@/components/common/ReasonDialog'

import { userKeys, usersApi, type UserAction, type UserItem, type WithTempPassword } from './api'
import { ApproveDialog } from './components/ApproveDialog'
import { TempPasswordDialog } from './components/TempPasswordDialog'

type Target = { action: UserAction; user: UserItem } | null

/**
 * Gom các thao tác trên 1 tài khoản (duyệt, từ chối, khoá, mở khoá, đặt lại mật khẩu, xoá) cùng hộp thoại xác nhận,
 * dùng chung cho trang danh sách và trang chi tiết.
 *   const { run, dialogs } = useUserActions({ onDeleted })
 *   run('lock', user)  ...  {dialogs}
 */
export function useUserActions(opts: { onDeleted?: () => void } = {}) {
  const qc = useQueryClient()
  const [target, setTarget] = useState<Target>(null)
  const [temp, setTemp] = useState<{ username: string; fullName: string; password: string; title: string } | null>(null)

  const refresh = () => qc.invalidateQueries({ queryKey: userKeys.all })
  const done = (msg: string) => {
    toast.success(msg)
    void refresh()
  }
  const showTemp = (r: WithTempPassword, title: string) =>
    setTemp({ username: r.user.username, fullName: r.user.full_name, password: r.temp_password, title })

  const u = target?.user
  const is = (a: UserAction) => target?.action === a
  const close = (o: boolean) => !o && setTarget(null)

  const dialogs = (
    <>
      <ApproveDialog
        user={is('approve') ? (u ?? null) : null}
        onClose={() => setTarget(null)}
        onApprove={async (ids) => {
          await usersApi.approve(u!.id, ids)
          done(`Đã duyệt tài khoản ${u!.username}`)
        }}
      />
      <ReasonDialog
        open={is('reject')}
        onOpenChange={close}
        title="Từ chối đăng ký"
        description={`Tài khoản ${u?.username} sẽ bị huỷ. Người này có thể đăng ký lại với cùng tên đăng nhập.`}
        confirmLabel="Từ chối"
        destructive
        onConfirm={async (reason) => {
          await usersApi.reject(u!.id, reason)
          done(`Đã từ chối đăng ký của ${u!.username}`)
        }}
      />
      <ReasonDialog
        open={is('lock')}
        onOpenChange={close}
        title="Khoá tài khoản"
        description={`${u?.full_name} sẽ bị đăng xuất khỏi mọi máy và không đăng nhập được cho tới khi mở khoá.`}
        confirmLabel="Khoá tài khoản"
        destructive
        onConfirm={async (reason) => {
          await usersApi.lock(u!.id, reason)
          done(`Đã khoá tài khoản ${u!.username}`)
        }}
      />
      <ReasonDialog
        open={is('unlock')}
        onOpenChange={close}
        title="Mở khoá tài khoản"
        description={`${u?.full_name} sẽ đăng nhập lại được.`}
        confirmLabel="Mở khoá"
        requireReason={false}
        onConfirm={async () => {
          await usersApi.unlock(u!.id)
          done(`Đã mở khoá tài khoản ${u!.username}`)
        }}
      />
      <ReasonDialog
        open={is('reset')}
        onOpenChange={close}
        title="Đặt lại mật khẩu"
        description={`Hệ thống sẽ cấp mật khẩu tạm mới cho ${u?.full_name}. Mật khẩu cũ hết hiệu lực và người dùng bị đăng xuất khỏi mọi máy.`}
        confirmLabel="Cấp mật khẩu tạm"
        requireReason={false}
        onConfirm={async () => {
          const r = await usersApi.resetPassword(u!.id)
          void refresh()
          showTemp(r, 'Đã đặt lại mật khẩu')
        }}
      />
      <ReasonDialog
        open={is('delete')}
        onOpenChange={close}
        title="Xoá tài khoản"
        description={`Tài khoản ${u?.username} được chuyển vào thùng rác (khôi phục được). Phiếu do người này lập vẫn giữ nguyên.`}
        confirmLabel="Xoá tài khoản"
        destructive
        onConfirm={async (reason) => {
          await usersApi.remove(u!.id, reason)
          done(`Đã xoá tài khoản ${u!.username}`)
          opts.onDeleted?.()
        }}
      />
      <TempPasswordDialog data={temp} onClose={() => setTemp(null)} />
    </>
  )

  return {
    run: (action: UserAction, user: UserItem) => setTarget({ action, user }),
    showTemp,
    dialogs,
  }
}

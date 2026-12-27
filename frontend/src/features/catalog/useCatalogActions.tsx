import { useState } from 'react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'

import { ReasonDialog } from '@/components/common/ReasonDialog'
import { errorMessage } from '@/lib/api'

import { catalogApi, type CatalogResource } from './api'

type Target = { id: number; name: string }

/**
 * Ẩn / hiện / xoá mềm 1 mục danh mục, dùng chung cho mọi trang danh mục.
 *   const { toggle, askDelete, dialogs } = useCatalogActions(RES.suppliers)
 */
export function useCatalogActions(res: CatalogResource) {
  const qc = useQueryClient()
  const [deleting, setDeleting] = useState<Target | null>(null)
  const refresh = () => qc.invalidateQueries({ queryKey: res.key })

  const toggleM = useMutation({
    mutationFn: (v: { id: number; active: boolean; name: string }) => catalogApi.setActive(res, v.id, v.active),
    onSuccess: (_, v) => {
      toast.success(v.active ? `Đã hiện lại ${v.name}` : `Đã ẩn ${v.name}`)
      void refresh()
    },
    onError: (e) => toast.error(errorMessage(e)),
  })

  const dialogs = (
    <ReasonDialog
      open={!!deleting}
      onOpenChange={(o) => !o && setDeleting(null)}
      title={`Xoá ${res.label}`}
      description={`"${deleting?.name}" sẽ được chuyển vào thùng rác (khôi phục được). Phiếu đã lập không bị ảnh hưởng.`}
      confirmLabel="Xoá"
      destructive
      onConfirm={async (reason) => {
        await catalogApi.remove(res, deleting!.id, reason)
        toast.success(`Đã xoá ${deleting!.name}`)
        void refresh()
      }}
    />
  )

  return {
    toggle: (id: number, name: string, active: boolean) => toggleM.mutate({ id, name, active }),
    askDelete: (id: number, name: string) => setDeleting({ id, name }),
    dialogs,
  }
}

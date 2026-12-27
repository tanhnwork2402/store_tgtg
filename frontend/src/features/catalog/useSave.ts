import { useMutation, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'

import { catalogApi, type CatalogResource } from './api'

/** Lưu (tạo mới nếu id rỗng, ngược lại sửa) 1 mục danh mục, rồi làm mới danh sách. */
export function useSave<T, In>(res: CatalogResource, opts: { onSaved?: (v: T) => void; onError?: (e: unknown) => void }) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, input }: { id?: number; input: In }) =>
      id ? catalogApi.update<T>(res, id, input) : catalogApi.create<T>(res, input),
    onSuccess: (v, { id }) => {
      toast.success(id ? 'Đã lưu thay đổi' : `Đã thêm ${res.label}`)
      void qc.invalidateQueries({ queryKey: res.key })
      opts.onSaved?.(v)
    },
    onError: opts.onError,
  })
}

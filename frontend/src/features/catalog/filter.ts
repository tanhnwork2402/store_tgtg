import { normalizeVi } from '@/components/layout/nav'

import type { ActiveFilter } from './components/ListToolbar'

/** Lọc danh sách danh mục (tải hết về máy) theo trạng thái + từ khoá không dấu trên các trường text. */
export function filterList<T extends { is_active: boolean }>(
  items: T[] | undefined,
  filter: ActiveFilter,
  query: string,
  fields: (item: T) => (string | null | undefined)[],
): T[] {
  const q = normalizeVi(query)
  return (items ?? []).filter(
    (it) =>
      (filter === 'all' || (filter === 'active') === it.is_active) &&
      (!q || normalizeVi(fields(it).filter(Boolean).join(' ')).includes(q)),
  )
}

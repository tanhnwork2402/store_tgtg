import { RES, useCatalog, type Location } from '../api'
import { ParentSelect } from './ParentSelect'

/** Chọn đơn vị (chi nhánh / trung tâm) đang dùng, dạng cây. Giữ đơn vị đang chọn dù đã ẩn. */
export function LocationSelect({
  id,
  value,
  onChange,
  noneLabel = '— Chưa chọn —',
}: {
  id?: string
  value: number | null
  onChange: (v: number | null) => void
  noneLabel?: string
}) {
  const list = useCatalog<Location>(RES.locations)
  const items = (list.data ?? []).filter((l) => l.is_active || l.id === value)
  return (
    <ParentSelect
      id={id}
      items={items}
      value={value}
      onChange={onChange}
      noneLabel={noneLabel}
      label={(l) => `${l.name} (${l.code})`}
    />
  )
}

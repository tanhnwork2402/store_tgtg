import { useState } from 'react'
import { zodResolver } from '@hookform/resolvers/zod'
import { Building2, CornerDownRight, Plus } from 'lucide-react'
import { Controller, useForm } from 'react-hook-form'
import { z } from 'zod'

import { FormDialog } from '@/components/common/FormDialog'
import { FormField } from '@/components/common/FormField'
import { PageHeader } from '@/components/common/PageHeader'
import { Button } from '@/components/ui/button'
import { DropdownMenuItem as DropdownItem } from '@/components/ui/dropdown-menu'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { PERM, useCan } from '@/features/auth/permissions'
import { applyServerErrors } from '@/lib/form'

import { flattenTree, LOCATION_TYPE_LABEL, RES, useCatalog, type Location, type LocationType } from '../api'
import { ActiveBadge } from '../components/ActiveBadge'
import { DataCard } from '../components/DataCard'
import { ListToolbar, type ActiveFilter } from '../components/ListToolbar'
import { ParentSelect } from '../components/ParentSelect'
import { RowMenu } from '../components/RowMenu'
import { filterList } from '../filter'
import { useCatalogActions } from '../useCatalogActions'
import { useSave } from '../useSave'

const schema = z.object({
  code: z
    .string()
    .transform((v) => v.trim().replace(/\s+/g, ' '))
    .pipe(z.string().min(1, 'Vui lòng nhập mã').max(20, 'Tối đa 20 ký tự')),
  name: z.string().trim().min(1, 'Vui lòng nhập tên').max(150, 'Tối đa 150 ký tự'),
  type: z.enum(['CENTER', 'BRANCH']),
  parent_id: z.number().nullable(),
  address: z.string().trim().max(255, 'Tối đa 255 ký tự'),
  phone: z
    .string()
    .trim()
    .refine((v) => v === '' || /^[0-9+ .-]{9,20}$/.test(v), 'Số điện thoại không hợp lệ'),
})
type Values = z.output<typeof schema>
type FormIn = z.input<typeof schema>

/** Địa điểm: trung tâm và chi nhánh (dạng cây). Mã nhập tự do, không trùng, sửa được (phiếu cũ giữ số phiếu cũ). */
export default function LocationsPage() {
  const can = useCan()(PERM.locationManage)
  const list = useCatalog<Location>(RES.locations)
  const { toggle, askDelete, dialogs } = useCatalogActions(RES.locations)
  const [filter, setFilter] = useState<ActiveFilter>('all')
  const [q, setQ] = useState('')
  const [editing, setEditing] = useState<Location | { parent?: Location } | null>(null)
  const searching = q.trim() !== '' || filter !== 'all'
  const rows = searching
    ? filterList(list.data, filter, q, (l) => [l.code, l.name, l.address]).map((l) => ({ ...l, depth: 0 }))
    : flattenTree(list.data ?? [])

  return (
    <>
      <PageHeader
        title="Chi nhánh / trung tâm"
        description="Đơn vị lập phiếu. Mã đơn vị dùng trong số phiếu (VD: TH-CN01-2026-000123), không được trùng; đổi mã chỉ áp dụng cho phiếu lập sau đó."
        actions={
          can && (
            <Button onClick={() => setEditing({})}>
              <Plus /> Thêm địa điểm
            </Button>
          )
        }
      />
      <DataCard
        toolbar={
          <ListToolbar filter={filter} onFilter={setFilter} query={q} onQuery={setQ} placeholder="Tìm mã, tên, địa chỉ…" />
        }
        loading={list.isPending}
        error={list.error}
        empty={rows.length === 0}
        emptyIcon={Building2}
        emptyTitle={searching ? 'Không tìm thấy địa điểm phù hợp' : 'Chưa có địa điểm'}
        emptyDescription={searching ? undefined : 'Thêm trung tâm trước, sau đó thêm các chi nhánh trực thuộc.'}
      >
        <Table>
          <TableHeader>
            <TableRow className="bg-muted/40 hover:bg-muted/40">
              <TableHead className="pl-4">Tên đơn vị</TableHead>
              <TableHead>Mã</TableHead>
              <TableHead>Loại</TableHead>
              <TableHead className="hidden lg:table-cell">Địa chỉ</TableHead>
              <TableHead className="hidden md:table-cell">Điện thoại</TableHead>
              <TableHead>Trạng thái</TableHead>
              <TableHead className="w-12" />
            </TableRow>
          </TableHeader>
          <TableBody>
            {rows.map((l) => (
              <TableRow key={l.id}>
                <TableCell className="pl-4">
                  <span className="flex items-center gap-1.5 font-medium" style={{ paddingLeft: l.depth * 20 }}>
                    {l.depth > 0 && <CornerDownRight className="size-3.5 text-muted-foreground" />}
                    {l.name}
                  </span>
                </TableCell>
                <TableCell className="font-mono text-sm">{l.code}</TableCell>
                <TableCell>
                  <span
                    className={
                      l.type === 'CENTER'
                        ? 'rounded-md bg-primary/10 px-1.5 py-0.5 text-xs font-medium text-primary'
                        : 'rounded-md bg-secondary px-1.5 py-0.5 text-xs font-medium'
                    }
                  >
                    {LOCATION_TYPE_LABEL[l.type]}
                  </span>
                </TableCell>
                <TableCell className="hidden max-w-xs truncate lg:table-cell">{l.address ?? '—'}</TableCell>
                <TableCell className="hidden tabular-nums md:table-cell">{l.phone ?? '—'}</TableCell>
                <TableCell>
                  <ActiveBadge active={l.is_active} />
                </TableCell>
                <TableCell className="pr-4 text-right">
                  {can && (
                    <RowMenu
                      active={l.is_active}
                      onEdit={() => setEditing(l)}
                      onToggle={() => toggle(l.id, l.name, !l.is_active)}
                      onDelete={() => askDelete(l.id, l.name)}
                      extra={<RowMenuAdd onSelect={() => setEditing({ parent: l })} />}
                    />
                  )}
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </DataCard>
      {editing && (
        <LocationDialog
          location={'id' in editing ? editing : undefined}
          parent={'id' in editing ? undefined : editing.parent}
          all={list.data ?? []}
          onClose={() => setEditing(null)}
        />
      )}
      {dialogs}
    </>
  )
}

function RowMenuAdd({ onSelect }: { onSelect: () => void }) {
  return (
    <DropdownItem onSelect={onSelect}>
      <Plus /> Thêm đơn vị trực thuộc
    </DropdownItem>
  )
}

function LocationDialog({
  location,
  parent,
  all,
  onClose,
}: {
  location?: Location
  parent?: Location
  all: Location[]
  onClose: () => void
}) {
  const [error, setError] = useState('')
  const form = useForm<FormIn, unknown, Values>({
    resolver: zodResolver(schema),
    defaultValues: {
      code: location?.code ?? '',
      name: location?.name ?? '',
      type: location?.type ?? (parent ? 'BRANCH' : 'CENTER'),
      parent_id: location?.parent_id ?? parent?.id ?? null,
      address: location?.address ?? '',
      phone: location?.phone ?? '',
    },
  })
  const { errors } = form.formState
  const save = useSave<Location, Values>(RES.locations, {
    onSaved: onClose,
    onError: (e) => setError(applyServerErrors(e, form.setError)),
  })
  return (
    <FormDialog
      open
      onOpenChange={(o) => !o && onClose()}
      title={location ? 'Sửa địa điểm' : 'Thêm địa điểm'}
      formId="location-form"
      pending={save.isPending}
      error={error}
    >
      <form
        id="location-form"
        noValidate
        className="grid gap-4 sm:grid-cols-3"
        onSubmit={form.handleSubmit((v) => {
          setError('')
          // Báo trùng ngay trên form (backend kiểm tra lại).
          const dup = all.some((l) => l.id !== location?.id && l.code.toLowerCase() === v.code.toLowerCase())
          if (dup) {
            form.setError('code', {
              message: 'Mã này đã được dùng cho đơn vị khác',
            })
            return
          }
          save.mutate({ id: location?.id, input: v })
        })}
      >
        <FormField
          id="code"
          label="Mã đơn vị"
          required
          error={errors.code?.message}
          hint={location ? 'Đổi mã chỉ áp dụng cho phiếu mới' : 'Dùng trong số phiếu, không trùng'}
        >
          <Input id="code" className="font-mono" autoFocus={!location} {...form.register('code')} />
        </FormField>
        <FormField id="name" label="Tên đơn vị" required error={errors.name?.message} className="sm:col-span-2">
          <Input id="name" {...form.register('name')} />
        </FormField>
        <FormField id="type" label="Loại" required error={errors.type?.message}>
          <Controller
            control={form.control}
            name="type"
            render={({ field }) => (
              <Select value={field.value} onValueChange={(v) => field.onChange(v as LocationType)}>
                <SelectTrigger id="type" className="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="CENTER">Trung tâm</SelectItem>
                  <SelectItem value="BRANCH">Chi nhánh</SelectItem>
                </SelectContent>
              </Select>
            )}
          />
        </FormField>
        <FormField id="parent_id" label="Trực thuộc" error={errors.parent_id?.message} className="sm:col-span-2">
          <Controller
            control={form.control}
            name="parent_id"
            render={({ field }) => (
              <ParentSelect
                id="parent_id"
                items={all}
                value={field.value}
                onChange={field.onChange}
                excludeId={location?.id}
                noneLabel="— Không (đơn vị cấp cao nhất) —"
                label={(l) => `${l.name} (${l.code})`}
              />
            )}
          />
        </FormField>
        <FormField id="address" label="Địa chỉ" error={errors.address?.message} className="sm:col-span-2">
          <Input id="address" {...form.register('address')} />
        </FormField>
        <FormField id="phone" label="Điện thoại" error={errors.phone?.message}>
          <Input id="phone" inputMode="tel" {...form.register('phone')} />
        </FormField>
      </form>
    </FormDialog>
  )
}

import { useState } from 'react'
import { zodResolver } from '@hookform/resolvers/zod'
import { Plus, Ruler } from 'lucide-react'
import { useForm, useWatch } from 'react-hook-form'
import { z } from 'zod'

import { FormDialog } from '@/components/common/FormDialog'
import { FormField } from '@/components/common/FormField'
import { PageHeader } from '@/components/common/PageHeader'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { PERM, useCan } from '@/features/auth/permissions'
import { applyServerErrors } from '@/lib/form'

import { formatQuantity, RES, useCatalog, type Unit } from '../api'
import { ActiveBadge } from '../components/ActiveBadge'
import { DataCard } from '../components/DataCard'
import { ListToolbar, type ActiveFilter } from '../components/ListToolbar'
import { RowMenu } from '../components/RowMenu'
import { filterList } from '../filter'
import { useCatalogActions } from '../useCatalogActions'
import { useSave } from '../useSave'

const schema = z
  .object({
    small_unit: z.string().trim().min(1, 'Vui lòng nhập đơn vị nhỏ').max(30, 'Tối đa 30 ký tự'),
    large_unit: z.string().trim().max(30, 'Tối đa 30 ký tự'),
    conversion_rate: z.coerce.number<string | number>().int('Nhập số nguyên'),
  })
  .refine((v) => !v.large_unit || (v.conversion_rate >= 2 && v.conversion_rate <= 100000), {
    path: ['conversion_rate'],
    message: 'Số lượng quy đổi từ 2 đến 100.000',
  })
type Values = z.output<typeof schema>
type FormIn = z.input<typeof schema>

/** Quy cách đơn vị: đơn vị nhỏ (tính giá, lưu số lượng) - đơn vị lớn - số lượng quy đổi. */
export default function UnitsPage() {
  const can = useCan()(PERM.productManage)
  const list = useCatalog<Unit>(RES.units)
  const { toggle, askDelete, dialogs } = useCatalogActions(RES.units)
  const [filter, setFilter] = useState<ActiveFilter>('all')
  const [q, setQ] = useState('')
  const [editing, setEditing] = useState<Unit | 'new' | null>(null)
  const rows = filterList(list.data, filter, q, (u) => [u.display_name, u.small_unit, u.large_unit])

  return (
    <>
      <PageHeader
        title="Quy cách đơn vị"
        description="Giá bán và số lượng luôn tính theo đơn vị nhỏ. Ví dụ Thùng 20 gói: bán 45 gói hiển thị là 2 thùng 5 gói."
        actions={
          can && (
            <Button onClick={() => setEditing('new')}>
              <Plus /> Thêm quy cách
            </Button>
          )
        }
      />
      <DataCard
        toolbar={<ListToolbar filter={filter} onFilter={setFilter} query={q} onQuery={setQ} />}
        loading={list.isPending}
        error={list.error}
        empty={rows.length === 0}
        emptyIcon={Ruler}
        emptyTitle="Không có quy cách nào"
      >
        <Table>
          <TableHeader>
            <TableRow className="bg-muted/40 hover:bg-muted/40">
              <TableHead className="pl-4">Quy cách</TableHead>
              <TableHead>Đơn vị nhỏ</TableHead>
              <TableHead>Đơn vị lớn</TableHead>
              <TableHead className="text-right">Quy đổi</TableHead>
              <TableHead className="text-right">Số mặt hàng</TableHead>
              <TableHead>Trạng thái</TableHead>
              <TableHead className="w-12" />
            </TableRow>
          </TableHeader>
          <TableBody>
            {rows.map((u) => (
              <TableRow key={u.id}>
                <TableCell className="pl-4 font-medium">{u.display_name}</TableCell>
                <TableCell>{u.small_unit}</TableCell>
                <TableCell>{u.large_unit ?? <span className="text-muted-foreground">—</span>}</TableCell>
                <TableCell className="text-right text-sm text-muted-foreground">
                  {u.large_unit ? `1 ${u.large_unit.toLowerCase()} = ${u.conversion_rate} ${u.small_unit.toLowerCase()}` : '—'}
                </TableCell>
                <TableCell className="text-right tabular-nums">{u.product_count}</TableCell>
                <TableCell>
                  <ActiveBadge active={u.is_active} />
                </TableCell>
                <TableCell className="pr-4 text-right">
                  {can && (
                    <RowMenu
                      active={u.is_active}
                      onEdit={() => setEditing(u)}
                      onToggle={() => toggle(u.id, u.display_name, !u.is_active)}
                      onDelete={() => askDelete(u.id, u.display_name)}
                    />
                  )}
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </DataCard>
      {editing && <UnitDialog unit={editing === 'new' ? undefined : editing} onClose={() => setEditing(null)} />}
      {dialogs}
    </>
  )
}

function UnitDialog({ unit, onClose }: { unit?: Unit; onClose: () => void }) {
  const [error, setError] = useState('')
  const form = useForm<FormIn, unknown, Values>({
    resolver: zodResolver(schema),
    defaultValues: {
      small_unit: unit?.small_unit ?? '',
      large_unit: unit?.large_unit ?? '',
      conversion_rate: unit?.conversion_rate && unit.conversion_rate > 1 ? unit.conversion_rate : 20,
    },
  })
  const { errors } = form.formState
  const [small, large, rate] = useWatch({ control: form.control, name: ['small_unit', 'large_unit', 'conversion_rate'] })
  const r = Number(rate)
  const save = useSave<Unit, Values>(RES.units, {
    onSaved: onClose,
    onError: (e) => setError(applyServerErrors(e, form.setError)),
  })
  const sample = r >= 2 ? r * 2 + Math.max(1, Math.floor(r / 4)) : 0

  return (
    <FormDialog
      open
      onOpenChange={(o) => !o && onClose()}
      title={unit ? 'Sửa quy cách' : 'Thêm quy cách'}
      formId="unit-form"
      pending={save.isPending}
      error={error}
      description={
        unit && unit.product_count > 0
          ? `Đang dùng cho ${unit.product_count} mặt hàng: chỉ sửa được tên đơn vị, không đổi được số lượng quy đổi.`
          : undefined
      }
    >
      <form
        id="unit-form"
        noValidate
        className="grid gap-4 sm:grid-cols-3"
        onSubmit={form.handleSubmit((v) => {
          setError('')
          save.mutate({ id: unit?.id, input: { ...v, conversion_rate: v.large_unit ? v.conversion_rate : 1 } })
        })}
      >
        <FormField id="small_unit" label="Đơn vị nhỏ" required error={errors.small_unit?.message} hint="VD: Gói, Hộp, Suất">
          <Input id="small_unit" autoFocus {...form.register('small_unit')} />
        </FormField>
        <FormField id="large_unit" label="Đơn vị lớn" error={errors.large_unit?.message} hint="Bỏ trống nếu chỉ bán lẻ">
          <Input id="large_unit" {...form.register('large_unit')} />
        </FormField>
        <FormField id="conversion_rate" label="Số lượng quy đổi" error={errors.conversion_rate?.message}>
          <Input id="conversion_rate" type="number" min={2} disabled={!large?.trim()} {...form.register('conversion_rate')} />
        </FormField>
        {small?.trim() && (
          <Alert className="sm:col-span-3">
            <Ruler />
            <AlertDescription>
              {large?.trim() && r >= 2 ? (
                <>
                  Tên hiển thị: <b>{`${large.trim()} ${r} ${small.trim().toLowerCase()}`}</b> · 1 {large.trim().toLowerCase()} ={' '}
                  {r} {small.trim().toLowerCase()} · Ví dụ {sample} {small.trim().toLowerCase()} ={' '}
                  <b>{formatQuantity(sample, small.trim(), large.trim(), r)}</b>
                </>
              ) : (
                <>
                  Tên hiển thị: <b>{small.trim()}</b> (chỉ có đơn vị nhỏ)
                </>
              )}
            </AlertDescription>
          </Alert>
        )}
      </form>
    </FormDialog>
  )
}

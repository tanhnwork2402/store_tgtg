import { useState } from 'react'
import { zodResolver } from '@hookform/resolvers/zod'
import { Plus, Store } from 'lucide-react'
import { useForm } from 'react-hook-form'
import { z } from 'zod'

import { FormDialog } from '@/components/common/FormDialog'
import { FormField } from '@/components/common/FormField'
import { PageHeader } from '@/components/common/PageHeader'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { Textarea } from '@/components/ui/textarea'
import { PERM, useCan } from '@/features/auth/permissions'
import { applyServerErrors } from '@/lib/form'

import { RES, useCatalog, type Supplier } from '../api'
import { ActiveBadge } from '../components/ActiveBadge'
import { DataCard } from '../components/DataCard'
import { ListToolbar, type ActiveFilter } from '../components/ListToolbar'
import { RowMenu } from '../components/RowMenu'
import { filterList } from '../filter'
import { useCatalogActions } from '../useCatalogActions'
import { useSave } from '../useSave'

const schema = z.object({
  code: z.string().trim().max(20, 'Tối đa 20 ký tự'),
  name: z.string().trim().min(1, 'Vui lòng nhập tên cửa hàng').max(200, 'Tối đa 200 ký tự'),
  address: z.string().trim().min(1, 'Vui lòng nhập địa chỉ').max(255, 'Tối đa 255 ký tự'),
  phone: z
    .string()
    .trim()
    .min(1, 'Vui lòng nhập số điện thoại')
    .refine((v) => v === '' || /^[0-9+ .-]{9,20}$/.test(v), 'Số điện thoại không hợp lệ'),
  note: z.string().trim().max(1000, 'Tối đa 1000 ký tự'),
  sort_order: z.coerce.number<string | number>().int('Nhập số nguyên').min(0, 'Không âm').max(99999, 'Tối đa 99999'),
})
type Values = z.output<typeof schema>
type FormIn = z.input<typeof schema>

/** Nhà cung cấp = nơi mua hàng (không quản lý nhập kho, tồn kho). */
export default function SuppliersPage() {
  const can = useCan()(PERM.supplierManage)
  const list = useCatalog<Supplier>(RES.suppliers)
  const { toggle, askDelete, dialogs } = useCatalogActions(RES.suppliers)
  const [filter, setFilter] = useState<ActiveFilter>('all')
  const [q, setQ] = useState('')
  const [editing, setEditing] = useState<Supplier | 'new' | null>(null)
  const rows = filterList(list.data, filter, q, (s) => [s.code, s.name, s.address, s.phone])

  return (
    <>
      <PageHeader
        title="Nhà cung cấp"
        description="Nơi mua hàng, dùng làm nơi mua mặc định của hàng hoá và in trên phiếu thực phẩm chín."
        actions={
          can && (
            <Button onClick={() => setEditing('new')}>
              <Plus /> Thêm nhà cung cấp
            </Button>
          )
        }
      />
      <DataCard
        toolbar={
          <ListToolbar filter={filter} onFilter={setFilter} query={q} onQuery={setQ} placeholder="Tìm tên, địa chỉ, SĐT…" />
        }
        loading={list.isPending}
        error={list.error}
        empty={rows.length === 0}
        emptyIcon={Store}
        emptyTitle={q ? 'Không tìm thấy nhà cung cấp phù hợp' : 'Chưa có nhà cung cấp'}
      >
        <Table>
          <TableHeader>
            <TableRow className="bg-muted/40 hover:bg-muted/40">
              <TableHead className="pl-4">Tên cửa hàng</TableHead>
              <TableHead className="hidden md:table-cell">Địa chỉ</TableHead>
              <TableHead>Điện thoại</TableHead>
              <TableHead className="text-right">Số mặt hàng</TableHead>
              <TableHead className="hidden text-right sm:table-cell">Thứ tự in</TableHead>
              <TableHead>Trạng thái</TableHead>
              <TableHead className="w-12" />
            </TableRow>
          </TableHeader>
          <TableBody>
            {rows.map((s) => (
              <TableRow key={s.id}>
                <TableCell className="pl-4">
                  <div className="font-medium">{s.name}</div>
                  {s.code && <div className="font-mono text-xs text-muted-foreground">{s.code}</div>}
                </TableCell>
                <TableCell className="hidden max-w-sm truncate md:table-cell">{s.address ?? '—'}</TableCell>
                <TableCell className="tabular-nums">{s.phone ?? '—'}</TableCell>
                <TableCell className="text-right tabular-nums">{s.product_count}</TableCell>
                <TableCell className="hidden text-right tabular-nums sm:table-cell">{s.sort_order}</TableCell>
                <TableCell>
                  <ActiveBadge active={s.is_active} />
                </TableCell>
                <TableCell className="pr-4 text-right">
                  {can && (
                    <RowMenu
                      active={s.is_active}
                      onEdit={() => setEditing(s)}
                      onToggle={() => toggle(s.id, s.name, !s.is_active)}
                      onDelete={() => askDelete(s.id, s.name)}
                    />
                  )}
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </DataCard>
      {editing && <SupplierDialog supplier={editing === 'new' ? undefined : editing} onClose={() => setEditing(null)} />}
      {dialogs}
    </>
  )
}

function SupplierDialog({ supplier, onClose }: { supplier?: Supplier; onClose: () => void }) {
  const [error, setError] = useState('')
  const form = useForm<FormIn, unknown, Values>({
    resolver: zodResolver(schema),
    defaultValues: {
      code: supplier?.code ?? '',
      name: supplier?.name ?? '',
      address: supplier?.address ?? '',
      phone: supplier?.phone ?? '',
      note: supplier?.note ?? '',
      sort_order: supplier?.sort_order ?? 0,
    },
  })
  const { errors } = form.formState
  const save = useSave<Supplier, Values>(RES.suppliers, {
    onSaved: onClose,
    onError: (e) => setError(applyServerErrors(e, form.setError)),
  })
  return (
    <FormDialog
      open
      onOpenChange={(o) => !o && onClose()}
      title={supplier ? 'Sửa nhà cung cấp' : 'Thêm nhà cung cấp'}
      formId="supplier-form"
      pending={save.isPending}
      error={error}
    >
      <form
        id="supplier-form"
        noValidate
        className="grid gap-4 sm:grid-cols-3"
        onSubmit={form.handleSubmit((v) => {
          setError('')
          save.mutate({ id: supplier?.id, input: v })
        })}
      >
        <FormField id="name" label="Tên cửa hàng" required error={errors.name?.message} className="sm:col-span-2">
          <Input id="name" autoFocus {...form.register('name')} />
        </FormField>
        <FormField id="code" label="Mã (tuỳ chọn)" error={errors.code?.message}>
          <Input id="code" className="font-mono uppercase" {...form.register('code')} />
        </FormField>
        <FormField id="address" label="Địa chỉ" required error={errors.address?.message} className="sm:col-span-2">
          <Input id="address" {...form.register('address')} />
        </FormField>
        <FormField id="phone" label="Điện thoại" required error={errors.phone?.message}>
          <Input id="phone" inputMode="tel" {...form.register('phone')} />
        </FormField>
        <FormField
          id="sort_order"
          label="Thứ tự in"
          hint="Thứ tự nhóm trên bảng kê hàng hoá (số nhỏ in trước)"
          error={errors.sort_order?.message}
        >
          <Input id="sort_order" type="number" min={0} {...form.register('sort_order')} />
        </FormField>
        <FormField id="note" label="Ghi chú" error={errors.note?.message} className="sm:col-span-2">
          <Textarea id="note" rows={2} {...form.register('note')} />
        </FormField>
      </form>
    </FormDialog>
  )
}

import { useState } from 'react'
import { zodResolver } from '@hookform/resolvers/zod'
import { CornerDownRight, FolderTree, Lock, Plus } from 'lucide-react'
import { Controller, useForm, useWatch } from 'react-hook-form'
import { z } from 'zod'

import { FormDialog } from '@/components/common/FormDialog'
import { FormField } from '@/components/common/FormField'
import { PageHeader } from '@/components/common/PageHeader'
import { Button } from '@/components/ui/button'
import { DropdownMenuItem } from '@/components/ui/dropdown-menu'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { PERM, useCan } from '@/features/auth/permissions'
import { applyServerErrors } from '@/lib/form'
import { cn } from '@/lib/utils'

import { flattenTree, ORDER_TYPE_LABEL, RES, useCatalog, type Category, type OrderType } from '../api'
import { ActiveBadge } from '../components/ActiveBadge'
import { DataCard } from '../components/DataCard'
import { ParentSelect } from '../components/ParentSelect'
import { RowMenu } from '../components/RowMenu'
import { useCatalogActions } from '../useCatalogActions'
import { useSave } from '../useSave'

const schema = z.object({
  name: z.string().trim().min(1, 'Vui lòng nhập tên loại hàng').max(100, 'Tối đa 100 ký tự'),
  parent_id: z.number().nullable(),
  order_type: z.enum(['GENERAL', 'COOKED_FOOD']),
  sort_order: z.coerce.number<string | number>().int('Nhập số nguyên').min(0).max(100000),
})
type Values = z.output<typeof schema>
type FormIn = z.input<typeof schema>

const TYPE_STYLE: Record<OrderType, string> = {
  GENERAL: 'bg-blue-50 text-blue-700',
  COOKED_FOOD: 'bg-amber-50 text-amber-700',
}

/** Loại hàng dạng cây. Hàng hoá chỉ gắn vào nhóm lá (không có nhóm con). Thống kê chia theo loại phiếu. */
export default function CategoriesPage() {
  const can = useCan()(PERM.productManage)
  const list = useCatalog<Category>(RES.categories)
  const { toggle, askDelete, dialogs } = useCatalogActions(RES.categories)
  const [editing, setEditing] = useState<Category | { parent?: Category } | null>(null)
  const rows = flattenTree(list.data ?? [])

  return (
    <>
      <PageHeader
        title="Loại hàng"
        description="Hàng tổng hợp (sinh hoạt + thực phẩm) và thực phẩm nấu chín. Có thể chia thêm nhóm con; hàng hoá gắn vào nhóm chi tiết nhất."
        actions={
          can && (
            <Button onClick={() => setEditing({})}>
              <Plus /> Thêm loại hàng
            </Button>
          )
        }
      />
      <DataCard
        loading={list.isPending}
        error={list.error}
        empty={rows.length === 0}
        emptyIcon={FolderTree}
        emptyTitle="Chưa có loại hàng"
      >
        <Table>
          <TableHeader>
            <TableRow className="bg-muted/40 hover:bg-muted/40">
              <TableHead className="pl-4">Tên loại hàng</TableHead>
              <TableHead>Loại phiếu</TableHead>
              <TableHead className="text-right">Số mặt hàng</TableHead>
              <TableHead className="text-right">Thứ tự</TableHead>
              <TableHead>Trạng thái</TableHead>
              <TableHead className="w-12" />
            </TableRow>
          </TableHeader>
          <TableBody>
            {rows.map((c) => (
              <TableRow key={c.id}>
                <TableCell className="pl-4">
                  <span
                    className={cn('flex items-center gap-1.5', c.depth === 0 ? 'font-semibold' : 'font-medium')}
                    style={{ paddingLeft: c.depth * 20 }}
                  >
                    {c.depth > 0 && <CornerDownRight className="size-3.5 text-muted-foreground" />}
                    {c.name}
                    {c.is_system && <Lock className="size-3 text-muted-foreground" aria-label="Nhóm mặc định" />}
                  </span>
                  <span
                    className="font-mono text-[11px] text-muted-foreground"
                    style={{ paddingLeft: c.depth * 20 + (c.depth ? 20 : 0) }}
                  >
                    {c.code}
                  </span>
                </TableCell>
                <TableCell>
                  <span className={cn('rounded-md px-1.5 py-0.5 text-xs font-medium', TYPE_STYLE[c.order_type])}>
                    {ORDER_TYPE_LABEL[c.order_type]}
                  </span>
                </TableCell>
                <TableCell className="text-right tabular-nums">
                  {c.is_leaf ? c.product_count : <span className="text-xs text-muted-foreground">nhóm cha</span>}
                </TableCell>
                <TableCell className="text-right tabular-nums">{c.sort_order}</TableCell>
                <TableCell>
                  <ActiveBadge active={c.is_active} />
                </TableCell>
                <TableCell className="pr-4 text-right">
                  {can && (
                    <RowMenu
                      active={c.is_active}
                      protectedRow={c.is_system}
                      onEdit={() => setEditing(c)}
                      onToggle={() => toggle(c.id, c.name, !c.is_active)}
                      onDelete={() => askDelete(c.id, c.name)}
                      extra={
                        c.product_count === 0 && (
                          <DropdownMenuItem onSelect={() => setEditing({ parent: c })}>
                            <Plus /> Thêm nhóm con
                          </DropdownMenuItem>
                        )
                      }
                    />
                  )}
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </DataCard>
      {editing && (
        <CategoryDialog
          category={'id' in editing ? editing : undefined}
          parent={'id' in editing ? undefined : editing.parent}
          all={list.data ?? []}
          onClose={() => setEditing(null)}
        />
      )}
      {dialogs}
    </>
  )
}

function CategoryDialog({
  category,
  parent,
  all,
  onClose,
}: {
  category?: Category
  parent?: Category
  all: Category[]
  onClose: () => void
}) {
  const [error, setError] = useState('')
  const form = useForm<FormIn, unknown, Values>({
    resolver: zodResolver(schema),
    defaultValues: {
      name: category?.name ?? '',
      parent_id: category ? category.parent_id : (parent?.id ?? null),
      order_type: category?.order_type ?? parent?.order_type ?? 'GENERAL',
      sort_order: category?.sort_order ?? 100,
    },
  })
  const { errors } = form.formState
  const parentId = useWatch({ control: form.control, name: 'parent_id' })
  const parentType = all.find((c) => c.id === parentId)?.order_type
  const save = useSave<Category, Values>(RES.categories, {
    onSaved: onClose,
    onError: (e) => setError(applyServerErrors(e, form.setError)),
  })
  return (
    <FormDialog
      open
      onOpenChange={(o) => !o && onClose()}
      title={category ? 'Sửa loại hàng' : 'Thêm loại hàng'}
      formId="category-form"
      pending={save.isPending}
      error={error}
      description={category?.is_system ? 'Nhóm mặc định: chỉ đổi được tên và thứ tự.' : undefined}
    >
      <form
        id="category-form"
        noValidate
        className="grid gap-4 sm:grid-cols-2"
        onSubmit={form.handleSubmit((v) => {
          setError('')
          save.mutate({ id: category?.id, input: v })
        })}
      >
        <FormField id="name" label="Tên loại hàng" required error={errors.name?.message} className="sm:col-span-2">
          <Input id="name" autoFocus {...form.register('name')} />
        </FormField>
        <FormField id="parent_id" label="Thuộc nhóm" error={errors.parent_id?.message} className="sm:col-span-2">
          <Controller
            control={form.control}
            name="parent_id"
            render={({ field }) => (
              <ParentSelect
                id="parent_id"
                items={all}
                value={field.value}
                onChange={field.onChange}
                excludeId={category?.id}
                disabled={category?.is_system}
                noneLabel="— Nhóm gốc —"
                // nhóm đang có hàng không nhận nhóm con; khi sửa chỉ được chuyển trong cùng loại phiếu
                isDisabled={(c) => c.product_count > 0 || (!!category && c.order_type !== category.order_type)}
              />
            )}
          />
        </FormField>
        <FormField
          id="order_type"
          label="Loại phiếu"
          error={errors.order_type?.message}
          hint={parentId ? 'Theo nhóm cha' : undefined}
        >
          <Controller
            control={form.control}
            name="order_type"
            render={({ field }) => (
              <Select
                value={parentType ?? field.value}
                onValueChange={(v) => field.onChange(v as OrderType)}
                disabled={!!parentId || !!category}
              >
                <SelectTrigger id="order_type" className="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="GENERAL">{ORDER_TYPE_LABEL.GENERAL}</SelectItem>
                  <SelectItem value="COOKED_FOOD">{ORDER_TYPE_LABEL.COOKED_FOOD}</SelectItem>
                </SelectContent>
              </Select>
            )}
          />
        </FormField>
        <FormField id="sort_order" label="Thứ tự hiển thị" error={errors.sort_order?.message}>
          <Input id="sort_order" type="number" min={0} {...form.register('sort_order')} />
        </FormField>
      </form>
    </FormDialog>
  )
}

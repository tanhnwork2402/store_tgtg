import { useState } from 'react'
import { zodResolver } from '@hookform/resolvers/zod'
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { BadgeDollarSign, History, Package, Plus } from 'lucide-react'
import { Controller, useForm, useWatch } from 'react-hook-form'
import { z } from 'zod'

import { FormDialog } from '@/components/common/FormDialog'
import { FormField } from '@/components/common/FormField'
import { MoneyInput } from '@/components/common/MoneyInput'
import { PageHeader } from '@/components/common/PageHeader'
import { Pagination } from '@/components/common/Pagination'
import { Button } from '@/components/ui/button'
import { DropdownMenuItem } from '@/components/ui/dropdown-menu'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { Textarea } from '@/components/ui/textarea'
import { PERM, useCan } from '@/features/auth/permissions'
import { applyServerErrors } from '@/lib/form'
import { useDebounce } from '@/lib/useDebounce'

import { catalogApi, formatMoney, RES, useCatalog, type Category, type Product, type Supplier, type Unit } from '../api'
import { ActiveBadge } from '../components/ActiveBadge'
import { CategorySelect } from '../components/CategorySelect'
import { DataCard } from '../components/DataCard'
import { ListToolbar, type ActiveFilter } from '../components/ListToolbar'
import { ChangePriceDialog, PriceHistoryDialog } from '../components/PriceDialogs'
import { QuickUnit } from '../components/QuickUnit'
import { RowMenu } from '../components/RowMenu'
import { useCatalogActions } from '../useCatalogActions'
import { useSave } from '../useSave'

const PAGE_SIZE = 20

const schema = z.object({
  code: z
    .string()
    .trim()
    .refine((v) => v === '' || /^[A-Za-z0-9._-]{1,30}$/.test(v), 'Tối đa 30 ký tự: chữ không dấu, số, . - _'),
  name: z.string().trim().min(1, 'Vui lòng nhập tên hàng').max(200, 'Tối đa 200 ký tự'),
  category_id: z
    .number({ error: 'Chọn loại hàng' })
    .nullable()
    .refine((v) => v !== null, 'Chọn loại hàng'),
  unit_id: z
    .number({ error: 'Chọn quy cách' })
    .nullable()
    .refine((v) => v !== null, 'Chọn quy cách'),
  unit_price: z.number().min(0),
  default_supplier_id: z.number().nullable(),
  description: z.string().trim().max(1000, 'Tối đa 1000 ký tự'),
  sort_order: z.coerce.number<string | number>().int('Nhập số nguyên').min(0, 'Không âm').max(99999, 'Tối đa 99999'),
})
type Values = z.output<typeof schema>
type FormIn = z.input<typeof schema>

type Dialog =
  { kind: 'edit'; product?: Product } | { kind: 'price'; product: Product } | { kind: 'history'; product: Product } | null

export default function ProductsPage() {
  const can = useCan()
  const canManage = can(PERM.productManage)
  const canPrice = can(PERM.productPriceUpdate)
  const [filter, setFilter] = useState<ActiveFilter>('all')
  const [q, setQ] = useState('')
  const [categoryId, setCategoryId] = useState<number | null>(null)
  const [page, setPage] = useState(1)
  const [dialog, setDialog] = useState<Dialog>(null)
  const query = useDebounce(q.trim(), 300)
  const categories = useCatalog<Category>(RES.categories)
  const { toggle, askDelete, dialogs } = useCatalogActions(RES.products)

  const params = {
    q: query,
    category_id: categoryId ?? undefined,
    active: filter === 'all' ? undefined : filter === 'active' ? 1 : 0,
    page,
    page_size: PAGE_SIZE,
  }
  const list = useQuery({
    queryKey: [...RES.products.key, 'list', params],
    queryFn: () => catalogApi.products(params),
    placeholderData: keepPreviousData,
  })
  const rows = list.data?.items ?? []

  return (
    <>
      <PageHeader
        title="Hàng hoá & giá bán"
        description="Giá chung toàn hệ thống, tính theo đơn vị nhỏ. Mọi lần đổi giá đều lưu lịch sử; phiếu đã lập giữ nguyên giá cũ."
        actions={
          canManage && (
            <Button onClick={() => setDialog({ kind: 'edit' })}>
              <Plus /> Thêm hàng hoá
            </Button>
          )
        }
      />
      <DataCard
        toolbar={
          <ListToolbar
            filter={filter}
            onFilter={(f) => {
              setFilter(f)
              setPage(1)
            }}
            query={q}
            onQuery={(v) => {
              setQ(v)
              setPage(1)
            }}
            placeholder="Tìm tên hàng (không dấu), mã hàng…"
          >
            <CategorySelect
              categories={categories.data ?? []}
              value={categoryId}
              onChange={(v) => {
                setCategoryId(v)
                setPage(1)
              }}
              allLabel="Tất cả loại hàng"
              className="w-56"
            />
          </ListToolbar>
        }
        loading={list.isPending}
        error={list.error}
        empty={rows.length === 0}
        emptyIcon={Package}
        emptyTitle={query || categoryId || filter !== 'all' ? 'Không tìm thấy hàng hoá phù hợp' : 'Chưa có hàng hoá'}
        emptyDescription={!query && !categoryId ? 'Tạo quy cách đơn vị và loại hàng trước, sau đó thêm hàng hoá.' : undefined}
        footer={
          list.data &&
          list.data.total > 0 && <Pagination page={page} pageSize={PAGE_SIZE} total={list.data.total} onPageChange={setPage} />
        }
      >
        <Table>
          <TableHeader>
            <TableRow className="bg-muted/40 hover:bg-muted/40">
              <TableHead className="pl-4">Hàng hoá</TableHead>
              <TableHead className="hidden md:table-cell">Loại hàng</TableHead>
              <TableHead>Quy cách</TableHead>
              <TableHead className="text-right">Giá bán</TableHead>
              <TableHead className="hidden lg:table-cell">Nơi mua</TableHead>
              <TableHead className="hidden text-right xl:table-cell">Thứ tự in</TableHead>
              <TableHead>Trạng thái</TableHead>
              <TableHead className="w-12" />
            </TableRow>
          </TableHeader>
          <TableBody>
            {rows.map((p) => (
              <TableRow key={p.id}>
                <TableCell className="pl-4">
                  <div className="font-medium">{p.name}</div>
                  <div className="font-mono text-xs text-muted-foreground">{p.code}</div>
                </TableCell>
                <TableCell className="hidden text-sm md:table-cell">{p.category_name}</TableCell>
                <TableCell className="text-sm">{p.unit_name}</TableCell>
                <TableCell className="text-right">
                  <div className="font-semibold tabular-nums">
                    {formatMoney(p.unit_price)}
                    <span className="font-normal text-muted-foreground"> / {p.small_unit.toLowerCase()}</span>
                  </div>
                  {p.large_unit && (
                    <div className="text-xs text-muted-foreground tabular-nums">
                      {formatMoney(p.unit_price * p.conversion_rate)} / {p.large_unit.toLowerCase()}
                    </div>
                  )}
                </TableCell>
                <TableCell className="hidden max-w-48 truncate text-sm lg:table-cell">{p.supplier_name ?? '—'}</TableCell>
                <TableCell className="hidden text-right tabular-nums xl:table-cell">{p.sort_order}</TableCell>
                <TableCell>
                  <ActiveBadge active={p.is_active} />
                </TableCell>
                <TableCell className="pr-4 text-right">
                  <RowMenu
                    active={p.is_active}
                    onEdit={canManage ? () => setDialog({ kind: 'edit', product: p }) : undefined}
                    onToggle={canManage ? () => toggle(p.id, p.name, !p.is_active) : undefined}
                    onDelete={canManage ? () => askDelete(p.id, p.name) : undefined}
                    extra={
                      <>
                        {canPrice && (
                          <DropdownMenuItem onSelect={() => setDialog({ kind: 'price', product: p })}>
                            <BadgeDollarSign /> Đổi giá
                          </DropdownMenuItem>
                        )}
                        <DropdownMenuItem onSelect={() => setDialog({ kind: 'history', product: p })}>
                          <History /> Lịch sử giá
                        </DropdownMenuItem>
                      </>
                    }
                  />
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </DataCard>

      {dialog?.kind === 'edit' && (
        <ProductDialog
          product={dialog.product}
          canPrice={canPrice}
          categories={categories.data ?? []}
          onClose={() => setDialog(null)}
        />
      )}
      {dialog?.kind === 'price' && <ChangePriceDialog product={dialog.product} onClose={() => setDialog(null)} />}
      {dialog?.kind === 'history' && <PriceHistoryDialog product={dialog.product} onClose={() => setDialog(null)} />}
      {dialogs}
    </>
  )
}

const NONE = '__none'

function ProductDialog({
  product,
  canPrice,
  categories,
  onClose,
}: {
  product?: Product
  canPrice: boolean
  categories: Category[]
  onClose: () => void
}) {
  const units = useCatalog<Unit>(RES.units)
  const suppliers = useCatalog<Supplier>(RES.suppliers)
  const [error, setError] = useState('')
  const [newUnit, setNewUnit] = useState(false)
  const form = useForm<FormIn, unknown, Values>({
    resolver: zodResolver(schema),
    defaultValues: {
      code: product?.code ?? '',
      name: product?.name ?? '',
      category_id: product?.category_id ?? null,
      unit_id: product?.unit_id ?? null,
      unit_price: product?.unit_price ?? 0,
      default_supplier_id: product?.default_supplier_id ?? null,
      description: product?.description ?? '',
      sort_order: product?.sort_order ?? 0,
    },
  })
  const { errors } = form.formState
  const save = useSave<Product, Values>(RES.products, {
    onSaved: onClose,
    onError: (e) => setError(applyServerErrors(e, form.setError)),
  })
  // Chỉ hiện mục đang dùng, nhưng giữ mục đang chọn (kể cả đã ẩn) để không mất giá trị khi sửa.
  const unitOptions = (units.data ?? []).filter((u) => u.is_active || u.id === product?.unit_id)
  const supplierOptions = (suppliers.data ?? []).filter((s) => s.is_active || s.id === product?.default_supplier_id)
  const unitId = useWatch({ control: form.control, name: 'unit_id' })
  const unit = (units.data ?? []).find((u) => u.id === unitId)
  const price = useWatch({ control: form.control, name: 'unit_price' })

  return (
    <FormDialog
      open
      onOpenChange={(o) => !o && onClose()}
      title={product ? 'Sửa hàng hoá' : 'Thêm hàng hoá'}
      formId="product-form"
      pending={save.isPending}
      error={error}
      className="sm:max-w-2xl"
      description={product ? 'Đổi giá dùng chức năng "Đổi giá" để lưu lịch sử. Phiếu đã lập không bị thay đổi.' : undefined}
    >
      <form
        id="product-form"
        noValidate
        className="grid gap-4 sm:grid-cols-3"
        onSubmit={form.handleSubmit((v) => {
          setError('')
          save.mutate({ id: product?.id, input: v })
        })}
      >
        <FormField id="name" label="Tên hàng" required error={errors.name?.message} className="sm:col-span-2">
          <Input id="name" autoFocus {...form.register('name')} />
        </FormField>
        <FormField
          id="code"
          label="Mã hàng"
          error={errors.code?.message}
          hint={product ? undefined : 'Bỏ trống để tự sinh (SP00001)'}
        >
          <Input id="code" className="font-mono" {...form.register('code')} />
        </FormField>
        <FormField id="category_id" label="Loại hàng" required error={errors.category_id?.message} className="sm:col-span-2">
          <Controller
            control={form.control}
            name="category_id"
            render={({ field }) => (
              <CategorySelect id="category_id" categories={categories} value={field.value} onChange={field.onChange} leafOnly />
            )}
          />
        </FormField>
        <FormField id="unit_id" label="Quy cách" required error={errors.unit_id?.message}>
          <div className="flex gap-1.5">
            <Controller
              control={form.control}
              name="unit_id"
              render={({ field }) => (
                <Select value={field.value ? String(field.value) : ''} onValueChange={(v) => field.onChange(Number(v))}>
                  <SelectTrigger id="unit_id" className="w-full min-w-0">
                    <SelectValue placeholder="Chọn quy cách" />
                  </SelectTrigger>
                  <SelectContent>
                    {unitOptions.map((u) => (
                      <SelectItem key={u.id} value={String(u.id)}>
                        {u.display_name}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              )}
            />
            <Button
              type="button"
              variant="outline"
              size="icon"
              className="shrink-0"
              aria-label="Tạo quy cách mới"
              title="Tạo quy cách mới"
              onClick={() => setNewUnit((v) => !v)}
            >
              <Plus />
            </Button>
          </div>
        </FormField>
        {newUnit && (
          <div className="sm:col-span-3">
            <QuickUnit
              units={units.data ?? []}
              onCancel={() => setNewUnit(false)}
              onDone={(u) => {
                form.setValue('unit_id', u.id, { shouldValidate: true })
                setNewUnit(false)
              }}
            />
          </div>
        )}
        {!product && (
          <FormField
            id="unit_price"
            label={`Giá bán${unit ? ` / ${unit.small_unit.toLowerCase()}` : ''}`}
            error={errors.unit_price?.message}
            hint={
              canPrice
                ? `Theo đơn vị nhỏ${unit?.large_unit && price ? ` · = ${formatMoney(price * unit.conversion_rate)} / ${unit.large_unit.toLowerCase()}` : ''}. Gõ tắt: 35k, 1tr2`
                : 'Bạn không có quyền đặt giá'
            }
          >
            <Controller
              control={form.control}
              name="unit_price"
              render={({ field }) => (
                <MoneyInput id="unit_price" value={field.value} onChange={field.onChange} disabled={!canPrice} />
              )}
            />
          </FormField>
        )}
        <FormField id="default_supplier_id" label="Nơi mua mặc định" className={product ? 'sm:col-span-3' : 'sm:col-span-2'}>
          <Controller
            control={form.control}
            name="default_supplier_id"
            render={({ field }) => (
              <Select
                value={field.value ? String(field.value) : NONE}
                onValueChange={(v) => field.onChange(v === NONE ? null : Number(v))}
              >
                <SelectTrigger id="default_supplier_id" className="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value={NONE}>— Không —</SelectItem>
                  {supplierOptions.map((s) => (
                    <SelectItem key={s.id} value={String(s.id)}>
                      {s.name}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            )}
          />
        </FormField>
        <FormField id="description" label="Mô tả" error={errors.description?.message} className="sm:col-span-2">
          <Textarea id="description" rows={2} {...form.register('description')} />
        </FormField>
        <FormField
          id="sort_order"
          label="Thứ tự in"
          hint="Thứ tự trên bảng kê, bảng giá (số nhỏ in trước; bằng nhau xếp theo tên)"
          error={errors.sort_order?.message}
        >
          <Input id="sort_order" type="number" min={0} {...form.register('sort_order')} />
        </FormField>
      </form>
    </FormDialog>
  )
}

import { useEffect, useRef, useState } from 'react'
import { zodResolver } from '@hookform/resolvers/zod'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  CheckCircle2,
  ClipboardList,
  Eye,
  Lock,
  PackagePlus,
  Printer,
  Save,
  SaveAll,
  Trash2,
  UserRound,
  Users,
} from 'lucide-react'
import { Controller, useFieldArray, useForm, useWatch, type FieldErrors } from 'react-hook-form'
import { Link, useNavigate, useParams } from 'react-router'
import { toast } from 'sonner'

import { EmptyState } from '@/components/common/EmptyState'
import { FormAlert } from '@/components/common/FormAlert'
import { FormField } from '@/components/common/FormField'
import { BackLink } from '@/components/common/BackLink'
import { PageHeader } from '@/components/common/PageHeader'
import { PageLoader } from '@/components/common/PageLoader'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { Textarea } from '@/components/ui/textarea'
import { useAuth } from '@/features/auth/useAuth'
import { formatMoney, formatQuantity, type Product } from '@/features/catalog/api'
import { LocationSelect } from '@/features/catalog/components/LocationSelect'
import { errorMessage } from '@/lib/api'
import { cn } from '@/lib/utils'

import { ORDER_TITLE, orderKeys, ordersApi, type Order, type OrderType } from '../api'
import { DocTypeSelect, GenderSelect, RelationshipSelect, Section, SupplierSelect } from '../components/FormParts'
import { ProductPicker } from '../components/ProductPicker'
import { QuantityInput } from '../components/QuantityInput'
import { DateInput, DateOrYearInput } from '../components/DateInput'
import { formatDate, moneyToWords, ordersListPath, todayISO } from '../helpers'
import { applyOrderErrors, emptyValues, orderSchema, orderToValues, valuesToInput, type OrderValues } from '../schema'

/** Lập phiếu mới (type) hoặc sửa phiếu (:id trên URL). */
export default function OrderFormPage({ type }: { type?: OrderType }) {
  const { id } = useParams()
  const orderId = id ? Number(id) : undefined
  const order = useQuery({
    queryKey: orderKeys.detail(orderId ?? 0),
    queryFn: () => ordersApi.get(orderId!),
    enabled: orderId !== undefined,
  })
  if (orderId === undefined) return <OrderForm type={type ?? 'GENERAL'} />
  if (order.isPending) return <PageLoader />
  if (order.error) return <p className="text-sm text-destructive">{errorMessage(order.error)}</p>
  if (!order.data.editable) {
    return (
      <Card className="items-center py-6">
        <EmptyState
          icon={Lock}
          title={`Phiếu ${order.data.order_no} không sửa được`}
          description={
            order.data.status === 'CANCELLED'
              ? 'Phiếu đã huỷ.'
              : 'Phiếu chỉ sửa được trong ngày lập. Muốn thay đổi, hãy huỷ phiếu (kèm lý do) rồi lập phiếu mới.'
          }
        />
        <Button asChild variant="outline">
          <Link to={`/orders/${order.data.id}`}>Xem phiếu</Link>
        </Button>
      </Card>
    )
  }
  return <OrderForm type={order.data.order_type} order={order.data} />
}

function OrderForm({ type, order }: { type: OrderType; order?: Order }) {
  const tpc = type === 'COOKED_FOOD'
  const editing = order !== undefined
  const navigate = useNavigate()
  const qc = useQueryClient()
  const { user } = useAuth()
  const [formError, setFormError] = useState('')
  // Sau khi lưu: 'view' xem phiếu, 'print' mở trang in, 'next' xoá trắng form để lập phiếu mới
  const afterSave = useRef<AfterSave>('view')
  const [lastSaved, setLastSaved] = useState<Order | null>(null)
  const pickerRef = useRef<HTMLInputElement>(null)

  const form = useForm<OrderValues>({
    resolver: zodResolver(orderSchema(type)),
    defaultValues: order ? orderToValues(order) : emptyValues(user?.location_id ?? null),
  })
  const { register, control, formState } = form
  const errors = formState.errors
  const items = useFieldArray({ control, name: 'items', keyName: 'key' })
  const watched = useWatch({ control, name: 'items' })
  const totalAmount = watched.reduce((s, it) => s + it.quantity * it.unit_price, 0)

  const save = useMutation({
    mutationFn: (v: OrderValues) =>
      order ? ordersApi.update(order.id, valuesToInput(v, type, order.version)) : ordersApi.create(valuesToInput(v, type)),
    onSuccess: (o) => {
      qc.setQueryData(orderKeys.detail(o.id), o)
      void qc.invalidateQueries({ queryKey: orderKeys.all })
      const next = afterSave.current
      toast.success(order ? `Đã lưu phiếu ${o.order_no}` : `Đã lập phiếu ${o.order_no}`, {
        description: savedSummary(o),
        duration: next === 'next' ? 8000 : 4000,
        action: next === 'next' ? { label: 'In phiếu', onClick: () => navigate(`/orders/${o.id}/print?auto=1`) } : undefined,
      })
      if (next !== 'next') {
        navigate(next === 'print' ? `/orders/${o.id}/print?auto=1` : `/orders/${o.id}`)
        return
      }
      // Lập tiếp: giữ đơn vị và ngày mua, xoá phần còn lại
      setLastSaved(o)
      form.reset({ ...emptyValues(o.location_id), order_date: o.order_date })
      window.scrollTo({ top: 0, behavior: 'smooth' })
      setTimeout(() => document.getElementById('sender.full_name')?.focus(), 0)
    },
    onError: (e) => setFormError(applyOrderErrors(e, form.setError)),
  })

  const submit = (then: AfterSave) => {
    afterSave.current = then
    setFormError('')
    void form.handleSubmit(
      (v) => save.mutate(v),
      (errs) => setFormError(firstError(errs)),
    )()
  }

  // Phím tắt: F2 tìm hàng, Ctrl+S lưu, Ctrl+Enter lưu và in, Ctrl+Shift+S lưu và lập tiếp (chỉ khi lập mới).
  const submitRef = useRef(submit)
  useEffect(() => {
    submitRef.current = submit
  })
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'F2') {
        e.preventDefault()
        pickerRef.current?.focus()
      } else if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 's') {
        e.preventDefault()
        submitRef.current(e.shiftKey && !editing ? 'next' : 'view')
      } else if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') {
        e.preventDefault()
        submitRef.current('print')
      }
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [editing])

  const addProduct = (p: Product) => {
    const idx = form.getValues('items').findIndex((it) => it.product_id === p.id && it.id === undefined)
    if (idx >= 0) {
      const q = form.getValues(`items.${idx}.quantity`)
      form.setValue(`items.${idx}.quantity`, q + 1, { shouldValidate: formState.isSubmitted })
      toast.info(`Đã tăng số lượng ${p.name}`)
      return
    }
    items.append({
      product_id: p.id,
      product_name: p.name,
      small_unit: p.small_unit,
      large_unit: p.large_unit,
      conversion_rate: p.conversion_rate,
      unit_price: p.unit_price,
      quantity: 1,
      supplier_id: p.default_supplier_id,
    })
    // focus đúng ô đang chứa số lượng mặc định (1 đơn vị nhỏ) để gõ đè luôn, không bị dư "1 gói"
    setTimeout(() => {
      const qid = `qty-${form.getValues('items').length - 1}`
      const el = document.getElementById(p.large_unit && p.conversion_rate > 1 ? `${qid}-small` : qid)
      el?.focus()
    }, 0)
  }

  const err = (e?: { message?: string }) => e?.message

  return (
    <form
      noValidate
      onSubmit={(e) => {
        e.preventDefault()
        submit('view')
      }}
      className="pb-2"
    >
      <BackLink to={order ? `/orders/${order.id}` : ordersListPath()}>{order ? 'Chi tiết phiếu' : 'Danh sách phiếu'}</BackLink>
      <PageHeader
        title={order ? `Sửa phiếu ${order.order_no}` : `Lập ${ORDER_TITLE[type].toLowerCase()}`}
        description={
          order
            ? `Lập lúc ${new Date(order.created_at).toLocaleString('vi-VN')} bởi ${order.created_by_name}. Chỉ sửa được trong ngày lập; mọi thay đổi đều lưu phiên bản.`
            : 'Số phiếu tự sinh khi lưu. Phím tắt: F2 tìm hàng · Enter ở ô số lượng quay lại tìm hàng · Ctrl+S lưu · Ctrl+Shift+S lưu và lập tiếp · Ctrl+Enter lưu và in.'
        }
      />
      {lastSaved && (
        <Alert className="mb-4 border-emerald-200 bg-emerald-50 text-emerald-900 dark:border-emerald-900 dark:bg-emerald-950/40 dark:text-emerald-100">
          <CheckCircle2 />
          <AlertTitle>Đã lập phiếu {lastSaved.order_no}</AlertTitle>
          <AlertDescription className="text-emerald-900/80 dark:text-emerald-100/80">
            <p>{savedSummary(lastSaved)}</p>
            <div className="mt-2 flex flex-wrap gap-2">
              <Button type="button" size="sm" variant="outline" asChild>
                <Link to={`/orders/${lastSaved.id}`}>
                  <Eye /> Xem phiếu
                </Link>
              </Button>
              <Button type="button" size="sm" variant="outline" asChild>
                <Link to={`/orders/${lastSaved.id}/print?auto=1`}>
                  <Printer /> In phiếu
                </Link>
              </Button>
            </div>
          </AlertDescription>
        </Alert>
      )}
      {formError && (
        <div className="mb-4">
          <FormAlert message={formError} />
        </div>
      )}

      <div className="grid gap-4 xl:grid-cols-3">
        <Section title="Thông tin phiếu" icon={ClipboardList}>
          <div className="grid gap-4">
            <FormField id="location_id" label="Đơn vị lập phiếu" required error={err(errors.location_id)}>
              {order ? (
                <Input id="location_id" readOnly value={`${order.location_name} (${order.location_code})`} className="bg-muted" />
              ) : (
                <Controller
                  control={control}
                  name="location_id"
                  render={({ field }) => <LocationSelect id="location_id" value={field.value} onChange={field.onChange} />}
                />
              )}
            </FormField>
            <FormField id="order_date" label="Ngày mua" required error={err(errors.order_date)}>
              <Controller
                control={control}
                name="order_date"
                render={({ field, fieldState }) => (
                  <DateInput
                    id="order_date"
                    value={field.value}
                    onChange={field.onChange}
                    invalid={fieldState.invalid}
                    max={todayISO()}
                  />
                )}
              />
            </FormField>
            <FormField id="note" label="Ghi chú" error={err(errors.note)}>
              <Textarea id="note" rows={2} {...register('note')} />
            </FormField>
            {order && (
              <FormField id="reason" label="Lý do sửa" hint="Ghi vào lịch sử phiên bản" error={err(errors.reason)}>
                <Input id="reason" {...register('reason')} />
              </FormField>
            )}
          </div>
        </Section>

        <Section title="Người gửi" icon={UserRound}>
          <div className="grid gap-4 sm:grid-cols-2">
            <FormField
              id="sender.full_name"
              label="Họ tên"
              required
              error={err(errors.sender?.full_name)}
              className="sm:col-span-2"
            >
              <Input id="sender.full_name" autoFocus={!order} {...register('sender.full_name')} />
            </FormField>
            <FormField id="sender.relationship_type_id" label="Quan hệ" required error={err(errors.sender?.relationship_type_id)}>
              <Controller
                control={control}
                name="sender.relationship_type_id"
                render={({ field, fieldState }) => (
                  <RelationshipSelect
                    id="sender.relationship_type_id"
                    value={field.value}
                    onChange={field.onChange}
                    invalid={fieldState.invalid}
                  />
                )}
              />
            </FormField>
            {tpc ? (
              <>
                <FormField
                  id="sender.birth"
                  label="Ngày sinh"
                  required
                  hint="VD 12/3/1975 hoặc chỉ năm 1975"
                  error={err(errors.sender?.birth)}
                >
                  <Controller
                    control={control}
                    name="sender.birth"
                    render={({ field, fieldState }) => (
                      <DateOrYearInput
                        id="sender.birth"
                        max={todayISO()}
                        value={field.value}
                        onChange={field.onChange}
                        onBlur={field.onBlur}
                        invalid={fieldState.invalid}
                      />
                    )}
                  />
                </FormField>
                <FormField id="sender.gender" label="Giới tính" required error={err(errors.sender?.gender)}>
                  <Controller
                    control={control}
                    name="sender.gender"
                    render={({ field, fieldState }) => (
                      <GenderSelect
                        id="sender.gender"
                        value={field.value}
                        onChange={field.onChange}
                        invalid={fieldState.invalid}
                      />
                    )}
                  />
                </FormField>
                <FormField id="sender.id_doc_type" label="Loại giấy tờ" required error={err(errors.sender?.id_doc_type)}>
                  <Controller
                    control={control}
                    name="sender.id_doc_type"
                    render={({ field }) => (
                      <DocTypeSelect id="sender.id_doc_type" value={field.value} onChange={field.onChange} />
                    )}
                  />
                </FormField>
                <FormField id="sender.id_number" label="Số giấy tờ" required error={err(errors.sender?.id_number)}>
                  <Input id="sender.id_number" inputMode="numeric" className="tabular-nums" {...register('sender.id_number')} />
                </FormField>
                <FormField
                  id="sender.id_issue"
                  label="Ngày cấp"
                  required
                  hint="VD 1/12/2021 hoặc chỉ năm 2021"
                  error={err(errors.sender?.id_issue)}
                >
                  <Controller
                    control={control}
                    name="sender.id_issue"
                    render={({ field, fieldState }) => (
                      <DateOrYearInput
                        id="sender.id_issue"
                        max={todayISO()}
                        value={field.value}
                        onChange={field.onChange}
                        onBlur={field.onBlur}
                        invalid={fieldState.invalid}
                      />
                    )}
                  />
                </FormField>
                <FormField
                  id="sender.id_issue_place"
                  label="Nơi cấp"
                  required
                  error={err(errors.sender?.id_issue_place)}
                  className="sm:col-span-2"
                >
                  <Input id="sender.id_issue_place" {...register('sender.id_issue_place')} />
                </FormField>
              </>
            ) : (
              <FormField id="sender.birth" label="Năm sinh" hint="Tuỳ chọn" error={err(errors.sender?.birth)}>
                <Input id="sender.birth" placeholder="VD 1975" {...register('sender.birth')} />
              </FormField>
            )}
            <FormField
              id="sender.permanent_address"
              label={tpc ? 'Nơi thường trú' : 'Địa chỉ'}
              required
              error={err(errors.sender?.permanent_address)}
              className="sm:col-span-2"
            >
              <Input id="sender.permanent_address" {...register('sender.permanent_address')} />
            </FormField>
          </div>
        </Section>

        <Section title="Người nhận (người TGTG)" icon={Users}>
          <div className="grid gap-4 sm:grid-cols-2">
            <FormField
              id="detainee.full_name"
              label="Họ tên"
              required
              error={err(errors.detainee?.full_name)}
              className="sm:col-span-2"
            >
              <Input id="detainee.full_name" {...register('detainee.full_name')} />
            </FormField>
            {tpc && (
              <FormField id="detainee.alias" label="Tên gọi khác" error={err(errors.detainee?.alias)} className="sm:col-span-2">
                <Input id="detainee.alias" {...register('detainee.alias')} />
              </FormField>
            )}
            <FormField
              id="detainee.birth"
              label={tpc ? 'Ngày sinh' : 'Năm sinh'}
              required
              hint="dd/mm/yyyy hoặc chỉ năm"
              error={err(errors.detainee?.birth)}
            >
              <Controller
                control={control}
                name="detainee.birth"
                render={({ field, fieldState }) => (
                  <DateOrYearInput
                    id="detainee.birth"
                    max={todayISO()}
                    value={field.value}
                    onChange={field.onChange}
                    onBlur={field.onBlur}
                    invalid={fieldState.invalid}
                  />
                )}
              />
            </FormField>
            {tpc ? (
              <FormField id="detainee.gender" label="Giới tính" required error={err(errors.detainee?.gender)}>
                <Controller
                  control={control}
                  name="detainee.gender"
                  render={({ field, fieldState }) => (
                    <GenderSelect
                      id="detainee.gender"
                      value={field.value}
                      onChange={field.onChange}
                      invalid={fieldState.invalid}
                    />
                  )}
                />
              </FormField>
            ) : (
              <FormField
                id="detainee.detention_no"
                label="Số giam"
                hint="Tuỳ chọn, để tra cứu"
                error={err(errors.detainee?.detention_no)}
              >
                <Input id="detainee.detention_no" {...register('detainee.detention_no')} />
              </FormField>
            )}
            {tpc && (
              <>
                <FormField
                  id="detainee.permanent_address"
                  label="Nơi thường trú"
                  required
                  error={err(errors.detainee?.permanent_address)}
                  className="sm:col-span-2"
                >
                  <Input id="detainee.permanent_address" {...register('detainee.permanent_address')} />
                </FormField>
                <FormField
                  id="detainee.offense"
                  label="Hành vi phạm tội"
                  error={err(errors.detainee?.offense)}
                  className="sm:col-span-2"
                >
                  <Input id="detainee.offense" {...register('detainee.offense')} />
                </FormField>
                <FormField id="detainee.detention_no" label="Số giam" error={err(errors.detainee?.detention_no)}>
                  <Input id="detainee.detention_no" {...register('detainee.detention_no')} />
                </FormField>
                <FormField id="detainee.cell_no" label="Buồng giam" error={err(errors.detainee?.cell_no)}>
                  <Input id="detainee.cell_no" {...register('detainee.cell_no')} />
                </FormField>
                <FormField id="detainee.zone" label="Khu giam" error={err(errors.detainee?.zone)}>
                  <Input id="detainee.zone" {...register('detainee.zone')} />
                </FormField>
              </>
            )}
          </div>
        </Section>
      </div>

      <Section
        title="Hàng hoá"
        icon={PackagePlus}
        className="mt-4"
        aside={<span className="text-xs text-muted-foreground">Giá tính theo đơn vị nhỏ</span>}
      >
        <ProductPicker ref={pickerRef} orderType={type} onPick={addProduct} />
        {errors.items?.message && <p className="mt-2 text-sm text-destructive">{errors.items.message}</p>}
        {items.fields.length > 0 && (
          <div className="mt-3 overflow-x-auto rounded-lg border">
            <Table>
              <TableHeader>
                <TableRow className="bg-muted/40 hover:bg-muted/40">
                  <TableHead className="w-10 text-center">#</TableHead>
                  <TableHead>Tên hàng</TableHead>
                  <TableHead>Số lượng</TableHead>
                  <TableHead className="text-right">Đơn giá</TableHead>
                  <TableHead className="text-right">Thành tiền</TableHead>
                  <TableHead>{tpc ? 'Nơi mua' : 'Nơi mua (tuỳ chọn)'}</TableHead>
                  <TableHead className="w-10" />
                </TableRow>
              </TableHeader>
              <TableBody>
                {items.fields.map((f, i) => {
                  const line = watched[i] ?? f
                  const rowErr = errors.items?.[i]
                  return (
                    <TableRow key={f.key}>
                      <TableCell className="text-center text-muted-foreground tabular-nums">{i + 1}</TableCell>
                      <TableCell>
                        <div className="font-medium">{f.product_name}</div>
                        <div className="text-xs text-muted-foreground">
                          {line.quantity > 0 && line.large_unit && line.quantity >= line.conversion_rate
                            ? `= ${formatQuantity(line.quantity, line.small_unit, line.large_unit, line.conversion_rate)} · `
                            : ''}
                          {line.large_unit
                            ? `1 ${line.large_unit.toLowerCase()} = ${line.conversion_rate} ${line.small_unit.toLowerCase()}`
                            : ''}
                        </div>
                        {rowErr?.product_id?.message && <p className="text-xs text-destructive">{rowErr.product_id.message}</p>}
                      </TableCell>
                      <TableCell
                        onKeyDown={(e) => {
                          if (e.key === 'Enter') {
                            e.preventDefault()
                            pickerRef.current?.focus()
                          }
                        }}
                      >
                        <Controller
                          control={control}
                          name={`items.${i}.quantity`}
                          render={({ field, fieldState }) => (
                            <QuantityInput
                              id={`qty-${i}`}
                              value={field.value}
                              onChange={field.onChange}
                              small={f.small_unit}
                              large={f.large_unit}
                              rate={f.conversion_rate}
                              invalid={fieldState.invalid}
                            />
                          )}
                        />
                        {rowErr?.quantity?.message && <p className="mt-1 text-xs text-destructive">{rowErr.quantity.message}</p>}
                      </TableCell>
                      <TableCell className="text-right whitespace-nowrap tabular-nums">
                        {formatMoney(f.unit_price)}
                        <div className="text-xs text-muted-foreground">/ {f.small_unit.toLowerCase()}</div>
                      </TableCell>
                      <TableCell className="text-right font-medium whitespace-nowrap tabular-nums">
                        {formatMoney(line.quantity * line.unit_price)}
                      </TableCell>
                      <TableCell>
                        <Controller
                          control={control}
                          name={`items.${i}.supplier_id`}
                          render={({ field, fieldState }) => (
                            <SupplierSelect
                              value={field.value}
                              onChange={field.onChange}
                              invalid={fieldState.invalid}
                              allowNone={!tpc}
                            />
                          )}
                        />
                        {rowErr?.supplier_id?.message && (
                          <p className="mt-1 text-xs text-destructive">{rowErr.supplier_id.message}</p>
                        )}
                      </TableCell>
                      <TableCell>
                        <Button
                          type="button"
                          variant="ghost"
                          size="icon"
                          className="size-8 text-muted-foreground hover:text-destructive"
                          aria-label={`Bỏ ${f.product_name}`}
                          onClick={() => items.remove(i)}
                        >
                          <Trash2 />
                        </Button>
                      </TableCell>
                    </TableRow>
                  )
                })}
              </TableBody>
            </Table>
          </div>
        )}
      </Section>

      {/* Thanh tổng tiền + nút lưu luôn nằm dưới đáy màn hình */}
      <Card className="sticky bottom-4 z-20 mt-4 flex-row flex-wrap items-center justify-between gap-3 px-4 py-3 shadow-lg">
        <div className="min-w-0">
          <div className="text-xs text-muted-foreground">
            {watched.length} mặt hàng · Ngày mua {formatDate(form.getValues('order_date'))}
          </div>
          <div className="flex flex-wrap items-baseline gap-x-2">
            <span className="text-xl font-semibold tabular-nums">{formatMoney(totalAmount)}</span>
            <span className={cn('truncate text-xs text-muted-foreground', totalAmount === 0 && 'hidden')}>
              ({moneyToWords(totalAmount)})
            </span>
          </div>
        </div>
        <div className="flex gap-2">
          <Button type="button" variant="outline" onClick={() => navigate(order ? `/orders/${order.id}` : ordersListPath())}>
            Huỷ bỏ
          </Button>
          <Button type="button" variant="outline" disabled={save.isPending} onClick={() => submit('print')}>
            <Printer /> Lưu và in
          </Button>
          {!editing && (
            <Button
              type="button"
              variant="outline"
              disabled={save.isPending}
              onClick={() => submit('next')}
              title="Lưu phiếu này rồi xoá trắng form để lập phiếu mới (Ctrl+Shift+S)"
            >
              <SaveAll /> Lưu và lập tiếp
            </Button>
          )}
          <Button type="submit" disabled={save.isPending}>
            <Save /> {save.isPending ? 'Đang lưu…' : 'Lưu phiếu'}
          </Button>
        </div>
      </Card>
    </form>
  )
}

type AfterSave = 'view' | 'print' | 'next'

/** Tóm tắt phiếu vừa lưu cho thông báo: người gửi, người nhận, số mặt hàng, tổng tiền. */
function savedSummary(o: Order): string {
  return [
    `Người gửi: ${o.sender.full_name}`,
    `Người nhận: ${o.detainee.full_name}`,
    `${o.items.length} mặt hàng`,
    `Tổng ${formatMoney(o.total_amount)} (${moneyToWords(o.total_amount)})`,
    `Ngày mua ${formatDate(o.order_date)}`,
  ].join(' · ')
}

/** Lỗi đầu tiên của form (hiện phía trên khi bấm lưu mà còn ô sai). */
function firstError(errs: FieldErrors<OrderValues>): string {
  const n = countErrors(errs)
  return n > 0 ? `Phiếu còn ${n} ô chưa hợp lệ, kiểm tra các ô báo đỏ.` : ''
}

function countErrors(e: unknown): number {
  if (!e || typeof e !== 'object') return 0
  if ('message' in e && typeof (e as { message: unknown }).message === 'string') return 1
  return Object.values(e as Record<string, unknown>).reduce<number>((s, v) => s + countErrors(v), 0)
}

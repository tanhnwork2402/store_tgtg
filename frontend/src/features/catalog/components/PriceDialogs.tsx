import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { ArrowRight } from 'lucide-react'
import { toast } from 'sonner'

import { FormDialog } from '@/components/common/FormDialog'
import { FormField } from '@/components/common/FormField'
import { MoneyInput } from '@/components/common/MoneyInput'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Skeleton } from '@/components/ui/skeleton'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { ApiError, errorMessage } from '@/lib/api'
import { formatDateTime } from '@/lib/format'

import { catalogApi, formatMoney, RES, type Product } from '../api'

/** Đổi giá bán (theo đơn vị nhỏ). Phiếu đã lập giữ giá cũ. */
export function ChangePriceDialog({ product, onClose }: { product: Product; onClose: () => void }) {
  const qc = useQueryClient()
  const [price, setPrice] = useState(product.unit_price)
  const [reason, setReason] = useState('')
  const [error, setError] = useState('')
  const [fieldError, setFieldError] = useState('')
  const m = useMutation({
    mutationFn: () => catalogApi.changePrice(product.id, price, reason),
    onSuccess: () => {
      toast.success(`Đã đổi giá ${product.name}`)
      void qc.invalidateQueries({ queryKey: RES.products.key })
      onClose()
    },
    onError: (e) => {
      if (e instanceof ApiError && e.fields.unit_price) setFieldError(e.fields.unit_price)
      else setError(errorMessage(e))
    },
  })
  const small = product.small_unit.toLowerCase()
  return (
    <FormDialog
      open
      onOpenChange={(o) => !o && onClose()}
      title="Đổi giá bán"
      description={
        <>
          <b className="text-foreground">{product.name}</b> · giá tính theo {small}. Phiếu đã lập không bị thay đổi.
        </>
      }
      formId="price-form"
      pending={m.isPending}
      error={error}
      submitLabel="Đổi giá"
      className="sm:max-w-md"
    >
      <form
        id="price-form"
        noValidate
        className="grid gap-4"
        onSubmit={(e) => {
          e.preventDefault()
          setError('')
          setFieldError('')
          m.mutate()
        }}
      >
        <div className="flex items-center gap-3 rounded-lg bg-muted/50 p-3 text-sm">
          <span className="text-muted-foreground">Giá hiện tại</span>
          <span className="font-semibold tabular-nums">{formatMoney(product.unit_price)}</span>
          <ArrowRight className="size-4 text-muted-foreground" />
          <span className="font-semibold text-primary tabular-nums">{formatMoney(price)}</span>
        </div>
        <FormField
          id="unit_price"
          label={`Giá mới / ${small}`}
          required
          error={fieldError}
          hint={
            product.large_unit
              ? `= ${formatMoney(price * product.conversion_rate)} / ${product.large_unit.toLowerCase()} (${product.conversion_rate} ${small})`
              : 'Gõ tắt: 35k = 35.000 · 1tr2 = 1.200.000 · 500đ = 500'
          }
        >
          <MoneyInput id="unit_price" value={price} onChange={setPrice} autoFocus />
        </FormField>
        <FormField id="reason" label="Lý do đổi giá">
          <Input
            id="reason"
            maxLength={255}
            value={reason}
            onChange={(e) => setReason(e.target.value)}
            placeholder="VD: Nhà cung cấp tăng giá"
          />
        </FormField>
      </form>
    </FormDialog>
  )
}

/** Lịch sử đổi giá của 1 mặt hàng. */
export function PriceHistoryDialog({ product, onClose }: { product: Product; onClose: () => void }) {
  const q = useQuery({
    queryKey: [...RES.products.key, 'price-history', product.id],
    queryFn: () => catalogApi.priceHistory(product.id),
  })
  return (
    <Dialog open onOpenChange={(o) => !o && onClose()}>
      <DialogContent className="sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle>Lịch sử giá</DialogTitle>
          <DialogDescription>
            {product.name} · giá theo {product.small_unit.toLowerCase()}
          </DialogDescription>
        </DialogHeader>
        {q.isPending ? (
          <Skeleton className="h-32" />
        ) : q.isError ? (
          <p className="text-sm text-destructive">{errorMessage(q.error)}</p>
        ) : (
          <div className="max-h-[60svh] overflow-y-auto rounded-lg border">
            <Table>
              <TableHeader>
                <TableRow className="bg-muted/40 hover:bg-muted/40">
                  <TableHead className="pl-4">Thời điểm</TableHead>
                  <TableHead className="text-right">Giá cũ</TableHead>
                  <TableHead className="text-right">Giá mới</TableHead>
                  <TableHead>Lý do</TableHead>
                  <TableHead>Người đổi</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {q.data.map((h) => (
                  <TableRow key={h.id}>
                    <TableCell className="pl-4 text-sm">{formatDateTime(h.changed_at)}</TableCell>
                    <TableCell className="text-right text-muted-foreground tabular-nums">{formatMoney(h.old_price)}</TableCell>
                    <TableCell className="text-right font-medium tabular-nums">{formatMoney(h.new_price)}</TableCell>
                    <TableCell className="max-w-48 text-sm whitespace-normal">{h.reason ?? '—'}</TableCell>
                    <TableCell className="text-sm">{h.changed_by_name ?? '—'}</TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </div>
        )}
      </DialogContent>
    </Dialog>
  )
}

import { useState } from 'react'
import { zodResolver } from '@hookform/resolvers/zod'
import { HeartHandshake, Plus } from 'lucide-react'
import { useForm } from 'react-hook-form'
import { z } from 'zod'

import { FormDialog } from '@/components/common/FormDialog'
import { FormField } from '@/components/common/FormField'
import { PageHeader } from '@/components/common/PageHeader'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { PERM, useCan } from '@/features/auth/permissions'
import { applyServerErrors } from '@/lib/form'

import { RES, useCatalog, type Relationship } from '../api'
import { ActiveBadge } from '../components/ActiveBadge'
import { DataCard } from '../components/DataCard'
import { ListToolbar, type ActiveFilter } from '../components/ListToolbar'
import { RowMenu } from '../components/RowMenu'
import { filterList } from '../filter'
import { useCatalogActions } from '../useCatalogActions'
import { useSave } from '../useSave'

const schema = z.object({
  name: z.string().trim().min(1, 'Vui lòng nhập tên quan hệ').max(50, 'Tối đa 50 ký tự'),
  sort_order: z.coerce.number<string | number>().int('Nhập số nguyên').min(0, 'Không âm').max(100000),
})
type Values = z.output<typeof schema>
type FormIn = z.input<typeof schema>

/** Danh mục quan hệ của người gửi với người TGTG (Bố, Mẹ, Vợ...). */
export default function RelationshipsPage() {
  const can = useCan()(PERM.relationshipManage)
  const list = useCatalog<Relationship>(RES.relationships)
  const { toggle, askDelete, dialogs } = useCatalogActions(RES.relationships)
  const [filter, setFilter] = useState<ActiveFilter>('all')
  const [q, setQ] = useState('')
  const [editing, setEditing] = useState<Relationship | 'new' | null>(null)
  const rows = filterList(list.data, filter, q, (r) => [r.name])

  return (
    <>
      <PageHeader
        title="Quan hệ với người TGTG"
        description="Danh sách chọn khi nhập người gửi trên phiếu. Thứ tự nhỏ hiện trước."
        actions={
          can && (
            <Button onClick={() => setEditing('new')}>
              <Plus /> Thêm quan hệ
            </Button>
          )
        }
      />
      <DataCard
        toolbar={<ListToolbar filter={filter} onFilter={setFilter} query={q} onQuery={setQ} />}
        loading={list.isPending}
        error={list.error}
        empty={rows.length === 0}
        emptyIcon={HeartHandshake}
        emptyTitle="Không có quan hệ nào"
      >
        <Table>
          <TableHeader>
            <TableRow className="bg-muted/40 hover:bg-muted/40">
              <TableHead className="pl-4">Tên quan hệ</TableHead>
              <TableHead className="text-right">Thứ tự</TableHead>
              <TableHead>Trạng thái</TableHead>
              <TableHead className="w-12" />
            </TableRow>
          </TableHeader>
          <TableBody>
            {rows.map((r) => (
              <TableRow key={r.id}>
                <TableCell className="pl-4 font-medium">{r.name}</TableCell>
                <TableCell className="text-right tabular-nums">{r.sort_order}</TableCell>
                <TableCell>
                  <ActiveBadge active={r.is_active} />
                </TableCell>
                <TableCell className="pr-4 text-right">
                  {can && (
                    <RowMenu
                      active={r.is_active}
                      onEdit={() => setEditing(r)}
                      onToggle={() => toggle(r.id, r.name, !r.is_active)}
                      onDelete={() => askDelete(r.id, r.name)}
                    />
                  )}
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </DataCard>
      {editing && <RelationshipDialog item={editing === 'new' ? undefined : editing} onClose={() => setEditing(null)} />}
      {dialogs}
    </>
  )
}

function RelationshipDialog({ item, onClose }: { item?: Relationship; onClose: () => void }) {
  const [error, setError] = useState('')
  const form = useForm<FormIn, unknown, Values>({
    resolver: zodResolver(schema),
    defaultValues: { name: item?.name ?? '', sort_order: item?.sort_order ?? 100 },
  })
  const { errors } = form.formState
  const save = useSave<Relationship, Values>(RES.relationships, {
    onSaved: onClose,
    onError: (e) => setError(applyServerErrors(e, form.setError)),
  })
  return (
    <FormDialog
      open
      onOpenChange={(o) => !o && onClose()}
      title={item ? 'Sửa quan hệ' : 'Thêm quan hệ'}
      formId="rel-form"
      pending={save.isPending}
      error={error}
      className="sm:max-w-sm"
    >
      <form
        id="rel-form"
        noValidate
        className="grid gap-4"
        onSubmit={form.handleSubmit((v) => {
          setError('')
          save.mutate({ id: item?.id, input: v })
        })}
      >
        <FormField id="name" label="Tên quan hệ" required error={errors.name?.message}>
          <Input id="name" autoFocus {...form.register('name')} />
        </FormField>
        <FormField id="sort_order" label="Thứ tự hiển thị" error={errors.sort_order?.message}>
          <Input id="sort_order" type="number" min={0} {...form.register('sort_order')} />
        </FormField>
      </form>
    </FormDialog>
  )
}

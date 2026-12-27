import { KeyRound, Plus, ShieldCheck, Users } from 'lucide-react'
import { Link } from 'react-router'

import { PageHeader } from '@/components/common/PageHeader'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { errorMessage } from '@/lib/api'
import { cn } from '@/lib/utils'

import { usePermissionList, useRoles } from '../api'

export default function RolesPage() {
  const roles = useRoles()
  const total = usePermissionList().data?.length

  return (
    <>
      <PageHeader
        title="Vai trò & quyền"
        description="Mỗi vai trò là một bộ quyền. Gán vai trò cho người dùng ở màn hình Người dùng."
        actions={
          <Button asChild>
            <Link to="/admin/roles/new">
              <Plus /> Thêm vai trò
            </Link>
          </Button>
        }
      />
      {roles.isError && <p className="text-sm text-destructive">{errorMessage(roles.error)}</p>}
      <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
        {roles.isPending && Array.from({ length: 3 }, (_, i) => <Skeleton key={i} className="h-40" />)}
        {roles.data?.map((r) => (
          <Link key={r.id} to={`/admin/roles/${r.id}`} className="group">
            <Card className={cn('h-full transition-shadow group-hover:shadow-md', !r.is_active && 'opacity-60')}>
              <CardContent className="grid gap-3">
                <div className="flex items-start justify-between gap-2">
                  <div className="flex items-center gap-3">
                    <div className="flex size-10 items-center justify-center rounded-lg bg-primary/10 text-primary">
                      <ShieldCheck className="size-5" />
                    </div>
                    <div>
                      <p className="font-semibold group-hover:text-primary">{r.name}</p>
                      <p className="font-mono text-xs text-muted-foreground">{r.code}</p>
                    </div>
                  </div>
                  <div className="flex gap-1">
                    {r.is_system && (
                      <span className="rounded-md bg-secondary px-1.5 py-0.5 text-[11px] font-medium">Mặc định</span>
                    )}
                    {!r.is_active && (
                      <span className="rounded-md bg-muted px-1.5 py-0.5 text-[11px] font-medium text-muted-foreground">
                        Ngừng dùng
                      </span>
                    )}
                  </div>
                </div>
                <p className="line-clamp-2 min-h-10 text-sm text-muted-foreground">{r.description || 'Không có mô tả'}</p>
                <div className="flex gap-4 border-t pt-3 text-sm text-muted-foreground">
                  <span className="flex items-center gap-1.5">
                    <Users className="size-4" /> {r.user_count} người dùng
                  </span>
                  <span className="flex items-center gap-1.5">
                    <KeyRound className="size-4" /> {r.permission_count}
                    {total ? `/${total}` : ''} quyền
                  </span>
                </div>
              </CardContent>
            </Card>
          </Link>
        ))}
      </div>
    </>
  )
}

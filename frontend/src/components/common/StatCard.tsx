import type { LucideIcon } from 'lucide-react'

import { Card, CardContent } from '@/components/ui/card'
import { TONES, type Tone } from '@/lib/tones'
import { cn } from '@/lib/utils'


/** Thẻ số liệu: nhãn, giá trị lớn, ghi chú nhỏ, icon màu. */
export function StatCard({
  label,
  value,
  note,
  icon: Icon,
  tone = 'blue',
}: {
  label: string
  value: string
  note?: string
  icon: LucideIcon
  tone?: Tone
}) {
  return (
    <Card className="gap-0 py-0">
      <CardContent className="flex items-start justify-between gap-4 p-5">
        <div className="min-w-0">
          <p className="text-sm text-muted-foreground">{label}</p>
          <p className="mt-2 text-2xl font-semibold tracking-tight tabular-nums">{value}</p>
          {note && <p className="mt-1 truncate text-xs text-muted-foreground">{note}</p>}
        </div>
        <div className={cn('flex size-10 shrink-0 items-center justify-center rounded-lg', TONES[tone])}>
          <Icon className="size-5" />
        </div>
      </CardContent>
    </Card>
  )
}


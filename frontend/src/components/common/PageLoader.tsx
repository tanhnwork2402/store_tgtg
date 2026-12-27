import { Loader2 } from 'lucide-react'

export function PageLoader({ label = 'Đang tải…' }: { label?: string }) {
  return (
    <div className="flex min-h-[50svh] items-center justify-center gap-2 text-sm text-muted-foreground">
      <Loader2 className="size-4 animate-spin" />
      {label}
    </div>
  )
}

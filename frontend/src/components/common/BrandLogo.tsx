import { BRAND } from '@/lib/brand'
import { cn } from '@/lib/utils'

/** Logo Công an nhân dân (ảnh nền trong suốt, giữ đúng tỉ lệ). */
export function BrandLogo({ className }: { className?: string }) {
  return <img src={BRAND.logoUrl} alt="Logo Công an nhân dân" className={cn('object-contain', className)} draggable={false} />
}

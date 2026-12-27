import { CheckCircle2 } from 'lucide-react'
import { Link, Outlet } from 'react-router'

import { BrandLogo } from '@/components/common/BrandLogo'
import { BRAND } from '@/lib/brand'

const FEATURES = [
  'Lập phiếu hàng tổng hợp và thực phẩm nấu chín',
  'Số phiếu tự động, lưu lịch sử mọi lần sửa',
  'Thống kê doanh thu theo tháng, quý, năm',
  'Hoạt động hoàn toàn offline trên máy nội bộ',
]

/** Khung trang chưa đăng nhập: bên trái giới thiệu đơn vị (màn hình lớn), bên phải là form. */
export function AuthLayout() {
  return (
    <div className="grid min-h-svh lg:grid-cols-[1.1fr_1fr]">
      <aside className="relative hidden overflow-hidden bg-sidebar p-10 text-sidebar-foreground lg:flex lg:flex-col">
        {/* Hoạ tiết trang trí */}
        <div className="pointer-events-none absolute -top-32 -right-32 size-96 rounded-full bg-sidebar-primary/20 blur-3xl" />
        <div className="pointer-events-none absolute -bottom-40 -left-20 size-96 rounded-full bg-amber-400/10 blur-3xl" />

        <div className="relative my-auto flex max-w-lg flex-col">
          <BrandLogo className="h-32 w-auto self-start drop-shadow-lg" />
          <p className="mt-6 text-sm font-medium tracking-[0.2em] text-amber-300 uppercase">{BRAND.parentUnit}</p>
          <p className="mt-1 text-2xl font-bold tracking-wide text-white uppercase">{BRAND.unitName}</p>
          <div className="my-6 h-px w-16 bg-amber-300/60" />
          <h2 className="text-3xl leading-tight font-semibold text-white">Hệ thống bán hàng cho người tạm giam, tạm giữ</h2>
          <p className="mt-4 text-sidebar-foreground/80">
            Quản lý phiếu bán, hàng hoá và báo cáo doanh thu tập trung cho các trung tâm và chi nhánh.
          </p>
          <ul className="mt-8 grid gap-3">
            {FEATURES.map((f) => (
              <li key={f} className="flex items-center gap-3 text-sm">
                <CheckCircle2 className="size-4 shrink-0 text-sidebar-primary" />
                {f}
              </li>
            ))}
          </ul>
        </div>

        <p className="relative text-xs text-sidebar-foreground/50">Chỉ dành cho cán bộ, chiến sĩ được cấp tài khoản.</p>
      </aside>

      <main className="flex flex-col items-center justify-center bg-muted/40 px-4 py-10">
        <div className="mb-6 flex flex-col items-center gap-2 text-center lg:hidden">
          <BrandLogo className="h-20 w-auto" />
          <p className="text-xs font-medium tracking-wider text-muted-foreground uppercase">{BRAND.parentUnit}</p>
          <p className="font-bold uppercase">{BRAND.unitName}</p>
        </div>
        <div className="w-full max-w-md">
          <Outlet />
        </div>
        <Link to="/status" className="mt-6 text-xs text-muted-foreground hover:text-foreground hover:underline">
          Kiểm tra kết nối hệ thống
        </Link>
      </main>
    </div>
  )
}

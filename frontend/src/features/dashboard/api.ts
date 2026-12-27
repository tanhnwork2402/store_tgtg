import { api, queryString } from '@/lib/api'

export type DashTotals = {
  revenue: number
  orders: number
  general_revenue: number
  general_orders: number
  cooked_revenue: number
  cooked_orders: number
  avg_order: number
  cancelled: number
  detainees: number
  products_sold: number
}
export type DashPoint = { key: string; label: string; general_revenue: number; cooked_revenue: number; orders: number }
export type DashCategory = { id: number; name: string; group_id: number; group: string; revenue: number; qty: number }
export type DashProduct = {
  id: number
  name: string
  category: string
  unit: string
  qty: number
  qty_text: string
  revenue: number
  orders: number
}
export type DashNamed = { id: number; name: string; type?: string; orders: number; revenue: number }
export type Dashboard = {
  from: string
  to: string
  prev_from: string
  prev_to: string
  granularity: 'day' | 'month'
  totals: DashTotals
  previous: DashTotals
  trend: DashPoint[]
  categories: DashCategory[]
  top_by_qty: DashProduct[]
  top_by_revenue: DashProduct[]
  locations: DashNamed[]
  suppliers: DashNamed[]
  weekdays: DashNamed[]
  unsold: { count: number; names: string[] }
}
export type DashFilter = { from: string; to: string; location_id: number | null; type: 'ALL' | 'TH' | 'TPC' }

export const dashboardKeys = { stats: (f: DashFilter) => ['dashboard', f] as const }

export const dashboardApi = {
  stats: (f: DashFilter) =>
    api.get<Dashboard>(
      '/dashboard' +
        queryString({
          from: f.from,
          to: f.to,
          location_id: f.location_id ?? undefined,
          type: f.type === 'ALL' ? undefined : f.type,
        }),
    ),
}

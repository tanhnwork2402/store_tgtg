import { api, queryString, type Paged } from '@/lib/api'

export type HealthResponse = {
  status: 'ok' | 'error'
  app_version: string
  server_time: string
  database: {
    connected: boolean
    name?: string
    user?: string
    server_version?: string
    migration_version: number
    error?: string
  }
}

/**
 * /api/health trả 503 KÈM dữ liệu khi mất kết nối CSDL, nên không dùng api.get (vốn ném lỗi với mọi mã != 2xx).
 */
export async function fetchHealth(signal?: AbortSignal): Promise<HealthResponse> {
  let res: Response
  try {
    res = await fetch('/api/health', { signal, headers: { Accept: 'application/json' } })
  } catch (e) {
    if ((e as Error).name === 'AbortError') throw e
    throw new Error('Không kết nối được máy chủ ứng dụng')
  }
  const body = (await res.json().catch(() => null)) as HealthResponse | null
  if (!body) throw new Error(`Lỗi máy chủ (${res.status})`)
  return body
}

// ---------------------------------------------------------------- Quản trị hệ thống (giai đoạn 7)

/** Cấu hình chính sách đăng nhập (khớp backend internal/system/settings.go). */
export type SystemSettings = {
  password_min_length: number
  max_failed_logins: number
  lockout_minutes: number
  session_idle_minutes: number
  session_max_hours: number
}

export type AuditItem = {
  id: number
  occurred_at: string
  user_id: number | null
  username: string | null
  full_name: string | null
  action: string
  entity_type: string | null
  entity_id: number | null
  entity_label: string | null
  trash_state: 'deleted' | 'restored' | null
  changed_fields: string[]
  description: string | null
  ip_address: string | null
}

export type AuditDetail = AuditItem & {
  user_agent: string | null
  old_data: Record<string, unknown> | null
  new_data: Record<string, unknown> | null
}

export type AuditFilter = {
  from?: string
  to?: string
  user_id?: number
  action?: string
  entity_type?: string
  entity_id?: number
  q?: string
  page?: number
  page_size?: number
}

export type AuditOptions = { actions: string[]; entity_types: string[] }

export type TrashItem = {
  kind: string
  kind_label: string
  id: number
  name: string
  code: string | null
  deleted_at: string
  deleted_by: number | null
  deleted_by_name: string | null
  delete_reason: string | null
}

export type TrashKind = { key: string; label: string; count: number }
export type TrashFilter = { kind?: string; q?: string; page?: number; page_size?: number }

export const systemApi = {
  settings: () => api.get<SystemSettings>('/system/settings'),
  saveSettings: (s: SystemSettings) => api.put<SystemSettings>('/system/settings', s),
  auditLogs: (f: AuditFilter) => api.get<Paged<AuditItem>>(`/system/audit-logs${queryString(f)}`),
  auditLog: (id: number) => api.get<AuditDetail>(`/system/audit-logs/${id}`),
  auditOptions: () => api.get<AuditOptions>('/system/audit-logs/options'),
  trash: (f: TrashFilter) => api.get<Paged<TrashItem>>(`/system/trash${queryString(f)}`),
  trashSummary: () => api.get<{ items: TrashKind[] }>('/system/trash/summary'),
  restore: (kind: string, id: number) => api.post<void>(`/system/trash/${kind}/${id}/restore`),
}

export const systemKeys = {
  settings: ['system', 'settings'] as const,
  audit: ['system', 'audit'] as const,
  auditList: (f: AuditFilter) => ['system', 'audit', 'list', f] as const,
  auditDetail: (id: number) => ['system', 'audit', 'detail', id] as const,
  auditOptions: ['system', 'audit', 'options'] as const,
  trash: ['system', 'trash'] as const,
  trashList: (f: TrashFilter) => ['system', 'trash', 'list', f] as const,
  trashSummary: ['system', 'trash', 'summary'] as const,
}

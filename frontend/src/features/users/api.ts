import { api, queryString, type Paged } from '@/lib/api'

export type UserStatus = 'PENDING' | 'ACTIVE' | 'LOCKED' | 'DISABLED'

export type RoleRef = { id: number; code: string; name: string }

export type UserItem = {
  id: number
  username: string
  full_name: string
  rank: string | null
  position: string | null
  phone: string | null
  location_id: number | null
  status: UserStatus
  is_system: boolean
  must_change_password: boolean
  locked_until: string | null
  last_login_at: string | null
  created_at: string
  roles: RoleRef[]
}

export type OverrideEffect = 'ALLOW' | 'DENY'
export type Override = { permission_id: number; code: string; effect: OverrideEffect; reason: string | null }

export type UserDetail = UserItem & {
  approved_at: string | null
  password_changed_at: string | null
  overrides: Override[]
  role_permissions: string[]
  permissions: string[]
  pending_reset: boolean
}

export type LoginRow = {
  id: number
  success: boolean
  failure_reason: string | null
  ip_address: string | null
  user_agent: string | null
  created_at: string
}

export type ResetStatus = 'PENDING' | 'DONE' | 'REJECTED'
export type ResetRow = {
  id: number
  user_id: number
  username: string
  full_name: string
  user_status: UserStatus
  request_note: string | null
  status: ResetStatus
  handled_by_name: string | null
  handled_at: string | null
  handle_note: string | null
  created_at: string
}

export type PendingCounts = { pending_users: number; pending_resets: number }
export type WithTempPassword = { user: UserDetail; temp_password: string }

export type ProfileInput = { full_name: string; rank: string; position: string; phone: string; location_id: number | null }
export type CreateUserInput = ProfileInput & { username: string; role_ids: number[] }
export type OverrideInput = { permission_id: number; effect: OverrideEffect; reason?: string }

export type ListParams = { q?: string; status?: string; page?: number; page_size?: number }

export const usersApi = {
  list: (p: ListParams) => api.get<Paged<UserItem>>(`/users${queryString(p)}`),
  get: (id: number) => api.get<UserDetail>(`/users/${id}`),
  create: (input: CreateUserInput) => api.post<WithTempPassword>('/users', input),
  updateProfile: (id: number, input: ProfileInput) => api.put<UserDetail>(`/users/${id}`, input),
  setRoles: (id: number, role_ids: number[]) => api.put<UserDetail>(`/users/${id}/roles`, { role_ids }),
  setOverrides: (id: number, overrides: OverrideInput[]) =>
    api.put<UserDetail>(`/users/${id}/permissions`, { overrides }),
  approve: (id: number, role_ids: number[]) => api.post<UserDetail>(`/users/${id}/approve`, { role_ids }),
  reject: (id: number, reason: string) => api.post<void>(`/users/${id}/reject`, { reason }),
  lock: (id: number, reason: string) => api.post<UserDetail>(`/users/${id}/lock`, { reason }),
  unlock: (id: number) => api.post<UserDetail>(`/users/${id}/unlock`),
  resetPassword: (id: number) => api.post<WithTempPassword>(`/users/${id}/reset-password`),
  remove: (id: number, reason: string) => api.post<void>(`/users/${id}/delete`, { reason }),
  loginHistory: (id: number, page: number) =>
    api.get<Paged<LoginRow>>(`/users/${id}/login-history${queryString({ page, page_size: 10 })}`),
  pendingCounts: () => api.get<PendingCounts>('/users/pending-counts'),
  resets: (status: string, page: number) => api.get<Paged<ResetRow>>(`/password-resets${queryString({ status, page })}`),
  rejectReset: (id: number, reason: string) => api.post<void>(`/password-resets/${id}/reject`, { reason }),
}

export const userKeys = {
  all: ['users'] as const,
  list: (p: ListParams) => ['users', 'list', p] as const,
  detail: (id: number) => ['users', 'detail', id] as const,
  loginHistory: (id: number, page: number) => ['users', 'login-history', id, page] as const,
  pendingCounts: ['users', 'pending-counts'] as const,
  resets: (status: string, page: number) => ['users', 'resets', status, page] as const,
}

/** Đang bị khoá tạm do nhập sai mật khẩu nhiều lần? */
export function isTempLocked(u: Pick<UserItem, 'locked_until'>, now = Date.now()): boolean {
  return !!u.locked_until && new Date(u.locked_until).getTime() > now
}

export const FAILURE_REASONS: Record<string, string> = {
  WRONG_PASSWORD: 'Sai mật khẩu',
  LOCKED: 'Đang bị khoá tạm',
  PENDING: 'Chưa được duyệt',
  DISABLED: 'Tài khoản bị khoá',
  UNKNOWN_USER: 'Sai tên đăng nhập',
}

/** Quyền cuối của 1 quyền: DENY thắng, rồi ALLOW, rồi theo vai trò (khớp rbac.Effective ở backend). */
export function effective(fromRole: boolean, o: OverrideEffect | undefined): boolean {
  if (o === 'DENY') return false
  if (o === 'ALLOW') return true
  return fromRole
}

export type UserAction = 'approve' | 'reject' | 'lock' | 'unlock' | 'reset' | 'delete'

/** Các thao tác được phép trên tài khoản, theo trạng thái. Admin gốc và chính mình: không có (backend cũng chặn). */
export function allowedActions(u: UserItem, selfId?: number, now = Date.now()): UserAction[] {
  if (u.is_system || u.id === selfId) return []
  switch (u.status) {
    case 'PENDING':
      return ['approve', 'reject']
    case 'LOCKED':
      return ['unlock', 'reset', 'delete']
    case 'ACTIVE':
      return isTempLocked(u, now) ? ['unlock', 'reset', 'lock', 'delete'] : ['reset', 'lock', 'delete']
    default:
      return ['delete']
  }
}

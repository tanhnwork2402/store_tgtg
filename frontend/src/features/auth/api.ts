import { api } from '@/lib/api'

export type User = {
  id: number
  username: string
  full_name: string
  rank: string | null
  position: string | null
  phone: string | null
  status: 'PENDING' | 'ACTIVE' | 'LOCKED' | 'DISABLED'
  is_system: boolean
  must_change_password: boolean
  /** Đơn vị (chi nhánh / trung tâm) của người dùng: mặc định khi lập phiếu. */
  location_id?: number | null
}

/** Người dùng đang đăng nhập = thông tin tài khoản + quyền cuối (vai trò + cho phép - từ chối). */
export type CurrentUser = User & { permissions: string[] }

/** Phản hồi chung của /me, /login, /change-password. */
export type SessionResponse = { user: User; permissions: string[]; expires_at?: string }

export const toCurrentUser = (r: SessionResponse): CurrentUser => ({ ...r.user, permissions: r.permissions ?? [] })

export type AuthPolicy = { password_min_length: number; session_idle_minutes: number }

export type RegisterInput = {
  username: string
  password: string
  full_name: string
  rank: string
  position: string
  phone: string
}

export const authApi = {
  me: (signal?: AbortSignal) => api.get<SessionResponse>('/auth/me', signal),
  policy: () => api.get<AuthPolicy>('/auth/policy'),
  login: (username: string, password: string) =>
    api.post<SessionResponse>('/auth/login', { username, password }),
  logout: () => api.post<void>('/auth/logout'),
  register: (input: RegisterInput) => api.post<{ user: User; message: string }>('/auth/register', input),
  forgotPassword: (username: string, note: string) =>
    api.post<{ message: string }>('/auth/forgot-password', { username, note }),
  changePassword: (current_password: string, new_password: string) =>
    api.post<SessionResponse>('/auth/change-password', { current_password, new_password }),
}

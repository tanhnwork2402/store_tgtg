import { useQuery, useQueryClient } from '@tanstack/react-query'

import { ApiError } from '@/lib/api'

import { authApi, toCurrentUser, type AuthPolicy, type CurrentUser } from './api'

export const authKeys = {
  me: ['auth', 'me'] as const,
  policy: ['auth', 'policy'] as const,
}

/**
 * Người dùng đang đăng nhập. Dữ liệu lấy từ /api/auth/me và được TanStack Query cache:
 * - user === undefined: đang tải lần đầu
 * - user === null: chưa đăng nhập
 */
export function useAuth() {
  const query = useQuery({
    queryKey: authKeys.me,
    queryFn: async ({ signal }): Promise<CurrentUser | null> => {
      try {
        return toCurrentUser(await authApi.me(signal))
      } catch (e) {
        if (e instanceof ApiError && (e.status === 401 || e.status === 403)) return null
        throw e
      }
    },
    staleTime: 5 * 60_000,
    retry: false,
  })
  return { user: query.data, isLoading: query.isPending, error: query.error }
}

/** Cập nhật thông tin người dùng trong cache sau khi đăng nhập / đổi mật khẩu / đăng xuất. */
export function useSetAuthUser() {
  const qc = useQueryClient()
  return (user: CurrentUser | null) => qc.setQueryData(authKeys.me, user)
}

export function usePolicy() {
  return useQuery<AuthPolicy>({ queryKey: authKeys.policy, queryFn: authApi.policy, staleTime: 10 * 60_000 })
}

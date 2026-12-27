import { QueryCache, QueryClient } from '@tanstack/react-query'

import { ApiError } from './api'

// Mã lỗi nghĩa là "phiên đăng nhập không còn hiệu lực" => đưa người dùng về trang đăng nhập.
const SESSION_ERRORS = new Set(['SESSION_INVALID', 'SESSION_IDLE_TIMEOUT', 'ACCOUNT_DISABLED'])

export function createQueryClient() {
  const qc: QueryClient = new QueryClient({
    queryCache: new QueryCache({
      onError: (error) => {
        if (error instanceof ApiError && SESSION_ERRORS.has(error.code)) {
          sessionStorage.setItem('auth_notice', error.message)
          qc.setQueryData(['auth', 'me'], null)
        }
        // Bị đổi quyền trong lúc đang dùng => tải lại quyền để menu cập nhật theo.
        if (error instanceof ApiError && (error.code === 'PASSWORD_CHANGE_REQUIRED' || error.code === 'PERMISSION_DENIED')) {
          void qc.invalidateQueries({ queryKey: ['auth', 'me'] })
        }
      },
    }),
    defaultOptions: {
      queries: {
        // Lỗi nghiệp vụ (4xx) không thử lại; lỗi mạng / 5xx thử lại 1 lần.
        retry: (count, error) => !(error instanceof ApiError && error.status >= 400 && error.status < 500) && count < 1,
        refetchOnWindowFocus: false,
      },
    },
  })
  return qc
}

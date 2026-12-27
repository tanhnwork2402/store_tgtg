// Lớp gọi API dùng chung cho toàn bộ frontend.
// - Luôn gửi cookie đăng nhập (cùng domain) và header chống CSRF.
// - Lỗi từ backend có dạng {error: {code, message, fields, request_id}} => ném ApiError.

export class ApiError extends Error {
  readonly status: number
  readonly code: string
  readonly fields: Record<string, string>
  readonly requestId?: string

  constructor(status: number, code: string, message: string, fields: Record<string, string> = {}, requestId?: string) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
    this.fields = fields
    this.requestId = requestId
  }
}

type ErrorBody = {
  error?: { code?: string; message?: string; fields?: Record<string, string>; request_id?: string }
}

export async function apiRequest<T>(method: string, path: string, body?: unknown, signal?: AbortSignal): Promise<T> {
  let res: Response
  try {
    res = await fetch(`/api${path}`, {
      method,
      signal,
      credentials: 'same-origin',
      headers: {
        Accept: 'application/json',
        'X-Requested-With': 'XMLHttpRequest',
        ...(body !== undefined ? { 'Content-Type': 'application/json' } : {}),
      },
      body: body !== undefined ? JSON.stringify(body) : undefined,
    })
  } catch (e) {
    if ((e as Error).name === 'AbortError') throw e
    throw new ApiError(0, 'NETWORK_ERROR', 'Không kết nối được máy chủ ứng dụng')
  }

  if (res.status === 204) return undefined as T
  const data: unknown = await res.json().catch(() => null)
  if (!res.ok) {
    const err = (data as ErrorBody | null)?.error
    throw new ApiError(
      res.status,
      err?.code ?? 'HTTP_' + res.status,
      err?.message ?? `Lỗi máy chủ (${res.status})`,
      err?.fields ?? {},
      err?.request_id,
    )
  }
  return data as T
}

export const api = {
  get: <T>(path: string, signal?: AbortSignal) => apiRequest<T>('GET', path, undefined, signal),
  post: <T>(path: string, body?: unknown) => apiRequest<T>('POST', path, body ?? {}),
  put: <T>(path: string, body: unknown) => apiRequest<T>('PUT', path, body),
}

/** Tạo chuỗi truy vấn ?a=1&b=2, bỏ qua giá trị rỗng. */
export function queryString(params: Record<string, string | number | undefined | null>): string {
  const q = new URLSearchParams()
  for (const [k, v] of Object.entries(params)) {
    if (v !== undefined && v !== null && v !== '') q.set(k, String(v))
  }
  const s = q.toString()
  return s ? `?${s}` : ''
}

/** Kết quả phân trang chuẩn của backend. */
export type Paged<T> = { items: T[]; total: number; page: number; page_size: number }

/** Thông báo lỗi thân thiện để hiển thị (kèm mã yêu cầu nếu là lỗi hệ thống). */
export function errorMessage(e: unknown): string {
  if (e instanceof ApiError) {
    return e.status >= 500 && e.requestId ? `${e.message} (mã: ${e.requestId})` : e.message
  }
  return 'Đã xảy ra lỗi không xác định'
}

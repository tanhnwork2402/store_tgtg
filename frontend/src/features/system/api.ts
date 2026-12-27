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

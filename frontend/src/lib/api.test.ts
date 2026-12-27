import { afterEach, describe, expect, it, vi } from 'vitest'

import { ApiError, api, errorMessage } from './api'

function mockFetch(status: number, body: unknown) {
  const fn = vi.fn().mockResolvedValue(
    new Response(body === null ? null : JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } }),
  )
  vi.stubGlobal('fetch', fn)
  return fn
}

afterEach(() => vi.unstubAllGlobals())

describe('api', () => {
  it('gửi header chống CSRF và body JSON', async () => {
    const fn = mockFetch(200, { ok: true })
    await api.post('/auth/login', { username: 'a' })
    const [url, init] = fn.mock.calls[0]
    expect(url).toBe('/api/auth/login')
    expect(init.headers['X-Requested-With']).toBe('XMLHttpRequest')
    expect(init.body).toBe('{"username":"a"}')
  })

  it('đổi lỗi backend thành ApiError có mã và lỗi theo trường', async () => {
    mockFetch(422, { error: { code: 'VALIDATION_FAILED', message: 'Sai', fields: { username: 'Bắt buộc' } } })
    const err = (await api.post('/x').catch((e: unknown) => e)) as ApiError
    expect(err).toBeInstanceOf(ApiError)
    expect(err.code).toBe('VALIDATION_FAILED')
    expect(err.fields.username).toBe('Bắt buộc')
  })

  it('lỗi mạng => NETWORK_ERROR', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('Failed to fetch')))
    const err = (await api.get('/x').catch((e: unknown) => e)) as ApiError
    expect(err.code).toBe('NETWORK_ERROR')
  })

  it('lỗi 500 kèm mã yêu cầu', () => {
    expect(errorMessage(new ApiError(500, 'INTERNAL_ERROR', 'Lỗi hệ thống', {}, 'abc-1'))).toContain('abc-1')
  })
})

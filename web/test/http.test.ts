import { describe, expect, it } from 'vitest'
import { ApiError, buildUrl, createHttp } from '../app/utils/http'

function fakeFetch(status: number, body: unknown, calls: Array<{ url: string, init?: RequestInit }>) {
  return async (url: string, init?: RequestInit) => {
    calls.push({ url, init })
    return new Response(body === undefined ? '' : JSON.stringify(body), { status })
  }
}

describe('buildUrl', () => {
  it('skips empty values and sorts keys', () => {
    expect(buildUrl('/api/items', { state: 'dirty', owner: 3, x: undefined, y: '' })).toBe('/api/items?owner=3&state=dirty')
  })
  it('returns the path when no query', () => {
    expect(buildUrl('/api/items')).toBe('/api/items')
  })
})

describe('createHttp', () => {
  it('sends JSON body and parses response', async () => {
    const calls: Array<{ url: string, init?: RequestInit }> = []
    const http = createHttp(fakeFetch(200, { ok: true }, calls))
    const res = await http<{ ok: boolean }>('/api/x', { method: 'POST', body: { a: 1 } })
    expect(res.ok).toBe(true)
    expect(calls[0]!.init!.method).toBe('POST')
    expect(calls[0]!.init!.body).toBe('{"a":1}')
  })
  it('throws ApiError with server message', async () => {
    const http = createHttp(fakeFetch(409, { error: 'нельзя' }, []))
    await expect(http('/api/x')).rejects.toMatchObject({ status: 409, message: 'нельзя' })
    await expect(http('/api/x')).rejects.toBeInstanceOf(ApiError)
  })
  it('handles empty 204 body', async () => {
    const http = createHttp(fakeFetch(204, undefined, []))
    await expect(http('/api/x', { method: 'DELETE' })).resolves.toBeNull()
  })
})

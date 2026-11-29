export class ApiError extends Error {
  readonly status: number
  readonly body: unknown

  constructor(status: number, message: string, body: unknown) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.body = body
  }
}

export type FetchLike = (input: string, init?: RequestInit) => Promise<Response>

export interface RequestOptions {
  method?: string
  body?: unknown
  query?: Record<string, string | number | boolean | undefined | null>
}

export function buildUrl(path: string, query?: RequestOptions['query']): string {
  if (!query) return path
  const params = new URLSearchParams()
  for (const key of Object.keys(query).sort()) {
    const value = query[key]
    if (value === undefined || value === null || value === '') continue
    params.set(key, String(value))
  }
  const qs = params.toString()
  return qs ? `${path}?${qs}` : path
}

export function createHttp(fetchImpl: FetchLike) {
  return async function request<T>(path: string, opts: RequestOptions = {}): Promise<T> {
    const init: RequestInit = { method: opts.method ?? 'GET', credentials: 'same-origin', headers: {} }
    if (opts.body instanceof FormData) {
      init.body = opts.body
    } else if (opts.body !== undefined) {
      init.body = JSON.stringify(opts.body)
      init.headers = { 'Content-Type': 'application/json' }
    }
    const res = await fetchImpl(buildUrl(path, opts.query), init)
    const text = await res.text()
    const data: unknown = text ? JSON.parse(text) : null
    if (!res.ok) {
      const message = typeof data === 'object' && data !== null && 'error' in data
        ? String((data as { error: unknown }).error)
        : `HTTP ${res.status}`
      throw new ApiError(res.status, message, data)
    }
    return data as T
  }
}

export type Http = ReturnType<typeof createHttp>

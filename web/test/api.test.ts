import { describe, expect, it } from 'vitest'
import { createApi } from '../app/utils/api'
import { createHttp } from '../app/utils/http'

function recorder() {
  const calls: Array<{ url: string, method: string, body: unknown }> = []
  const api = createApi(createHttp(async (url, init) => {
    const body = init?.body instanceof FormData ? init.body : init?.body ? JSON.parse(String(init.body)) : undefined
    calls.push({ url, method: init?.method ?? 'GET', body })
    return new Response('{}', { status: 200 })
  }))
  return { api, calls }
}

describe('createApi', () => {
  it('maps calls to REST endpoints', async () => {
    const { api, calls } = recorder()
    await api.listItems({ owner: 2, state: 'dirty' })
    await api.wearItem(5)
    await api.plan({ item_ids: [1, 2], machine_id: 3, strategy: 'balanced', heavy_soil: false })
    await api.moveItem(7, 1, null)
    await api.setLoadStatus(7, 'running')
    await api.listLoads(true)
    await api.listLoads()
    await api.acceptInvite('a b', 'Лия')
    expect(calls.map(c => `${c.method} ${c.url}`)).toEqual([
      'GET /api/items?owner=2&state=dirty',
      'POST /api/items/5/wear',
      'POST /api/plan',
      'PATCH /api/loads/7/items',
      'POST /api/loads/7/status',
      'GET /api/loads?archived=true',
      'GET /api/loads',
      'POST /api/invites/a%20b/accept'
    ])
    expect(calls[3]!.body).toEqual({ item_id: 1, to_load_id: null })
    expect(calls[4]!.body).toEqual({ status: 'running' })
  })

  it('uploads photos as multipart', async () => {
    const { api, calls } = recorder()
    await api.uploadPhoto(3, new Blob(['x'], { type: 'image/png' }))
    expect(calls[0]!.url).toBe('/api/items/3/photo')
    expect((calls[0]!.body as FormData).get('photo')).toBeInstanceOf(Blob)
  })
})

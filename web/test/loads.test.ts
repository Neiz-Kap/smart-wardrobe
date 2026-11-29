import { describe, expect, it, vi } from 'vitest'
import { canCancel, createLoadsStore, nextStatus } from '../app/composables/useLoads'
import type { Load, LoadStatus } from '../app/utils/types'

function load(id: number, position: number, status: LoadStatus = 'created', itemIds: number[] = []): Load {
  return {
    id, position, status, cancelled: status === 'cancelled', strategy: 'balanced', heavy_soil: false, machine_id: 1, machine_name: 'Bosch', program: null,
    temp_c: 30, mode: 'mild', spin_rpm: 800, hand_wash: false, color: 'dark', bleeds: false, weight_g: 0, capacity_g: 3000,
    care_label: {
      wash: { max_temp_c: 30, mode: 'mild' }, bleach: 'none', dry: { tumble: 'none', natural: 'line', shade: false },
      iron_max: 2, professional: { dry_clean_allowed: true, wet_clean_allowed: true }
    },
    detergent: [], pre_treatment: [], drying: { tumble: 'none', natural: 'line', shade: true, steps: [] }, hand_steps: [],
    warnings: [], rationale: '', limiting_item_id: itemIds[0] ?? 0,
    items: itemIds.map(id => ({ id } as Load['items'][number])), created_at: '', updated_at: ''
  }
}

function fakeApi(initial: Load[]) {
  return {
    listLoads: vi.fn(async () => initial.map(l => ({ ...l }))),
    moveItem: vi.fn(async (from: number, item: number, to: number | null) => ({
      loads: to === null ? [load(from, 1, 'created', [2]), load(9, 3, 'created', [item])] : [load(to, 2, 'created', [5, item])],
      deleted_load_id: to === null ? null : from,
      conflicts: to === null ? [] : ['В заходе смешаны разные цвета — вещи могут окраситься']
    })),
    setLoadStatus: vi.fn(async (id: number, status: Exclude<LoadStatus, 'archived'>) => load(id, id, status)),
    archiveLoad: vi.fn(async (id: number) => load(id, id, 'archived')),
    deleteLoad: vi.fn(async () => null)
  }
}

describe('lifecycle helpers', () => {
  it('advances created → running → drying → done', () => {
    expect(nextStatus('created')).toBe('running')
    expect(nextStatus('running')).toBe('drying')
    expect(nextStatus('drying')).toBe('done')
    expect(nextStatus('done')).toBeNull()
    expect(nextStatus('cancelled')).toBeNull()
    expect(canCancel('running')).toBe(true)
    expect(canCancel('done')).toBe(false)
  })
})

describe('createLoadsStore', () => {
  it('moves an item into another load and removes the emptied one', async () => {
    const api = fakeApi([load(1, 1, 'created', [1]), load(2, 2, 'created', [5])])
    const store = createLoadsStore(api)
    await store.load()
    const res = await store.move(1, 1, 2)
    expect(api.moveItem).toHaveBeenCalledWith(1, 1, 2)
    expect(res?.deleted_load_id).toBe(1)
    expect(store.loads.value.map(l => l.id)).toEqual([2])
    expect(store.loads.value[0]!.items.map(i => i.id)).toEqual([5, 1])
    expect(store.conflicts.value).toHaveLength(1)
  })

  it('moves an item into a new load and keeps loads sorted', async () => {
    const api = fakeApi([load(1, 1, 'created', [1, 2]), load(2, 2)])
    const store = createLoadsStore(api)
    await store.load()
    await store.move(1, 1, null)
    expect(store.loads.value.map(l => l.id)).toEqual([1, 2, 9])
    expect(store.conflicts.value).toEqual([])
  })

  it('resyncs the board when a move fails', async () => {
    const api = fakeApi([load(1, 1, 'running', [1]), load(2, 2)])
    api.moveItem.mockRejectedValueOnce(new Error('менять состав можно только у ещё не запущенного захода'))
    const store = createLoadsStore(api)
    await store.load()
    expect(await store.move(1, 1, 2)).toBeNull()
    expect(store.error.value).toContain('не запущенного')
    expect(api.listLoads).toHaveBeenCalledTimes(2)
  })

  it('advances status and archives or deletes loads', async () => {
    const api = fakeApi([load(1, 1), load(2, 2, 'done'), load(3, 3)])
    const store = createLoadsStore(api)
    await store.load()
    await store.advance(1)
    expect(api.setLoadStatus).toHaveBeenCalledWith(1, 'running')
    expect(store.loads.value[0]!.status).toBe('running')
    expect(await store.advance(2)).toBeNull()
    expect(await store.archive(2)).toBe(true)
    expect(await store.remove(3)).toBe(true)
    expect(store.loads.value.map(l => l.id)).toEqual([1])
  })

  it('reports API errors', async () => {
    const api = fakeApi([load(1, 1)])
    api.setLoadStatus.mockRejectedValueOnce(new Error('такой переход статуса невозможен'))
    api.archiveLoad.mockRejectedValueOnce(new Error('нет'))
    api.deleteLoad.mockRejectedValueOnce(new Error('нет'))
    api.listLoads.mockRejectedValueOnce(new Error('сеть'))
    const store = createLoadsStore(api)
    await store.load()
    expect(store.error.value).toBe('сеть')
    await store.load()
    expect(await store.setStatus(1, 'cancelled')).toBeNull()
    expect(store.error.value).toBe('такой переход статуса невозможен')
    expect(await store.archive(1)).toBe(false)
    expect(await store.remove(1)).toBe(false)
  })
})

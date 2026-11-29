import { describe, expect, it, vi } from 'vitest'
import { createItemsStore } from '../app/composables/useItems'
import type { Item } from '../app/utils/types'

function item(id: number, patch: Partial<Item> = {}): Item {
  return {
    id, owner_id: 1, name: `Вещь ${id}`, source_url: '', photo_url: '', category: 'tshirt', color: 'white',
    fabric: 'cotton', has_print: false, bleeds: false, wears_before_wash: 2, wear_count: 0, state: 'clean',
    care_method: 'machine', weight_g: 200, load_id: null,
    care_label: {
      wash: { max_temp_c: 40, mode: 'normal' }, bleach: 'any', dry: { tumble: 'low', natural: 'line', shade: false },
      iron_max: 2, professional: { dry_clean_allowed: true, wet_clean_allowed: true }
    },
    ...patch
  }
}

function fakeApi(initial: Item[]) {
  const db = new Map(initial.map(i => [i.id, { ...i }]))
  return {
    listItems: vi.fn(async (f: { owner?: number | null, state?: string | null } = {}) =>
      [...db.values()].filter(i => (f.owner == null || i.owner_id === f.owner) && (f.state == null || i.state === f.state))),
    wearItem: vi.fn(async (id: number) => {
      const it = db.get(id)!
      it.wear_count++
      if (it.wear_count >= it.wears_before_wash) it.state = 'dirty'
      return { ...it }
    }),
    markDirty: vi.fn(async (id: number) => {
      const it = db.get(id)!
      it.state = 'dirty'
      return { ...it }
    }),
    markClean: vi.fn(async (id: number) => {
      const it = db.get(id)!
      it.state = 'clean'
      it.wear_count = 0
      return { ...it }
    }),
    deleteItem: vi.fn(async (id: number) => {
      if (!db.has(id)) throw new Error('вещь не найдена')
      db.delete(id)
      return null
    })
  }
}

describe('createItemsStore', () => {
  it('loads items with filters', async () => {
    const api = fakeApi([item(1), item(2, { owner_id: 2 }), item(3, { state: 'dirty' })])
    const store = createItemsStore(api)
    await store.load()
    expect(store.items.value.map(i => i.id)).toEqual([1, 2, 3])
    expect(store.dirtyCount.value).toBe(1)

    await store.setFilters({ owner: 2 })
    expect(api.listItems).toHaveBeenLastCalledWith({ owner: 2, state: null })
    expect(store.items.value.map(i => i.id)).toEqual([2])

    await store.setFilters({ owner: null, state: 'dirty' })
    expect(store.items.value.map(i => i.id)).toEqual([3])
  })

  it('wear increments and switches to dirty at the threshold', async () => {
    const store = createItemsStore(fakeApi([item(1)]))
    await store.load()
    await store.wear(1)
    expect(store.items.value[0]).toMatchObject({ wear_count: 1, state: 'clean' })
    await store.wear(1)
    expect(store.items.value[0]).toMatchObject({ wear_count: 2, state: 'dirty' })
    expect(store.dirtyCount.value).toBe(1)
  })

  it('drops items that no longer match the state filter', async () => {
    const store = createItemsStore(fakeApi([item(1), item(2)]))
    await store.setFilters({ state: 'clean' })
    await store.markDirty(1)
    expect(store.items.value.map(i => i.id)).toEqual([2])
    await store.markClean(2)
    expect(store.items.value.map(i => i.id)).toEqual([2])
  })

  it('removes items and reports errors', async () => {
    const api = fakeApi([item(1)])
    const store = createItemsStore(api)
    await store.load()
    expect(await store.remove(1)).toBe(true)
    expect(store.items.value).toEqual([])
    expect(await store.remove(1)).toBe(false)
    expect(store.error.value).toBe('вещь не найдена')
  })

  it('keeps the error when loading fails', async () => {
    const api = fakeApi([])
    api.listItems.mockRejectedValueOnce(new Error('сеть недоступна'))
    const store = createItemsStore(api)
    await store.load()
    expect(store.error.value).toBe('сеть недоступна')
    expect(store.loading.value).toBe(false)
  })

  it('ignores updates for items that are not listed', async () => {
    const api = fakeApi([item(1), item(2, { owner_id: 2 })])
    const store = createItemsStore(api)
    await store.setFilters({ owner: 2 })
    expect(await store.wear(1)).toMatchObject({ id: 1 })
    expect(store.items.value.map(i => i.id)).toEqual([2])
    api.wearItem.mockRejectedValueOnce(new Error('вещь уже в заходе'))
    expect(await store.wear(2)).toBeNull()
    expect(store.error.value).toBe('вещь уже в заходе')
  })
})

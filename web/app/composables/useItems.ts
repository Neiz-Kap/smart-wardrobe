import { computed, ref } from 'vue'
import type { Api } from '~/utils/api'
import type { Item, ItemFilters } from '~/utils/types'

/**
 * Wardrobe state: the item list with filters and the wear/dirty actions.
 * A factory over the API so it can be unit-tested without Nuxt.
 */
export function createItemsStore(api: Pick<Api, 'listItems' | 'wearItem' | 'markDirty' | 'markClean' | 'deleteItem'>) {
  const items = ref<Item[]>([])
  const filters = ref<ItemFilters>({ owner: null, state: null })
  const loading = ref(false)
  const error = ref<string | null>(null)

  async function load() {
    loading.value = true
    error.value = null
    try {
      items.value = await api.listItems(filters.value)
    } catch (e) {
      error.value = e instanceof Error ? e.message : String(e)
    } finally {
      loading.value = false
    }
  }

  function replace(updated: Item) {
    const matches = (filters.value.owner == null || updated.owner_id === filters.value.owner)
      && (filters.value.state == null || updated.state === filters.value.state)
    const idx = items.value.findIndex(i => i.id === updated.id)
    if (idx === -1) return
    if (matches) {
      items.value.splice(idx, 1, updated)
    } else {
      items.value.splice(idx, 1)
    }
  }

  async function act(fn: (id: number) => Promise<Item>, id: number) {
    error.value = null
    try {
      const updated = await fn(id)
      replace(updated)
      return updated
    } catch (e) {
      error.value = e instanceof Error ? e.message : String(e)
      return null
    }
  }

  const wear = (id: number) => act(api.wearItem, id)
  const markDirty = (id: number) => act(api.markDirty, id)
  const markClean = (id: number) => act(api.markClean, id)

  async function remove(id: number) {
    error.value = null
    try {
      await api.deleteItem(id)
      items.value = items.value.filter(i => i.id !== id)
      return true
    } catch (e) {
      error.value = e instanceof Error ? e.message : String(e)
      return false
    }
  }

  async function setFilters(next: ItemFilters) {
    filters.value = { ...filters.value, ...next }
    await load()
  }

  const dirtyCount = computed(() => items.value.filter(i => i.state === 'dirty').length)

  return { items, filters, loading, error, load, setFilters, wear, markDirty, markClean, remove, dirtyCount }
}

export function useItems() {
  return createItemsStore(useApi())
}

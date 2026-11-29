import { ref } from 'vue'
import type { Api } from '~/utils/api'
import type { Load, LoadStatus } from '~/utils/types'

/** The next lifecycle step of a load, or null when it is finished. */
export function nextStatus(status: LoadStatus): Exclude<LoadStatus, 'archived'> | null {
  switch (status) {
    case 'created': return 'running'
    case 'running': return 'drying'
    case 'drying': return 'done'
    default: return null
  }
}

export function canCancel(status: LoadStatus): boolean {
  return status === 'created' || status === 'running' || status === 'drying'
}

/**
 * Loads board state: active loads, item moves between loads and status
 * changes. A factory over the API so it can be unit-tested without Nuxt.
 */
export function createLoadsStore(api: Pick<Api, 'listLoads' | 'moveItem' | 'setLoadStatus' | 'archiveLoad' | 'deleteLoad'>) {
  const loads = ref<Load[]>([])
  const conflicts = ref<string[]>([])
  const error = ref<string | null>(null)
  const loading = ref(false)

  function fail(e: unknown) {
    error.value = e instanceof Error ? e.message : String(e)
  }

  async function load(archived = false) {
    loading.value = true
    error.value = null
    try {
      loads.value = await api.listLoads(archived)
    } catch (e) {
      fail(e)
    } finally {
      loading.value = false
    }
  }

  function upsert(updated: Load) {
    const idx = loads.value.findIndex(l => l.id === updated.id)
    if (idx === -1) loads.value.push(updated)
    else loads.value.splice(idx, 1, updated)
    loads.value.sort((a, b) => a.position - b.position || a.id - b.id)
  }

  /** Moves an item to another load (or a new one when toLoadId is null). */
  async function move(fromLoadId: number, itemId: number, toLoadId: number | null) {
    error.value = null
    try {
      const res = await api.moveItem(fromLoadId, itemId, toLoadId)
      if (res.deleted_load_id != null) loads.value = loads.value.filter(l => l.id !== res.deleted_load_id)
      res.loads.forEach(upsert)
      conflicts.value = res.conflicts
      return res
    } catch (e) {
      // The board was optimistically changed by drag-and-drop: resync,
      // then report the move error.
      await load()
      fail(e)
      return null
    }
  }

  async function advance(id: number) {
    const current = loads.value.find(l => l.id === id)
    const next = current && nextStatus(current.status)
    if (!next) return null
    return setStatus(id, next)
  }

  async function setStatus(id: number, status: Exclude<LoadStatus, 'archived'>) {
    error.value = null
    try {
      const updated = await api.setLoadStatus(id, status)
      upsert(updated)
      return updated
    } catch (e) {
      fail(e)
      return null
    }
  }

  async function archive(id: number) {
    error.value = null
    try {
      await api.archiveLoad(id)
      loads.value = loads.value.filter(l => l.id !== id)
      return true
    } catch (e) {
      fail(e)
      return false
    }
  }

  async function remove(id: number) {
    error.value = null
    try {
      await api.deleteLoad(id)
      loads.value = loads.value.filter(l => l.id !== id)
      return true
    } catch (e) {
      fail(e)
      return false
    }
  }

  return { loads, conflicts, error, loading, load, move, advance, setStatus, archive, remove }
}

export function useLoads() {
  return createLoadsStore(useApi())
}

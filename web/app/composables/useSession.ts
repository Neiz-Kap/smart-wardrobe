import { ApiError } from '~/utils/http'
import type { Me } from '~/utils/types'

/** Current user and household, shared across pages. */
export function useSession() {
  const me = useState<Me | null>('me', () => null)
  const checked = useState<boolean>('me-checked', () => false)
  const api = useApi()

  async function refresh() {
    try {
      me.value = await api.me()
    } catch (e) {
      if (!(e instanceof ApiError) || e.status !== 401) throw e
      me.value = null
    } finally {
      checked.value = true
    }
    return me.value
  }

  async function ensure() {
    if (!checked.value) await refresh()
    return me.value
  }

  function set(value: Me) {
    me.value = value
    checked.value = true
  }

  async function logout() {
    await api.logout()
    me.value = null
  }

  const memberName = (id: number) => me.value?.members.find(m => m.id === id)?.display_name ?? '—'

  return { me, refresh, ensure, set, logout, memberName }
}

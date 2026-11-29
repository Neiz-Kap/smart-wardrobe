import { ApiError } from '~/utils/http'
import type { Me } from '~/utils/types'

/** Current user and household, shared across pages. */
export function useSession() {
  const me = useState<Me | null>('me', () => null)
  const checked = useState<boolean>('me-checked', () => false)
  // True when the server could not be reached (offline PWA shell).
  const offline = useState<boolean>('offline', () => false)
  const api = useApi()

  async function refresh() {
    try {
      me.value = await api.me()
      offline.value = false
      checked.value = true
    } catch (e) {
      if (e instanceof ApiError && e.status === 401) {
        me.value = null
        offline.value = false
        checked.value = true
      } else if (e instanceof ApiError) {
        throw e
      } else {
        // Network failure: keep the shell usable and retry on the next navigation.
        offline.value = true
      }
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

  return { me, offline, checked, refresh, ensure, set, logout, memberName }
}

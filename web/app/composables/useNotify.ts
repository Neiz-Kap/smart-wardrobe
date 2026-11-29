import { ApiError } from '~/utils/http'

/** Toast helpers with Russian texts. */
export function useNotify() {
  const toast = useToast()
  return {
    ok: (title: string) => toast.add({ title, color: 'success', icon: 'i-lucide-circle-check' }),
    fail: (e: unknown) => toast.add({
      title: e instanceof ApiError || e instanceof Error ? e.message : 'Что-то пошло не так',
      color: 'error',
      icon: 'i-lucide-circle-alert'
    })
  }
}

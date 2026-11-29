import type { Catalog } from '~/utils/types'

/** Category defaults and enums from the server, fetched once. */
export function useCatalog() {
  const api = useApi()
  return useAsyncData<Catalog>('catalog', () => api.catalog(), { dedupe: 'defer' })
}

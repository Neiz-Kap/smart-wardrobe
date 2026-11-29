import { createApi, type Api } from '~/utils/api'
import { createHttp } from '~/utils/http'

let api: Api | undefined

/** Shared typed API client bound to the browser fetch. */
export function useApi(): Api {
  api ??= createApi(createHttp((input, init) => fetch(input, init)))
  return api
}

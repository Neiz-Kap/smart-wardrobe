import type { Http } from './http'
import type {
  Catalog, Invite, Item, ItemFilters, ItemInput, Load, LoadStatus, Machine, MachineInput, Me, MoveResult,
  PlanRequest, PlanResult, ProgramInput
} from './types'

export function createApi(http: Http) {
  return {
    me: () => http<Me>('/api/me'),
    createHousehold: (displayName: string, name?: string) =>
      http<Me>('/api/households', { method: 'POST', body: { display_name: displayName, name: name ?? '' } }),
    createInvite: (householdId: number) => http<Invite>(`/api/households/${householdId}/invites`, { method: 'POST' }),
    inviteInfo: (token: string) => http<{ household: { id: number, name: string } }>(`/api/invites/${encodeURIComponent(token)}`),
    acceptInvite: (token: string, displayName: string) =>
      http<Me>(`/api/invites/${encodeURIComponent(token)}/accept`, { method: 'POST', body: { display_name: displayName } }),
    logout: () => http<null>('/api/logout', { method: 'POST' }),

    catalog: () => http<Catalog>('/api/catalog'),

    listItems: (filters: ItemFilters = {}) =>
      http<Item[]>('/api/items', { query: { owner: filters.owner, state: filters.state } }),
    getItem: (id: number) => http<Item>(`/api/items/${id}`),
    createItem: (input: ItemInput) => http<Item>('/api/items', { method: 'POST', body: input }),
    updateItem: (id: number, input: ItemInput) => http<Item>(`/api/items/${id}`, { method: 'PUT', body: input }),
    deleteItem: (id: number) => http<null>(`/api/items/${id}`, { method: 'DELETE' }),
    wearItem: (id: number) => http<Item>(`/api/items/${id}/wear`, { method: 'POST' }),
    markDirty: (id: number) => http<Item>(`/api/items/${id}/dirty`, { method: 'POST' }),
    markClean: (id: number) => http<Item>(`/api/items/${id}/clean`, { method: 'POST' }),
    uploadPhoto: (id: number, file: Blob) => {
      const form = new FormData()
      form.append('photo', file)
      return http<Item>(`/api/items/${id}/photo`, { method: 'POST', body: form })
    },

    listMachines: () => http<Machine[]>('/api/machines'),
    createMachine: (input: MachineInput) => http<Machine>('/api/machines', { method: 'POST', body: input }),
    updateMachine: (id: number, input: MachineInput) => http<Machine>(`/api/machines/${id}`, { method: 'PUT', body: input }),
    deleteMachine: (id: number) => http<null>(`/api/machines/${id}`, { method: 'DELETE' }),
    programPresets: () => http<ProgramInput[]>('/api/machines/presets/programs'),
    applyPreset: (id: number) => http<Machine>(`/api/machines/${id}/apply-preset`, { method: 'POST' }),

    plan: (req: PlanRequest) => http<PlanResult>('/api/plan', { method: 'POST', body: req }),
    listLoads: (archived = false) => http<Load[]>('/api/loads', { query: { archived: archived ? 'true' : undefined } }),
    moveItem: (fromLoadId: number, itemId: number, toLoadId: number | null) =>
      http<MoveResult>(`/api/loads/${fromLoadId}/items`, { method: 'PATCH', body: { item_id: itemId, to_load_id: toLoadId } }),
    setLoadStatus: (id: number, status: Exclude<LoadStatus, 'archived'>) =>
      http<Load>(`/api/loads/${id}/status`, { method: 'POST', body: { status } }),
    archiveLoad: (id: number) => http<Load>(`/api/loads/${id}/archive`, { method: 'POST' }),
    deleteLoad: (id: number) => http<null>(`/api/loads/${id}`, { method: 'DELETE' })
  }
}

export type Api = ReturnType<typeof createApi>

<script setup lang="ts">
import type { ItemState } from '~/utils/types'
import { stateLabels } from '~/utils/labels'

const session = useSession()
const notify = useNotify()
const store = useItems()

const ALL = 'all'
const owner = ref<string>(ALL)
const state = ref<string>(ALL)

const ownerItems = computed(() => [
  { value: ALL, label: 'Все владельцы' },
  ...(session.me.value?.members ?? []).map(m => ({ value: String(m.id), label: m.display_name }))
])
const stateItems = [
  { value: ALL, label: 'Любое состояние' },
  ...(Object.keys(stateLabels) as ItemState[]).map(s => ({ value: s, label: stateLabels[s] }))
]

watch([owner, state], () => store.setFilters({
  owner: owner.value === ALL ? null : Number(owner.value),
  state: state.value === ALL ? null : state.value as ItemState
}))

await store.load()

async function wear(id: number) {
  const it = await store.wear(id)
  if (it?.state === 'dirty') notify.ok(`«${it.name}» отправлена в корзину`)
  if (store.error.value) notify.fail(new Error(store.error.value))
}

async function dirty(id: number) {
  const it = await store.markDirty(id)
  if (it) notify.ok(`«${it.name}» в корзине грязного`)
  if (store.error.value) notify.fail(new Error(store.error.value))
}
</script>

<template>
  <div class="space-y-4">
    <div class="flex items-center justify-between gap-2">
      <h1 class="text-2xl font-semibold">
        Гардероб
      </h1>
      <UButton
        to="/items/new"
        icon="i-lucide-plus"
        label="Добавить"
      />
    </div>
    <div class="grid grid-cols-2 gap-2">
      <USelect
        v-model="owner"
        :items="ownerItems"
        aria-label="Владелец"
      />
      <USelect
        v-model="state"
        :items="stateItems"
        aria-label="Состояние"
      />
    </div>
    <UAlert
      v-if="store.error.value"
      color="error"
      :title="store.error.value"
    />
    <div
      v-if="store.items.value.length"
      class="grid grid-cols-1 gap-3 sm:grid-cols-2"
    >
      <ItemCard
        v-for="it in store.items.value"
        :key="it.id"
        :item="it"
        :owner="session.memberName(it.owner_id)"
        @wear="wear(it.id)"
        @dirty="dirty(it.id)"
      />
    </div>
    <div
      v-else-if="!store.loading.value"
      class="space-y-3 rounded-lg border border-dashed border-default p-6 text-center"
    >
      <UIcon
        name="i-lucide-shirt"
        class="size-10 text-dimmed"
      />
      <p class="text-muted">
        {{ owner === ALL && state === ALL ? 'Здесь пока пусто. Добавьте первую вещь.' : 'Ничего не найдено.' }}
      </p>
    </div>
  </div>
</template>

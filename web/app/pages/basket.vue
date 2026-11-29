<script setup lang="ts">
import type { NotWashable, Strategy } from '~/utils/types'
import { colorLabels, strategyHints, strategyLabels, tempLabel, washModeLabels } from '~/utils/labels'

const api = useApi()
const session = useSession()
const notify = useNotify()
const notWashable = useState<NotWashable[]>('not-washable', () => [])

const [{ data: dirty }, { data: machines }] = await Promise.all([
  useAsyncData('basket-items', () => api.listItems({ state: 'dirty' })),
  useAsyncData('basket-machines', () => api.listMachines())
])

const selected = ref<number[]>((dirty.value ?? []).map(i => i.id))
const machineId = ref<number | undefined>(machines.value?.[0]?.id)
const strategy = ref<Strategy>('balanced')
const heavySoil = ref(false)
const busy = ref(false)

const machineItems = computed(() => (machines.value ?? []).map(m => ({ value: m.id, label: m.name })))
const strategyItems = (Object.keys(strategyLabels) as Strategy[]).map(s => ({ value: s, label: strategyLabels[s] }))

function toggle(id: number, on: boolean | 'indeterminate') {
  selected.value = on === true ? [...new Set([...selected.value, id])] : selected.value.filter(x => x !== id)
}

const allSelected = computed(() => !!dirty.value?.length && selected.value.length === dirty.value.length)
function toggleAll() {
  selected.value = allSelected.value ? [] : (dirty.value ?? []).map(i => i.id)
}

async function plan() {
  if (!machineId.value || !selected.value.length) return
  busy.value = true
  try {
    const res = await api.plan({ item_ids: selected.value, machine_id: machineId.value, strategy: strategy.value, heavy_soil: heavySoil.value })
    notWashable.value = res.not_washable
    notify.ok(`Готово: ${res.loads.length} ${res.loads.length === 1 ? 'заход' : res.loads.length < 5 ? 'захода' : 'заходов'}`)
    await navigateTo('/loads')
  } catch (e) {
    notify.fail(e)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <div class="space-y-4">
    <h1 class="text-2xl font-semibold">
      Корзина
    </h1>
    <div
      v-if="!dirty?.length"
      class="space-y-3 rounded-lg border border-dashed border-default p-6 text-center"
    >
      <UIcon
        name="i-lucide-shopping-basket"
        class="size-10 text-dimmed"
      />
      <p class="text-muted">
        Грязных вещей нет. Нажмите «В грязное» в гардеробе.
      </p>
    </div>
    <template v-else>
      <UCard :ui="{ body: 'p-2 sm:p-2' }">
        <div class="flex items-center justify-between px-2 pb-2">
          <span class="text-sm text-muted">Выбрано {{ selected.length }} из {{ dirty.length }}</span>
          <UButton
            size="xs"
            color="neutral"
            variant="link"
            :label="allSelected ? 'Снять все' : 'Выбрать все'"
            @click="toggleAll"
          />
        </div>
        <ul class="divide-y divide-default">
          <li
            v-for="it in dirty"
            :key="it.id"
            class="px-2 py-2"
          >
            <UCheckbox
              :model-value="selected.includes(it.id)"
              :label="it.name"
              :description="`${session.memberName(it.owner_id)} · ${colorLabels[it.color]} · ${tempLabel(it.care_label.wash.max_temp_c)}, ${washModeLabels[it.care_label.wash.mode].toLowerCase()}`"
              @update:model-value="toggle(it.id, $event)"
            />
          </li>
        </ul>
      </UCard>
      <UCard>
        <div class="space-y-3">
          <UFormField label="Где стираем">
            <USelect
              v-model="machineId"
              :items="machineItems"
              class="w-full"
              placeholder="Выберите машину"
            />
          </UFormField>
          <UFormField
            label="Стратегия"
            :help="strategyHints[strategy]"
          >
            <USelect
              v-model="strategy"
              :items="strategyItems"
              class="w-full"
            />
          </UFormField>
          <UCheckbox
            v-model="heavySoil"
            label="Вещи сильно грязные"
            description="Добавим замачивание и предстирку"
          />
          <UButton
            block
            size="lg"
            icon="i-lucide-sparkles"
            label="Разбить на заходы"
            :loading="busy"
            :disabled="!selected.length || !machineId"
            @click="plan"
          />
        </div>
      </UCard>
    </template>
  </div>
</template>

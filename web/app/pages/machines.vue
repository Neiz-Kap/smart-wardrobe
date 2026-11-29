<script setup lang="ts">
import type { Machine, MachineInput } from '~/utils/types'
import { programModeLabels, tempLabel } from '~/utils/labels'

const api = useApi()
const notify = useNotify()

const { data: machines, refresh } = await useAsyncData('machines', () => api.listMachines())
const editing = ref<number | 'new' | null>(null)

async function save(id: number | 'new', input: MachineInput) {
  try {
    if (id === 'new') await api.createMachine(input)
    else await api.updateMachine(id, input)
    editing.value = null
    notify.ok('Машина сохранена')
    await refresh()
  } catch (e) {
    notify.fail(e)
  }
}

async function applyPreset(m: Machine) {
  if (m.programs.length && !window.confirm('Заменить программы машины типовым набором?')) return
  try {
    await api.applyPreset(m.id)
    notify.ok('Типовой набор программ применён')
    await refresh()
  } catch (e) {
    notify.fail(e)
  }
}

async function remove(m: Machine) {
  if (!window.confirm(`Удалить «${m.name}»?`)) return
  try {
    await api.deleteMachine(m.id)
    notify.ok('Машина удалена')
    await refresh()
  } catch (e) {
    notify.fail(e)
  }
}
</script>

<template>
  <div class="space-y-4">
    <div class="flex items-center justify-between gap-2">
      <h1 class="text-2xl font-semibold">
        Машинки
      </h1>
      <UButton
        v-if="editing !== 'new'"
        icon="i-lucide-plus"
        label="Добавить"
        @click="editing = 'new'"
      />
    </div>

    <UCard v-if="editing === 'new'">
      <MachineEditor
        @save="save('new', $event)"
        @cancel="editing = null"
      />
    </UCard>

    <UCard
      v-for="m in machines ?? []"
      :key="m.id"
    >
      <MachineEditor
        v-if="editing === m.id"
        :machine="m"
        @save="save(m.id, $event)"
        @cancel="editing = null"
      />
      <div
        v-else
        class="space-y-3"
      >
        <div class="flex items-start justify-between gap-2">
          <div>
            <h2 class="flex items-center gap-2 font-medium">
              <UIcon
                :name="m.is_hand_wash ? 'i-lucide-hand' : 'i-lucide-washing-machine'"
                class="size-5"
              />
              {{ m.name }}
            </h2>
            <p class="text-sm text-muted">
              {{ m.is_hand_wash ? `Таз до ${m.capacity_kg} кг, пошаговая инструкция вместо программы` : `Загрузка до ${m.capacity_kg} кг` }}
            </p>
          </div>
          <div class="flex shrink-0 gap-1">
            <UButton
              icon="i-lucide-pencil"
              color="neutral"
              variant="ghost"
              :aria-label="`Изменить ${m.name}`"
              @click="editing = m.id"
            />
            <UButton
              v-if="!m.is_hand_wash"
              icon="i-lucide-trash-2"
              color="error"
              variant="ghost"
              :aria-label="`Удалить ${m.name}`"
              @click="remove(m)"
            />
          </div>
        </div>
        <ul
          v-if="m.programs.length"
          class="divide-y divide-default text-sm"
        >
          <li
            v-for="p in m.programs"
            :key="p.id"
            class="flex justify-between gap-2 py-1"
          >
            <span>{{ p.name }}</span>
            <span class="text-muted">
              до {{ tempLabel(p.max_temp_c) }} · {{ p.max_spin }} об/мин · {{ programModeLabels[p.mode].toLowerCase() }}{{ p.has_prewash ? ' · предстирка' : '' }}
            </span>
          </li>
        </ul>
        <UButton
          v-if="!m.is_hand_wash"
          icon="i-lucide-list-checks"
          color="neutral"
          variant="outline"
          label="Применить типовой набор программ"
          @click="applyPreset(m)"
        />
      </div>
    </UCard>
  </div>
</template>

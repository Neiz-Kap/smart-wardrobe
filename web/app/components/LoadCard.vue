<script setup lang="ts">
import { VueDraggable } from 'vue-draggable-plus'
import type { Item, Load } from '~/utils/types'
import { colorLabels, statusLabels, tempLabel, washModeLabels } from '~/utils/labels'
import { canCancel, nextStatus } from '~/composables/useLoads'

const props = defineProps<{
  load: Load
  index: number
  editing: boolean
  targets: Array<{ id: number, label: string }>
  owner: (id: number) => string
}>()

const emit = defineEmits<{
  moved: [fromLoadId: number, itemId: number, toLoadId: number | null]
  advance: []
  cancel: []
  archive: []
  remove: []
}>()

// Local copy for vue-draggable-plus; resynced from props after every server update.
const items = ref<Item[]>([...props.load.items])
watch(() => props.load.items, v => (items.value = [...v]))

const editable = computed(() => props.editing && props.load.status === 'created')

const advanceLabel: Record<string, string> = {
  running: 'Запустить',
  drying: 'На сушку',
  done: 'Готово'
}
const next = computed(() => nextStatus(props.load.status))

const statusColor = computed(() => {
  switch (props.load.status) {
    case 'running': return 'info'
    case 'drying': return 'warning'
    case 'done': return 'success'
    case 'cancelled': return 'neutral'
    default: return 'primary'
  }
})

function onAdd(evt: { item: HTMLElement, from: HTMLElement }) {
  const itemId = Number(evt.item.dataset.itemId)
  const fromLoadId = Number(evt.from.dataset.loadId)
  emit('moved', fromLoadId, itemId, props.load.id)
}

function moveVia(itemId: number, value: string) {
  emit('moved', props.load.id, itemId, value === 'new' ? null : Number(value))
}

const moveItems = computed(() => [
  ...props.targets.filter(t => t.id !== props.load.id).map(t => ({ value: String(t.id), label: t.label })),
  { value: 'new', label: 'В новый заход' }
])
</script>

<template>
  <UCard :ui="{ body: 'space-y-3 p-3 sm:p-4' }">
    <template #header>
      <div class="flex items-start justify-between gap-2">
        <div>
          <h2 class="font-semibold">
            Заход {{ index + 1 }} · {{ colorLabels[load.color] }}{{ load.bleeds ? ' (линяющее)' : '' }}
          </h2>
          <p class="text-sm text-muted">
            {{ load.machine_name }}
          </p>
        </div>
        <UBadge
          :color="statusColor"
          variant="subtle"
          :label="statusLabels[load.status]"
        />
      </div>
    </template>

    <div class="grid grid-cols-3 gap-2 text-center">
      <div class="rounded-md bg-elevated p-2">
        <div class="text-xs text-muted">
          {{ load.hand_wash ? 'Способ' : 'Программа' }}
        </div>
        <div class="font-semibold">
          {{ load.hand_wash ? 'Руками' : load.program?.name ?? '—' }}
        </div>
      </div>
      <div class="rounded-md bg-elevated p-2">
        <div class="text-xs text-muted">
          Температура
        </div>
        <div class="font-semibold">
          {{ tempLabel(load.temp_c) }}
        </div>
      </div>
      <div class="rounded-md bg-elevated p-2">
        <div class="text-xs text-muted">
          Отжим
        </div>
        <div class="font-semibold">
          {{ load.spin_rpm ? `${load.spin_rpm}` : 'без' }}
        </div>
      </div>
    </div>
    <p class="text-sm">
      Режим: <b>{{ washModeLabels[load.mode].toLowerCase() }}</b>
      <span
        v-if="load.capacity_g"
        class="text-muted"
      > · {{ (load.weight_g / 1000).toFixed(1) }} из {{ (load.capacity_g / 1000).toFixed(1) }} кг</span>
    </p>

    <UAlert
      v-for="w in load.warnings"
      :key="w"
      color="warning"
      variant="subtle"
      icon="i-lucide-triangle-alert"
      :title="w"
    />

    <div>
      <h3 class="mb-1 text-sm font-medium">
        Вещи
      </h3>
      <VueDraggable
        v-model="items"
        tag="ul"
        group="loads"
        :force-fallback="true"
        :disabled="!editable"
        :data-load-id="load.id"
        :animation="150"
        class="min-h-10 space-y-1 rounded-md"
        :class="editable ? 'border border-dashed border-primary p-1' : ''"
        @add="onAdd"
      >
        <li
          v-for="it in items"
          :key="it.id"
          :data-item-id="it.id"
          class="flex items-center gap-2 rounded-md bg-elevated px-2 py-1 text-sm"
          :class="editable ? 'cursor-grab' : ''"
        >
          <UIcon
            v-if="editable"
            name="i-lucide-grip-vertical"
            class="size-4 shrink-0 text-dimmed"
          />
          <span class="min-w-0 flex-1 truncate">
            {{ it.name }}
            <span class="text-muted">· {{ owner(it.owner_id) }}</span>
            <UBadge
              v-if="it.id === load.limiting_item_id && load.items.length > 1"
              size="sm"
              variant="outline"
              label="задаёт режим"
              class="ml-1"
            />
          </span>
          <USelect
            v-if="editable"
            :model-value="undefined"
            :items="moveItems"
            placeholder="Переместить"
            size="xs"
            class="w-32 shrink-0"
            :aria-label="`Переместить ${it.name}`"
            @update:model-value="moveVia(it.id, String($event))"
          />
        </li>
      </VueDraggable>
    </div>

    <div
      v-if="load.pre_treatment.length"
      class="text-sm"
    >
      <h3 class="font-medium">
        Перед стиркой
      </h3>
      <ul class="list-disc pl-5">
        <li
          v-for="s in load.pre_treatment"
          :key="s"
        >
          {{ s }}
        </li>
      </ul>
    </div>
    <div
      v-if="load.detergent.length"
      class="text-sm"
    >
      <h3 class="font-medium">
        Средства
      </h3>
      <ul class="list-disc pl-5">
        <li
          v-for="s in load.detergent"
          :key="s"
        >
          {{ s }}
        </li>
      </ul>
    </div>
    <div
      v-if="load.hand_steps.length"
      class="text-sm"
    >
      <h3 class="font-medium">
        Как стирать руками
      </h3>
      <ol class="list-decimal pl-5">
        <li
          v-for="s in load.hand_steps"
          :key="s"
        >
          {{ s }}
        </li>
      </ol>
    </div>
    <div
      v-else
      class="text-sm"
    >
      <h3 class="font-medium">
        Сушка
      </h3>
      <ul class="list-disc pl-5">
        <li
          v-for="s in load.drying.steps"
          :key="s"
        >
          {{ s }}
        </li>
      </ul>
    </div>
    <p class="rounded-md bg-elevated p-2 text-sm text-toned">
      <UIcon
        name="i-lucide-info"
        class="mr-1 inline size-4 align-text-bottom"
      />{{ load.rationale }}
    </p>

    <template #footer>
      <div class="flex items-center justify-between gap-2">
        <div class="flex gap-1">
          <UButton
            v-if="canCancel(load.status)"
            size="sm"
            color="neutral"
            variant="ghost"
            icon="i-lucide-x"
            label="Отменить"
            @click="emit('cancel')"
          />
          <UButton
            v-if="load.status === 'done' || load.status === 'cancelled'"
            size="sm"
            color="neutral"
            variant="outline"
            icon="i-lucide-archive"
            label="В архив"
            @click="emit('archive')"
          />
          <UButton
            size="sm"
            color="error"
            variant="ghost"
            icon="i-lucide-trash-2"
            :aria-label="`Удалить заход ${index + 1}`"
            @click="emit('remove')"
          />
        </div>
        <UButton
          v-if="next"
          :color="next === 'running' ? 'success' : 'primary'"
          :icon="next === 'running' ? 'i-lucide-play' : 'i-lucide-check'"
          :label="advanceLabel[next]"
          @click="emit('advance')"
        />
      </div>
    </template>
  </UCard>
</template>

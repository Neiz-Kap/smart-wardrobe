<script setup lang="ts">
import { colorLabels, tempLabel, washModeLabels } from '~/utils/labels'

const api = useApi()
const { data: loads } = await useAsyncData('history', () => api.listLoads(true))

const dateFmt = new Intl.DateTimeFormat('ru-RU', { day: 'numeric', month: 'long', hour: '2-digit', minute: '2-digit' })
function when(iso: string) {
  const d = new Date(iso.replace(' ', 'T'))
  return Number.isNaN(d.getTime()) ? iso : dateFmt.format(d)
}
</script>

<template>
  <div class="space-y-4">
    <h1 class="text-2xl font-semibold">
      История стирок
    </h1>
    <p
      v-if="!loads?.length"
      class="text-muted"
    >
      Архив пуст. Готовые заходы можно отправить сюда кнопкой «В архив».
    </p>
    <UCard
      v-for="l in loads ?? []"
      :key="l.id"
      :ui="{ body: 'space-y-1 p-3 sm:p-3' }"
    >
      <div class="flex items-center justify-between gap-2">
        <span class="font-medium">{{ l.hand_wash ? 'Ручная стирка' : l.program?.name ?? l.machine_name }} · {{ tempLabel(l.temp_c) }}, {{ washModeLabels[l.mode].toLowerCase() }}</span>
        <span class="text-xs text-muted">{{ when(l.updated_at) }}</span>
      </div>
      <UBadge
        v-if="l.cancelled"
        color="neutral"
        variant="subtle"
        label="Отменён — вещи вернулись в корзину"
      />
      <p class="text-sm text-muted">
        {{ colorLabels[l.color] }} · {{ l.machine_name }}
      </p>
      <p class="text-sm">
        {{ l.items.map(i => i.name).join(', ') }}
      </p>
    </UCard>
  </div>
</template>

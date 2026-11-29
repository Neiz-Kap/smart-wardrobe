<script setup lang="ts">
import type { Item } from '~/utils/types'
import { colorLabels, stateLabels, tempLabel, washModeLabels } from '~/utils/labels'

const props = defineProps<{ item: Item, owner: string }>()
defineEmits<{ wear: [], dirty: [] }>()

const stateColor = computed(() => {
  switch (props.item.state) {
    case 'dirty': return 'warning'
    case 'in_load': return 'info'
    default: return 'success'
  }
})
</script>

<template>
  <UCard :ui="{ body: 'p-3 sm:p-3' }">
    <div class="flex gap-3">
      <NuxtLink
        :to="`/items/${item.id}`"
        class="shrink-0"
        :aria-label="`Открыть ${item.name}`"
      >
        <img
          v-if="item.photo_url"
          :src="item.photo_url"
          :alt="item.name"
          class="size-20 rounded-md object-cover"
          loading="lazy"
        >
        <div
          v-else
          class="flex size-20 items-center justify-center rounded-md bg-elevated"
        >
          <UIcon
            name="i-lucide-shirt"
            class="size-8 text-dimmed"
          />
        </div>
      </NuxtLink>
      <div class="min-w-0 flex-1 space-y-1">
        <div class="flex items-start justify-between gap-2">
          <NuxtLink
            :to="`/items/${item.id}`"
            class="truncate font-medium"
          >
            {{ item.name }}
          </NuxtLink>
          <UBadge
            :color="stateColor"
            variant="subtle"
            :label="stateLabels[item.state]"
            class="shrink-0"
          />
        </div>
        <p class="text-sm text-muted">
          {{ owner }} · {{ colorLabels[item.color] }} · {{ tempLabel(item.care_label.wash.max_temp_c) }}, {{ washModeLabels[item.care_label.wash.mode].toLowerCase() }}
        </p>
        <p class="text-xs text-dimmed">
          Надето {{ item.wear_count }} из {{ item.wears_before_wash }}
        </p>
        <div
          v-if="item.state !== 'in_load'"
          class="flex flex-wrap gap-2 pt-1"
        >
          <UButton
            size="sm"
            icon="i-lucide-shirt"
            label="Надел"
            :disabled="item.state === 'dirty'"
            @click="$emit('wear')"
          />
          <UButton
            size="sm"
            color="neutral"
            variant="outline"
            icon="i-lucide-shopping-basket"
            label="В грязное"
            :disabled="item.state === 'dirty'"
            @click="$emit('dirty')"
          />
        </div>
      </div>
    </div>
  </UCard>
</template>

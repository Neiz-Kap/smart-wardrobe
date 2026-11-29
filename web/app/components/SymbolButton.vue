<script setup lang="ts">
defineProps<{ selected: boolean, label: string }>()
defineEmits<{ select: [] }>()
</script>

<template>
  <UButton
    :variant="selected ? 'soft' : 'outline'"
    :color="selected ? 'primary' : 'neutral'"
    :aria-pressed="selected"
    class="h-auto min-w-20 flex-col gap-1 px-2 py-2 text-xs"
    @click="$emit('select')"
  >
    <slot />
    <span class="leading-tight">{{ label }}</span>
  </UButton>
</template>

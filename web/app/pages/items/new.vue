<script setup lang="ts">
import type { Item } from '~/utils/types'

const notify = useNotify()

async function saved(it: Item) {
  notify.ok(`«${it.name}» добавлена`)
  await navigateTo('/')
}
</script>

<template>
  <div class="space-y-4">
    <div class="flex items-center gap-2">
      <UButton
        to="/"
        icon="i-lucide-chevron-left"
        color="neutral"
        variant="ghost"
        aria-label="Назад"
      />
      <h1 class="text-2xl font-semibold">
        Новая вещь
      </h1>
    </div>
    <ItemForm @saved="saved" />
  </div>
</template>

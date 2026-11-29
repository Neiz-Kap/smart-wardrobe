<script setup lang="ts">
import type { Item } from '~/utils/types'

const route = useRoute()
const api = useApi()
const notify = useNotify()
const id = Number(route.params.id)

const { data: item, error } = await useAsyncData(`item-${id}`, () => api.getItem(id))

async function saved(it: Item) {
  notify.ok(`«${it.name}» сохранена`)
  await navigateTo('/')
}

async function remove() {
  if (!item.value || !window.confirm(`Удалить «${item.value.name}»?`)) return
  try {
    await api.deleteItem(id)
    notify.ok('Вещь удалена')
    await navigateTo('/')
  } catch (e) {
    notify.fail(e)
  }
}
</script>

<template>
  <div class="space-y-4">
    <div class="flex items-center justify-between gap-2">
      <div class="flex items-center gap-2">
        <UButton
          to="/"
          icon="i-lucide-chevron-left"
          color="neutral"
          variant="ghost"
          aria-label="Назад"
        />
        <h1 class="text-2xl font-semibold">
          Вещь
        </h1>
      </div>
      <UButton
        v-if="item"
        icon="i-lucide-trash-2"
        color="error"
        variant="ghost"
        label="Удалить"
        :disabled="item.state === 'in_load'"
        @click="remove"
      />
    </div>
    <UAlert
      v-if="error"
      color="error"
      title="Вещь не найдена"
    />
    <ItemForm
      v-else-if="item"
      :item="item"
      @saved="saved"
    />
  </div>
</template>

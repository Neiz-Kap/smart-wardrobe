<script setup lang="ts">
const route = useRoute()
const session = useSession()

const nav = [
  { to: '/', label: 'Гардероб', icon: 'i-lucide-shirt' },
  { to: '/basket', label: 'Корзина', icon: 'i-lucide-shopping-basket' },
  { to: '/loads', label: 'Заходы', icon: 'i-lucide-washing-machine' },
  { to: '/machines', label: 'Машинки', icon: 'i-lucide-settings-2' },
  { to: '/household', label: 'Дом', icon: 'i-lucide-house' }
]

function active(to: string) {
  return to === '/' ? route.path === '/' || route.path.startsWith('/items') : route.path.startsWith(to)
}
</script>

<template>
  <div class="min-h-dvh pb-20">
    <main class="mx-auto w-full max-w-3xl px-3 pt-4 sm:px-4">
      <UAlert
        v-if="session.offline.value"
        class="mb-4"
        color="warning"
        icon="i-lucide-wifi-off"
        title="Нет связи с сервером"
        description="Приложение открыто из кэша. Данные появятся, когда телефон снова будет в домашней сети."
        :actions="[{ label: 'Повторить', onClick: () => reloadNuxtApp() }]"
      />
      <slot />
    </main>
    <nav
      class="fixed inset-x-0 bottom-0 z-20 border-t border-default bg-default/95 backdrop-blur"
      aria-label="Основная навигация"
    >
      <ul class="mx-auto grid max-w-3xl grid-cols-5">
        <li
          v-for="item in nav"
          :key="item.to"
        >
          <NuxtLink
            :to="item.to"
            class="flex flex-col items-center gap-0.5 py-2 text-xs"
            :class="active(item.to) ? 'text-primary' : 'text-muted'"
            :aria-current="active(item.to) ? 'page' : undefined"
          >
            <UIcon
              :name="item.icon"
              class="size-6"
            />
            {{ item.label }}
          </NuxtLink>
        </li>
      </ul>
    </nav>
  </div>
</template>

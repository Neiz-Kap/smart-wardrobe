<script setup lang="ts">
const api = useApi()
const session = useSession()
const notify = useNotify()
const route = useRoute()

const inviteUrl = ref('')
const busy = ref(false)
const copied = ref(false)

async function createInvite() {
  const me = session.me.value
  if (!me) return
  busy.value = true
  try {
    const inv = await api.createInvite(me.household.id)
    inviteUrl.value = `${window.location.origin}${inv.path}`
  } catch (e) {
    notify.fail(e)
  } finally {
    busy.value = false
  }
}

async function copy() {
  try {
    await navigator.clipboard.writeText(inviteUrl.value)
    copied.value = true
    notify.ok('Ссылка скопирована')
  } catch {
    notify.fail(new Error('Не удалось скопировать — выделите ссылку и скопируйте вручную'))
  }
}

async function logout() {
  await session.logout()
  await navigateTo('/welcome')
}
</script>

<template>
  <div
    v-if="session.me.value"
    class="space-y-4"
  >
    <h1 class="text-2xl font-semibold">
      {{ session.me.value.household.name }}
    </h1>
    <UAlert
      v-if="route.query.welcome"
      color="success"
      icon="i-lucide-sparkles"
      title="Домохозяйство создано"
      description="Пригласите второго участника по ссылке, затем добавьте вещи и машинку."
    />
    <UCard>
      <template #header>
        <div class="flex items-center gap-2 font-medium">
          <UIcon
            name="i-lucide-users"
            class="size-5"
          />
          Участники
        </div>
      </template>
      <ul class="space-y-1">
        <li
          v-for="m in session.me.value.members"
          :key="m.id"
          class="flex items-center justify-between"
        >
          <span>{{ m.display_name }}</span>
          <UBadge
            v-if="m.id === session.me.value.user.id"
            variant="subtle"
            label="это вы"
          />
        </li>
      </ul>
    </UCard>
    <UCard>
      <template #header>
        <div class="flex items-center gap-2 font-medium">
          <UIcon
            name="i-lucide-link"
            class="size-5"
          />
          Пригласить участника
        </div>
      </template>
      <div class="space-y-3">
        <p class="text-sm text-muted">
          Ссылка одноразовая и действует 7 дней. Отправьте её в мессенджере.
        </p>
        <div
          v-if="inviteUrl"
          class="flex gap-2"
        >
          <UInput
            :model-value="inviteUrl"
            readonly
            class="min-w-0 flex-1"
            aria-label="Ссылка-приглашение"
          />
          <UButton
            :icon="copied ? 'i-lucide-check' : 'i-lucide-copy'"
            :label="copied ? 'Скопировано' : 'Копировать'"
            @click="copy"
          />
        </div>
        <UButton
          v-else
          icon="i-lucide-link"
          label="Создать ссылку-приглашение"
          :loading="busy"
          @click="createInvite"
        />
      </div>
    </UCard>
    <div class="flex flex-wrap gap-2">
      <UButton
        to="/history"
        icon="i-lucide-history"
        color="neutral"
        variant="outline"
        label="История стирок"
      />
      <UButton
        icon="i-lucide-log-out"
        color="neutral"
        variant="ghost"
        label="Выйти"
        @click="logout"
      />
    </div>
  </div>
</template>

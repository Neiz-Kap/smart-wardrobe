<script setup lang="ts">
definePageMeta({ layout: 'bare' })

const route = useRoute()
const api = useApi()
const session = useSession()
const notify = useNotify()

const token = computed(() => String(route.params.token))
const displayName = ref('')
const busy = ref(false)

const { data: info, error } = await useAsyncData(`invite-${token.value}`, () => api.inviteInfo(token.value))

async function accept() {
  busy.value = true
  try {
    session.set(await api.acceptInvite(token.value, displayName.value.trim()))
    notify.ok('Добро пожаловать!')
    await navigateTo('/')
  } catch (e) {
    notify.fail(e)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <div class="space-y-6">
    <UAlert
      v-if="session.me.value"
      color="warning"
      icon="i-lucide-info"
      title="Вы уже вошли"
      :description="`Сейчас вы — ${session.me.value.user.display_name} в «${session.me.value.household.name}». Приняв приглашение, вы войдёте как новый участник.`"
    />
    <UAlert
      v-if="error"
      color="error"
      icon="i-lucide-circle-alert"
      title="Приглашение недействительно"
      description="Ссылка устарела или уже использована. Попросите прислать новую."
    />
    <UCard v-else-if="info">
      <form
        class="space-y-4"
        @submit.prevent="accept"
      >
        <h1 class="text-xl font-semibold">
          Приглашение в «{{ info.household.name }}»
        </h1>
        <UFormField
          label="Как вас зовут?"
          required
        >
          <UInput
            v-model="displayName"
            placeholder="Например, Лия"
            class="w-full"
            :maxlength="40"
          />
        </UFormField>
        <UButton
          type="submit"
          block
          size="lg"
          :loading="busy"
          :disabled="!displayName.trim()"
          label="Присоединиться"
        />
      </form>
    </UCard>
  </div>
</template>

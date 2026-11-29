<script setup lang="ts">
definePageMeta({ layout: 'bare' })

const api = useApi()
const session = useSession()
const notify = useNotify()

const displayName = ref('')
const householdName = ref('')
const busy = ref(false)

async function submit() {
  if (!displayName.value.trim()) return
  busy.value = true
  try {
    session.set(await api.createHousehold(displayName.value.trim(), householdName.value.trim()))
    await navigateTo('/household?welcome=1')
  } catch (e) {
    notify.fail(e)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <div class="space-y-6">
    <div class="space-y-2 text-center">
      <UIcon
        name="i-lucide-washing-machine"
        class="size-12 text-primary"
      />
      <h1 class="text-2xl font-semibold">
        Умная стирка
      </h1>
      <p class="text-muted">
        Приложение само решит, что с чем и как стирать. Вам останется следовать инструкции.
      </p>
    </div>
    <UCard>
      <form
        class="space-y-4"
        @submit.prevent="submit"
      >
        <UFormField
          label="Как вас зовут?"
          required
        >
          <UInput
            v-model="displayName"
            placeholder="Например, Иван"
            autocomplete="given-name"
            class="w-full"
            :maxlength="40"
          />
        </UFormField>
        <UFormField
          label="Название домохозяйства"
          help="Можно оставить пустым — будет «Наш дом»"
        >
          <UInput
            v-model="householdName"
            placeholder="Наш дом"
            class="w-full"
            :maxlength="60"
          />
        </UFormField>
        <UButton
          type="submit"
          block
          size="lg"
          :loading="busy"
          :disabled="!displayName.trim()"
          label="Создать домохозяйство"
        />
      </form>
    </UCard>
    <p class="text-center text-sm text-muted">
      Вас пригласили? Откройте ссылку-приглашение, которую вам прислали.
    </p>
  </div>
</template>

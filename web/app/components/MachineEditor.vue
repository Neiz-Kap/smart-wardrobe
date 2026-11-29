<script setup lang="ts">
import type { Machine, MachineInput, ProgramInput, ProgramMode } from '~/utils/types'
import { options, programModeLabels } from '~/utils/labels'

const props = defineProps<{ machine?: Machine }>()
const emit = defineEmits<{ save: [input: MachineInput], cancel: [] }>()

const handWash = computed(() => props.machine?.is_hand_wash ?? false)
const name = ref(props.machine?.name ?? '')
const capacity = ref(props.machine?.capacity_kg ?? 6)
const programs = ref<ProgramInput[]>((props.machine?.programs ?? []).map(p => ({
  name: p.name, max_temp_c: p.max_temp_c, max_spin: p.max_spin, mode: p.mode, has_prewash: p.has_prewash
})))

const modeItems = options(programModeLabels)

function addProgram() {
  programs.value.push({ name: '', max_temp_c: 40, max_spin: 800, mode: 'normal' as ProgramMode, has_prewash: false })
}

function submit() {
  emit('save', {
    name: name.value.trim(),
    capacity_kg: Number(capacity.value),
    programs: handWash.value ? [] : programs.value.map(p => ({ ...p, name: p.name.trim(), max_temp_c: Number(p.max_temp_c), max_spin: Number(p.max_spin) }))
  })
}
</script>

<template>
  <form
    class="space-y-3"
    novalidate
    @submit.prevent="submit"
  >
    <div class="grid grid-cols-3 gap-2">
      <UFormField
        label="Название"
        class="col-span-2"
      >
        <UInput
          v-model="name"
          class="w-full"
          placeholder="Например, Bosch"
          :maxlength="60"
        />
      </UFormField>
      <UFormField :label="handWash ? 'Таз, кг' : 'Загрузка, кг'">
        <UInput
          v-model.number="capacity"
          type="number"
          inputmode="decimal"
          class="w-full"
        />
      </UFormField>
    </div>
    <div
      v-if="!handWash"
      class="space-y-2"
    >
      <h3 class="text-sm font-medium">
        Программы
      </h3>
      <p
        v-if="!programs.length"
        class="text-sm text-muted"
      >
        Программ пока нет — добавьте вручную или примените типовой набор.
      </p>
      <div
        v-for="(p, i) in programs"
        :key="i"
        class="space-y-2 rounded-md border border-default p-2"
      >
        <div class="flex gap-2">
          <UInput
            v-model="p.name"
            class="min-w-0 flex-1"
            placeholder="Название программы"
            :aria-label="`Программа ${i + 1}: название`"
          />
          <UButton
            icon="i-lucide-trash-2"
            color="error"
            variant="ghost"
            :aria-label="`Удалить программу ${i + 1}`"
            @click="programs.splice(i, 1)"
          />
        </div>
        <div class="grid grid-cols-3 gap-2">
          <UFormField label="Макс. °C">
            <UInput
              v-model.number="p.max_temp_c"
              type="number"
              inputmode="numeric"
              class="w-full"
            />
          </UFormField>
          <UFormField label="Отжим">
            <UInput
              v-model.number="p.max_spin"
              type="number"
              inputmode="numeric"
              class="w-full"
            />
          </UFormField>
          <UFormField label="Режим">
            <USelect
              v-model="p.mode"
              :items="modeItems"
              class="w-full"
            />
          </UFormField>
        </div>
        <UCheckbox
          v-model="p.has_prewash"
          label="Есть предстирка"
        />
      </div>
      <UButton
        icon="i-lucide-plus"
        color="neutral"
        variant="outline"
        size="sm"
        label="Добавить программу"
        @click="addProgram"
      />
    </div>
    <div class="flex justify-end gap-2">
      <UButton
        color="neutral"
        variant="ghost"
        label="Отмена"
        @click="emit('cancel')"
      />
      <UButton
        type="submit"
        icon="i-lucide-check"
        label="Сохранить"
        :disabled="!name.trim()"
      />
    </div>
  </form>
</template>

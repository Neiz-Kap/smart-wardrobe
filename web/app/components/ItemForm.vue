<script setup lang="ts">
import type { CareLabel, CareMethod, Category, ColorGroup, Fabric, Item, ItemInput } from '~/utils/types'
import { colorLabels, fabricLabels, methodLabels, options } from '~/utils/labels'

const props = defineProps<{ item?: Item }>()
const emit = defineEmits<{ saved: [item: Item] }>()

const api = useApi()
const session = useSession()
const notify = useNotify()
const { data: catalog } = await useCatalog()

const steps = ['Основное', 'Цвет и ткань', 'Бирка', 'Фото'] as const
const current = ref(0)
const busy = ref(false)

const swatches: Record<ColorGroup, string> = {
  white: '#ffffff',
  light: '#e7dcc8',
  dark: '#1f2937',
  colored: 'linear-gradient(135deg, #ef4444, #f59e0b, #10b981, #3b82f6)'
}

const lenientLabel: CareLabel = {
  wash: { max_temp_c: 40, mode: 'normal' },
  bleach: 'non_chlorine',
  dry: { tumble: 'low', natural: 'line', shade: false },
  iron_max: 2,
  professional: { dry_clean_allowed: true, wet_clean_allowed: true }
}

const form = reactive({
  name: props.item?.name ?? '',
  owner_id: props.item?.owner_id ?? session.me.value?.user.id ?? 0,
  source_url: props.item?.source_url ?? '',
  category: (props.item?.category ?? 'tshirt') as Category,
  color: (props.item?.color ?? 'dark') as ColorGroup,
  fabric: (props.item?.fabric ?? 'cotton') as Fabric,
  has_print: props.item?.has_print ?? false,
  bleeds: props.item?.bleeds ?? false,
  wears_before_wash: props.item?.wears_before_wash ?? 1,
  weight_g: props.item?.weight_g ?? 200,
  care_method: (props.item?.care_method ?? 'machine') as CareMethod,
  care_label: (props.item?.care_label ?? lenientLabel) as CareLabel,
  dirty: false
})

// Fields the user changed by hand are not overwritten by category defaults.
const touched = reactive({ wears: !!props.item, weight: !!props.item, method: !!props.item, label: !!props.item })

function applyDefaults() {
  const cat = catalog.value?.categories.find(c => c.category === form.category)
  if (!cat) return
  if (!touched.wears) form.wears_before_wash = cat.wears_before_wash
  if (!touched.weight) form.weight_g = cat.weight_g
  if (!touched.method) form.care_method = cat.care_method
  const label = catalog.value?.fabric_defaults[form.category]?.[form.fabric]
  if (!touched.label && label) form.care_label = label
}

watch(() => [form.category, form.fabric, catalog.value], applyDefaults, { immediate: true })

const categoryItems = computed(() => (catalog.value?.categories ?? []).map(c => ({ value: c.category, label: c.name_ru })))
const ownerItems = computed(() => (session.me.value?.members ?? []).map(m => ({ value: m.id, label: m.display_name })))
const fabricItems = computed(() => options(fabricLabels))
const methodItems = computed(() => options(methodLabels))

const photoFile = ref<File | null>(null)
const photoPreview = ref(props.item?.photo_url ?? '')

function onPhoto(e: Event) {
  const file = (e.target as HTMLInputElement).files?.[0]
  if (!file) return
  if (file.size > 5 * 1024 * 1024) {
    notify.fail(new Error('Фото больше 5 МБ'))
    return
  }
  photoFile.value = file
  photoPreview.value = URL.createObjectURL(file)
}

const canSave = computed(() => form.name.trim().length > 0)

function payload(): ItemInput {
  return {
    name: form.name.trim(),
    owner_id: form.owner_id,
    source_url: form.source_url.trim(),
    category: form.category,
    color: form.color,
    fabric: form.fabric,
    has_print: form.has_print,
    bleeds: form.bleeds,
    wears_before_wash: form.wears_before_wash,
    weight_g: form.weight_g,
    care_method: form.care_method,
    care_label: form.care_label,
    state: props.item ? undefined : (form.dirty ? 'dirty' : 'clean')
  }
}

async function save() {
  if (!canSave.value) {
    current.value = 0
    notify.fail(new Error('Укажите название вещи'))
    return
  }
  busy.value = true
  try {
    let saved = props.item
      ? await api.updateItem(props.item.id, payload())
      : await api.createItem(payload())
    if (photoFile.value) saved = await api.uploadPhoto(saved.id, photoFile.value)
    emit('saved', saved)
  } catch (e) {
    notify.fail(e)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <form
    class="space-y-4"
    novalidate
    @submit.prevent="save"
  >
    <ol
      class="grid grid-cols-4 gap-1 text-center text-xs"
      aria-label="Шаги"
    >
      <li
        v-for="(title, i) in steps"
        :key="title"
      >
        <button
          type="button"
          class="w-full border-b-2 pb-1"
          :class="i === current ? 'border-primary font-semibold text-primary' : 'border-default text-muted'"
          :aria-current="i === current ? 'step' : undefined"
          @click="current = i"
        >
          {{ i + 1 }}. {{ title }}
        </button>
      </li>
    </ol>

    <div
      v-show="current === 0"
      class="space-y-4"
    >
      <UFormField
        label="Название"
        required
      >
        <UInput
          v-model="form.name"
          placeholder="Например, чёрное поло FILA"
          class="w-full"
          :maxlength="80"
        />
      </UFormField>
      <UFormField label="Категория">
        <USelect
          v-model="form.category"
          :items="categoryItems"
          class="w-full"
        />
      </UFormField>
      <UFormField label="Чья вещь">
        <USelect
          v-model="form.owner_id"
          :items="ownerItems"
          class="w-full"
        />
      </UFormField>
      <div class="grid grid-cols-2 gap-3">
        <UFormField
          label="Носок до стирки"
          help="По умолчанию — по категории"
        >
          <UInput
            v-model.number="form.wears_before_wash"
            type="number"
            inputmode="numeric"
            min="1"
            max="100"
            class="w-full"
            @update:model-value="touched.wears = true"
          />
        </UFormField>
        <UFormField label="Вес, г">
          <UInput
            v-model.number="form.weight_g"
            type="number"
            inputmode="numeric"
            min="1"
            max="20000"
            class="w-full"
            @update:model-value="touched.weight = true"
          />
        </UFormField>
      </div>
      <UFormField label="Как ухаживать">
        <USelect
          v-model="form.care_method"
          :items="methodItems"
          class="w-full"
          @update:model-value="touched.method = true"
        />
      </UFormField>
      <UFormField label="Ссылка на магазин (необязательно)">
        <UInput
          v-model="form.source_url"
          type="url"
          placeholder="Адрес страницы товара"
          class="w-full"
        />
      </UFormField>
      <UCheckbox
        v-if="!props.item"
        v-model="form.dirty"
        label="Сразу положить в грязное"
      />
    </div>

    <div
      v-show="current === 1"
      class="space-y-4"
    >
      <UFormField label="Цвет">
        <div class="grid grid-cols-2 gap-2 sm:grid-cols-4">
          <button
            v-for="(text, c) in colorLabels"
            :key="c"
            type="button"
            class="flex items-center gap-2 rounded-md border p-2 text-left"
            :class="form.color === c ? 'border-primary ring-2 ring-primary' : 'border-default'"
            :aria-pressed="form.color === c"
            @click="form.color = c"
          >
            <span
              class="size-6 rounded-full border border-default"
              :style="{ background: swatches[c] }"
            />
            {{ text }}
          </button>
        </div>
      </UFormField>
      <UFormField label="Основная ткань">
        <USelect
          v-model="form.fabric"
          :items="fabricItems"
          class="w-full"
        />
      </UFormField>
      <USwitch
        v-model="form.has_print"
        label="Есть принт, нашивка или логотип"
        description="Вывернем наизнанку и не будем сушить в машине"
      />
      <USwitch
        v-model="form.bleeds"
        label="Может линять"
        description="Новая яркая или тёмная вещь, которая красит воду"
      />
    </div>

    <div v-show="current === 2">
      <CareLabelEditor
        v-model="form.care_label"
        @update:model-value="touched.label = true"
      />
    </div>

    <div
      v-show="current === 3"
      class="space-y-3"
    >
      <p class="text-sm text-muted">
        Фото поможет узнать вещь в списке. Можно пропустить.
      </p>
      <img
        v-if="photoPreview"
        :src="photoPreview"
        alt="Фото вещи"
        class="aspect-square w-full max-w-xs rounded-lg object-cover"
      >
      <label class="inline-flex cursor-pointer items-center gap-2 rounded-md border border-default px-3 py-2">
        <UIcon
          name="i-lucide-camera"
          class="size-5"
        />
        {{ photoPreview ? 'Заменить фото' : 'Сделать или выбрать фото' }}
        <input
          type="file"
          accept="image/jpeg,image/png,image/webp"
          capture="environment"
          class="sr-only"
          @change="onPhoto"
        >
      </label>
    </div>

    <div class="flex items-center justify-between gap-2 pt-2">
      <UButton
        v-if="current > 0"
        color="neutral"
        variant="ghost"
        icon="i-lucide-chevron-left"
        label="Назад"
        @click="current--"
      />
      <span v-else />
      <div class="flex gap-2">
        <UButton
          v-if="current < steps.length - 1"
          color="neutral"
          variant="outline"
          trailing-icon="i-lucide-chevron-right"
          label="Далее"
          @click="current++"
        />
        <UButton
          type="submit"
          icon="i-lucide-check"
          :loading="busy"
          :disabled="!canSave"
          label="Сохранить"
        />
      </div>
    </div>
  </form>
</template>

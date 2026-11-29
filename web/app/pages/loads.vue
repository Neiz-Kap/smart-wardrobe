<script setup lang="ts">
import { VueDraggable } from 'vue-draggable-plus'
import type { Item, NotWashable } from '~/utils/types'
import { colorLabels } from '~/utils/labels'

const session = useSession()
const notify = useNotify()
const store = useLoads()
const notWashable = useState<NotWashable[]>('not-washable', () => [])

const editing = ref(false)
const newLoadDrop = ref<Item[]>([])

await store.load()

const targets = computed(() => store.loads.value
  .filter(l => l.status === 'created')
  .map(l => ({ id: l.id, label: `Заход ${store.loads.value.indexOf(l) + 1} (${colorLabels[l.color].toLowerCase()})` })))

async function moved(from: number, itemId: number, to: number | null) {
  const res = await store.move(from, itemId, to)
  newLoadDrop.value = []
  if (!res) {
    notify.fail(new Error(store.error.value ?? 'Не удалось переместить'))
    return
  }
  for (const c of res.conflicts) notify.fail(new Error(c))
}

function onNewLoadAdd(evt: { item: HTMLElement, from: HTMLElement }) {
  moved(Number(evt.from.dataset.loadId), Number(evt.item.dataset.itemId), null)
}

async function run(action: () => Promise<unknown>, ok: string) {
  const res = await action()
  if (res) notify.ok(ok)
  else if (store.error.value) notify.fail(new Error(store.error.value))
}

function remove(id: number) {
  if (!window.confirm('Удалить заход? Вещи из него будут считаться чистыми.')) return
  run(() => store.remove(id), 'Заход удалён')
}
</script>

<template>
  <div class="space-y-4 pb-16">
    <h1 class="text-2xl font-semibold">
      Заходы
    </h1>

    <UCard
      v-if="notWashable.length"
      :ui="{ body: 'space-y-2' }"
    >
      <template #header>
        <div class="flex items-center justify-between gap-2">
          <h2 class="flex items-center gap-2 font-medium">
            <UIcon
              name="i-lucide-circle-alert"
              class="size-5 text-warning"
            />
            Не стирать
          </h2>
          <UButton
            size="xs"
            color="neutral"
            variant="ghost"
            icon="i-lucide-x"
            aria-label="Скрыть"
            @click="notWashable = []"
          />
        </div>
      </template>
      <div
        v-for="nw in notWashable"
        :key="nw.item_id"
        class="text-sm"
      >
        <b>{{ nw.name }}</b> — {{ nw.recommendation }}
      </div>
    </UCard>

    <div
      v-if="!store.loads.value.length"
      class="space-y-3 rounded-lg border border-dashed border-default p-6 text-center"
    >
      <UIcon
        name="i-lucide-washing-machine"
        class="size-10 text-dimmed"
      />
      <p class="text-muted">
        Заходов нет. Соберите корзину и нажмите «Разбить на заходы».
      </p>
      <UButton
        to="/basket"
        label="В корзину"
        variant="outline"
      />
    </div>

    <LoadCard
      v-for="(l, i) in store.loads.value"
      :key="l.id"
      :load="l"
      :index="i"
      :editing="editing"
      :targets="targets"
      :owner="session.memberName"
      @moved="moved"
      @advance="run(() => store.advance(l.id), 'Статус обновлён')"
      @cancel="run(() => store.setStatus(l.id, 'cancelled'), 'Заход отменён, вещи вернулись в корзину')"
      @archive="run(() => store.archive(l.id), 'Заход перенесён в историю')"
      @remove="remove(l.id)"
    />

    <VueDraggable
      v-if="editing && targets.length"
      v-model="newLoadDrop"
      tag="div"
      group="loads"
      :force-fallback="true"
      class="rounded-lg border-2 border-dashed border-default p-6 text-center text-sm text-muted"
      @add="onNewLoadAdd"
    >
      Перетащите сюда, чтобы создать новый заход
    </VueDraggable>

    <div
      v-if="store.loads.value.length"
      class="fixed inset-x-0 bottom-16 z-10 mx-auto flex max-w-3xl px-3"
    >
      <UButton
        :icon="editing ? 'i-lucide-check' : 'i-lucide-pencil'"
        :label="editing ? 'Готово' : 'Редактировать'"
        :color="editing ? 'primary' : 'neutral'"
        :variant="editing ? 'solid' : 'outline'"
        class="shadow-lg"
        @click="editing = !editing"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import type { Bleach, CareLabel, NaturalDry, Tumble, WashMode } from '~/utils/types'
import {
  bleachLabels, ironLabels, naturalLabels, tempLabel, tumbleLabels, washModeLabels, washTemps
} from '~/utils/labels'

const label = defineModel<CareLabel>({ required: true })

const modes: WashMode[] = ['normal', 'mild', 'very_mild', 'hand', 'do_not_wash']
const bleaches: Bleach[] = ['any', 'non_chlorine', 'none']
const tumbles: Tumble[] = ['normal', 'low', 'none']
const naturals: NaturalDry[] = ['line', 'drip', 'flat']

function update(fn: (l: CareLabel) => void) {
  const next: CareLabel = JSON.parse(JSON.stringify(label.value))
  fn(next)
  if (next.wash.mode === 'do_not_wash') next.wash.max_temp_c = 0
  if (next.wash.max_temp_c === 0) next.wash.mode = 'do_not_wash'
  label.value = next
}

function setTemp(t: number) {
  update((l) => {
    l.wash.max_temp_c = t
    if (t > 0 && l.wash.mode === 'do_not_wash') l.wash.mode = 'normal'
  })
}

function setMode(m: WashMode) {
  update((l) => {
    l.wash.mode = m
    if (m !== 'do_not_wash' && l.wash.max_temp_c === 0) l.wash.max_temp_c = 30
  })
}
</script>

<template>
  <div class="space-y-5">
    <p class="text-sm text-muted">
      Найдите бирку на вещи и нажмите на такие же значки. Если сомневаетесь — оставьте предложенные.
    </p>
    <section class="space-y-2">
      <h3 class="font-medium">
        Стирка: максимальная температура
      </h3>
      <div class="flex flex-wrap gap-2">
        <SymbolButton
          v-for="t in washTemps"
          :key="t"
          :selected="label.wash.max_temp_c === t"
          :label="tempLabel(t)"
          @select="setTemp(t)"
        >
          <CareSymbol
            kind="wash"
            :temp="t"
            mode="normal"
          />
        </SymbolButton>
      </div>
    </section>
    <section class="space-y-2">
      <h3 class="font-medium">
        Стирка: режим (черточки под тазиком)
      </h3>
      <div class="flex flex-wrap gap-2">
        <SymbolButton
          v-for="m in modes"
          :key="m"
          :selected="label.wash.mode === m"
          :label="washModeLabels[m]"
          @select="setMode(m)"
        >
          <CareSymbol
            kind="wash"
            :temp="m === 'do_not_wash' ? 0 : label.wash.max_temp_c || 30"
            :mode="m"
          />
        </SymbolButton>
      </div>
    </section>
    <section class="space-y-2">
      <h3 class="font-medium">
        Отбеливание (треугольник)
      </h3>
      <div class="flex flex-wrap gap-2">
        <SymbolButton
          v-for="b in bleaches"
          :key="b"
          :selected="label.bleach === b"
          :label="bleachLabels[b]"
          @select="update(l => { l.bleach = b })"
        >
          <CareSymbol
            kind="bleach"
            :value="b"
          />
        </SymbolButton>
      </div>
    </section>
    <section class="space-y-2">
      <h3 class="font-medium">
        Сушильная машина (круг в квадрате)
      </h3>
      <div class="flex flex-wrap gap-2">
        <SymbolButton
          v-for="t in tumbles"
          :key="t"
          :selected="label.dry.tumble === t"
          :label="tumbleLabels[t]"
          @select="update(l => { l.dry.tumble = t })"
        >
          <CareSymbol
            kind="tumble"
            :value="t"
          />
        </SymbolButton>
      </div>
    </section>
    <section class="space-y-2">
      <h3 class="font-medium">
        Естественная сушка (квадрат)
      </h3>
      <div class="flex flex-wrap gap-2">
        <SymbolButton
          v-for="n in naturals"
          :key="n"
          :selected="label.dry.natural === n"
          :label="naturalLabels[n]"
          @select="update(l => { l.dry.natural = n })"
        >
          <CareSymbol
            kind="natural"
            :value="n"
          />
        </SymbolButton>
        <SymbolButton
          :selected="label.dry.shade"
          label="В тени"
          @select="update(l => { l.dry.shade = !l.dry.shade })"
        >
          <CareSymbol
            kind="natural"
            :value="label.dry.natural"
            shade
          />
        </SymbolButton>
      </div>
    </section>
    <section class="space-y-2">
      <h3 class="font-medium">
        Глажка (точки на утюге)
      </h3>
      <div class="flex flex-wrap gap-2">
        <SymbolButton
          v-for="(text, level) in ironLabels"
          :key="level"
          :selected="label.iron_max === level"
          :label="text"
          @select="update(l => { l.iron_max = level })"
        >
          <CareSymbol
            kind="iron"
            :value="level"
          />
        </SymbolButton>
      </div>
    </section>
    <section class="space-y-2">
      <h3 class="font-medium">
        Профессиональная чистка (круг)
      </h3>
      <div class="flex flex-wrap gap-2">
        <SymbolButton
          :selected="label.professional.dry_clean_allowed"
          :label="label.professional.dry_clean_allowed ? 'Химчистка можно' : 'Химчистка нельзя'"
          @select="update(l => { l.professional.dry_clean_allowed = !l.professional.dry_clean_allowed })"
        >
          <CareSymbol
            kind="pro"
            letter="P"
            :allowed="label.professional.dry_clean_allowed"
          />
        </SymbolButton>
        <SymbolButton
          :selected="label.professional.wet_clean_allowed"
          :label="label.professional.wet_clean_allowed ? 'Аквачистка можно' : 'Аквачистка нельзя'"
          @select="update(l => { l.professional.wet_clean_allowed = !l.professional.wet_clean_allowed })"
        >
          <CareSymbol
            kind="pro"
            letter="W"
            :allowed="label.professional.wet_clean_allowed"
          />
        </SymbolButton>
      </div>
    </section>
  </div>
</template>

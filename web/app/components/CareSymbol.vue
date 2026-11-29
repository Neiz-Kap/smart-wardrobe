<script setup lang="ts">
// Simplified ISO 3758 / GINETEX care symbols drawn as inline SVG.
type Props
  = | { kind: 'wash', temp: number, mode: string }
    | { kind: 'bleach', value: string }
    | { kind: 'tumble', value: string }
    | { kind: 'natural', value: string, shade?: boolean }
    | { kind: 'iron', value: number }
    | { kind: 'pro', letter: 'P' | 'W', allowed: boolean }

const props = defineProps<Props>()

const crossed = computed(() => {
  switch (props.kind) {
    case 'wash': return props.mode === 'do_not_wash' || props.temp <= 0
    case 'bleach': return props.value === 'none'
    case 'tumble': return props.value === 'none'
    case 'iron': return props.value === 0
    case 'pro': return !props.allowed
    default: return false
  }
})

const washText = computed(() => {
  if (props.kind !== 'wash' || crossed.value) return ''
  if (props.mode === 'hand') return '✋'
  return props.temp <= 20 ? '❄' : String(props.temp)
})

const bars = computed(() => {
  if (props.kind !== 'wash') return 0
  return props.mode === 'mild' ? 1 : props.mode === 'very_mild' ? 2 : 0
})

const dots = computed(() => {
  if (props.kind === 'tumble') return props.value === 'normal' ? 2 : props.value === 'low' ? 1 : 0
  if (props.kind === 'iron') return props.value
  return 0
})
</script>

<template>
  <svg
    viewBox="0 0 40 40"
    class="size-8 shrink-0"
    fill="none"
    stroke="currentColor"
    stroke-width="2"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"
  >
    <template v-if="props.kind === 'wash'">
      <path d="M5 11 L9 31 H31 L35 11" />
      <path d="M5 11 q3.75 -4 7.5 0 t7.5 0 t7.5 0 t7.5 0" />
      <text
        v-if="washText"
        x="20"
        y="26"
        text-anchor="middle"
        font-size="11"
        font-weight="700"
        fill="currentColor"
        stroke="none"
      >{{ washText }}</text>
      <path
        v-if="bars >= 1"
        d="M8 35 H32"
      />
      <path
        v-if="bars >= 2"
        d="M8 38.5 H32"
      />
    </template>

    <template v-else-if="props.kind === 'bleach'">
      <path d="M20 5 L36 33 H4 Z" />
      <template v-if="props.value === 'non_chlorine'">
        <path d="M15 30 L22 17" />
        <path d="M20 30 L26 19" />
      </template>
    </template>

    <template v-else-if="props.kind === 'tumble'">
      <rect
        x="5"
        y="5"
        width="30"
        height="30"
        rx="2"
      />
      <circle
        cx="20"
        cy="20"
        r="11"
      />
      <circle
        v-for="i in dots"
        :key="i"
        :cx="dots === 1 ? 20 : 15 + (i - 1) * 10"
        cy="20"
        r="2"
        fill="currentColor"
        stroke="none"
      />
    </template>

    <template v-else-if="props.kind === 'natural'">
      <rect
        x="5"
        y="5"
        width="30"
        height="30"
        rx="2"
      />
      <path
        v-if="props.value === 'line'"
        d="M9 9 q11 10 22 0"
      />
      <template v-else-if="props.value === 'drip'">
        <path d="M14 11 V29" />
        <path d="M20 11 V29" />
        <path d="M26 11 V29" />
      </template>
      <path
        v-else
        d="M10 20 H30"
      />
      <template v-if="props.shade">
        <path d="M5 13 L13 5" />
        <path d="M5 19 L19 5" />
      </template>
    </template>

    <template v-else-if="props.kind === 'iron'">
      <path d="M6 30 H34 V24 C34 15 28 11 20 11 H12 L6 30 Z" />
      <circle
        v-for="i in dots"
        :key="i"
        :cx="(dots === 1 ? 22 : dots === 2 ? 18 : 15) + (i - 1) * 7"
        cy="23"
        r="2"
        fill="currentColor"
        stroke="none"
      />
    </template>

    <template v-else>
      <circle
        cx="20"
        cy="20"
        r="14"
      />
      <text
        x="20"
        y="25"
        text-anchor="middle"
        font-size="14"
        font-weight="700"
        fill="currentColor"
        stroke="none"
      >{{ props.letter }}</text>
    </template>

    <template v-if="crossed">
      <path d="M4 4 L36 36" />
      <path d="M36 4 L4 36" />
    </template>
  </svg>
</template>

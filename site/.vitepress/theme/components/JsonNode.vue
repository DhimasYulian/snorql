<script setup lang="ts">
import { computed, inject, ref, watch, type Ref } from 'vue'

defineOptions({ name: 'JsonNode' })

const props = defineProps<{
  value: unknown
  name?: string | number
  level: number
  openLevel: number
  last: boolean
}>()

const signal = inject<Ref<{ mode: 'open' | 'close'; tick: number }>>('jt-signal')

const kind = computed(() =>
  props.value === null ? 'null' : Array.isArray(props.value) ? 'array' : typeof props.value
)
const isBranch = computed(() => kind.value === 'object' || kind.value === 'array')
const entries = computed<[string | number, unknown][]>(() => {
  if (kind.value === 'array') return (props.value as unknown[]).map((v, i) => [i, v])
  if (kind.value === 'object') return Object.entries(props.value as object)
  return []
})
const open = ref(props.level < props.openLevel)
watch(
  () => signal?.value.tick,
  () => {
    if (!signal) return
    open.value = signal.value.mode === 'open'
  }
)

const isIndex = computed(() => typeof props.name === 'number')
const brackets = computed(() => (kind.value === 'array' ? ['[', ']'] : ['{', '}']))
const summary = computed(() => {
  const n = entries.value.length
  return kind.value === 'array' ? `${n} ${n === 1 ? 'item' : 'items'}` : `${n} ${n === 1 ? 'key' : 'keys'}`
})
const display = computed(() => {
  if (kind.value === 'string') return JSON.stringify(props.value)
  return String(props.value)
})
</script>

<template>
  <div class="jt-node">
    <!-- primitive -->
    <div v-if="!isBranch" class="jt-row">
      <span class="jt-gap" aria-hidden="true"></span>
      <template v-if="name !== undefined">
        <span v-if="isIndex" class="jt-index">{{ name }}</span>
        <span v-else class="jt-key">"{{ name }}"</span>
        <span class="jt-punct">: </span>
      </template>
      <span :class="['jt-val', `jt-${kind}`]">{{ display }}</span><span v-if="!last" class="jt-punct">,</span>
    </div>

    <!-- object / array -->
    <template v-else>
      <div class="jt-row jt-branch">
        <button
          v-if="entries.length"
          type="button"
          class="jt-toggle"
          :aria-expanded="open"
          :aria-label="open ? 'Collapse' : 'Expand'"
          @click="open = !open"
        >
          <svg viewBox="0 0 10 10" width="9" height="9" aria-hidden="true"><path d="M3 1.5 7 5 3 8.5" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" /></svg>
        </button>
        <span v-else class="jt-gap" aria-hidden="true"></span>
        <template v-if="name !== undefined">
          <span v-if="isIndex" class="jt-index">{{ name }}</span>
          <span v-else class="jt-key">"{{ name }}"</span>
          <span class="jt-punct">: </span>
        </template>
        <span class="jt-punct jt-bracket">{{ brackets[0] }}</span>
        <template v-if="!open || !entries.length">
          <span v-if="entries.length" class="jt-ellipsis" @click="open = true">…</span>
          <span class="jt-punct jt-bracket">{{ brackets[1] }}</span><span v-if="!last" class="jt-punct">,</span>
        </template>
        <span v-if="entries.length" class="jt-count">{{ summary }}</span>
      </div>
      <div v-if="open && entries.length" class="jt-children">
        <JsonNode
          v-for="([k, v], i) in entries"
          :key="k"
          :name="k"
          :value="v"
          :level="level + 1"
          :open-level="openLevel"
          :last="i === entries.length - 1"
        />
      </div>
      <div v-if="open && entries.length" class="jt-row jt-close">
        <span class="jt-gap" aria-hidden="true"></span>
        <span class="jt-punct jt-bracket">{{ brackets[1] }}</span><span v-if="!last" class="jt-punct">,</span>
      </div>
    </template>
  </div>
</template>

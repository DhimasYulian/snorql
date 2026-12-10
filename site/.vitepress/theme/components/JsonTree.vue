<script setup lang="ts">
import { computed, provide, ref } from 'vue'
import JsonNode from './JsonNode.vue'

const props = withDefaults(
  defineProps<{ raw?: string; data?: unknown; title?: string; depth?: number; flat?: boolean }>(),
  { depth: 3 }
)

const view = ref<'tree' | 'json'>('tree')
const copied = ref(false)
const signal = ref<{ mode: 'open' | 'close'; tick: number }>({ mode: 'open', tick: 0 })
provide('jt-signal', signal)

const parsed = computed(() => {
  try {
    const value = props.data !== undefined ? props.data : JSON.parse(props.raw ?? '')
    return { ok: true as const, value }
  } catch (e) {
    return { ok: false as const, error: (e as Error).message }
  }
})
const pretty = computed(() =>
  parsed.value.ok ? JSON.stringify(parsed.value.value, null, 2) : props.raw ?? ''
)
const hasSlot = computed(() => props.raw !== undefined)

function expand(mode: 'open' | 'close') {
  signal.value = { mode, tick: signal.value.tick + 1 }
}
async function copy() {
  try {
    await navigator.clipboard.writeText(pretty.value)
    copied.value = true
    setTimeout(() => (copied.value = false), 1400)
  } catch {
    /* clipboard unavailable */
  }
}
</script>

<template>
  <div :class="['jt', { 'jt-flat': flat }]">
    <div class="jt-bar">
      <span class="jt-title">{{ title || 'JSON' }}</span>
      <div class="jt-seg" role="tablist" v-if="hasSlot && parsed.ok">
        <button role="tab" :aria-selected="view === 'tree'" :class="{ on: view === 'tree' }" @click="view = 'tree'">Tree</button>
        <button role="tab" :aria-selected="view === 'json'" :class="{ on: view === 'json' }" @click="view = 'json'">JSON</button>
      </div>
      <div class="jt-actions">
        <template v-if="view === 'tree' && parsed.ok">
          <button type="button" @click="expand('open')">Expand all</button>
          <button type="button" @click="expand('close')">Collapse all</button>
        </template>
        <button type="button" class="jt-copy" @click="copy">{{ copied ? 'Copied' : 'Copy' }}</button>
      </div>
    </div>

    <div v-if="view === 'tree' && parsed.ok" class="jt-body" role="tree">
      <JsonNode :value="parsed.value" :level="0" :open-level="depth" :last="true" />
    </div>
    <div v-else class="jt-raw">
      <p v-if="!parsed.ok" class="jt-error">Not valid JSON: {{ parsed.error }}</p>
      <slot>
        <pre>{{ pretty }}</pre>
      </slot>
    </div>
  </div>
</template>

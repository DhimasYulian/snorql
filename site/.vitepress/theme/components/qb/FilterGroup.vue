<script setup lang="ts">
import { computed } from 'vue'
import { LIST_OPS, NULL_OPS, newCond, newGroup, type Cond, type FieldInfo, type Group } from './model'

// A group of conditions joined by AND / OR / NOT. Groups nest; this component
// renders itself for each nested group.
const props = withDefaults(defineProps<{ group: Group; fields: FieldInfo[]; depth?: number }>(), { depth: 0 })
const emit = defineEmits<{ remove: [] }>()

const MAX_DEPTH = 4
const filterable = computed(() => props.fields.filter((f) => f.ops.length))
const info = (c: Cond) => props.fields.find((f) => f.key === c.field)

type Kind = 'null' | 'bool' | 'between' | 'list' | 'single'
function kind(c: Cond): Kind {
  if (NULL_OPS.includes(c.op)) return 'null'
  if (info(c)?.type === 'bool') return 'bool'
  if (c.op === '$between') return 'between'
  if (LIST_OPS.includes(c.op)) return 'list'
  return 'single'
}
function inputType(c: Cond) {
  const t = info(c)?.type
  return t === 'date' ? 'datetime-local' : t === 'int' || t === 'number' ? 'number' : 'text'
}
function placeholder(c: Cond) {
  return kind(c) === 'list' ? 'a, b, c' : 'value'
}
function normalise(c: Cond) {
  if ((kind(c) === 'null' || kind(c) === 'bool') && c.value !== 'false') c.value = 'true'
}
function onField(c: Cond) {
  const f = info(c)
  if (f && !f.ops.includes(c.op)) c.op = f.ops[0]
  c.value = ''
  c.value2 = ''
  normalise(c)
}
function onOp(c: Cond) {
  c.value = ''
  c.value2 = ''
  normalise(c)
}
function addCond() {
  const f = filterable.value[0]
  if (!f) return
  const c = newCond(f.key, f.ops[0])
  normalise(c)
  props.group.children.push(c)
}
function remove(i: number) {
  props.group.children.splice(i, 1)
}
const label = computed(
  () =>
    ({
      and: 'All of these match (AND)',
      or: 'Any of these match (OR)',
      not: 'None of these match (NOT)'
    })[props.group.type]
)
</script>

<template>
  <div class="qb-group" :class="[`d${depth % 2}`, { nested: depth > 0 }]">
    <div class="qb-group-bar">
      <select v-model="group.type" class="qb-logic" aria-label="Combine with">
        <option value="and">AND: all must match</option>
        <option value="or">OR: any may match</option>
        <option value="not">NOT: negate</option>
      </select>
      <span class="qb-hint" aria-live="polite">{{ label }}</span>
      <button v-if="depth > 0" type="button" class="qb-icon qb-x" aria-label="Remove group" @click="emit('remove')">×</button>
    </div>

    <template v-for="(c, i) in group.children" :key="c.id">
      <FilterGroup v-if="c.kind === 'group'" :group="c" :fields="fields" :depth="depth + 1" @remove="remove(i)" />
      <div v-else class="qb-row">
        <select v-model="c.field" aria-label="Field" @change="onField(c)">
          <option v-for="f in filterable" :key="f.key" :value="f.key">{{ f.key }}</option>
        </select>
        <select v-model="c.op" aria-label="Operator" @change="onOp(c)">
          <option v-for="o in info(c)?.ops ?? []" :key="o" :value="o">{{ o }}</option>
        </select>

        <select v-if="kind(c) === 'null' || kind(c) === 'bool'" v-model="c.value" aria-label="Value">
          <option value="true">true</option>
          <option value="false">false</option>
        </select>
        <template v-else-if="kind(c) === 'between'">
          <input v-model="c.value" :type="inputType(c)" :step="info(c)?.type === 'number' ? 'any' : undefined" placeholder="from" aria-label="From" />
          <input v-model="c.value2" :type="inputType(c)" :step="info(c)?.type === 'number' ? 'any' : undefined" placeholder="to" aria-label="To" />
        </template>
        <input
          v-else
          v-model="c.value"
          :type="kind(c) === 'list' ? 'text' : inputType(c)"
          :step="info(c)?.type === 'number' ? 'any' : undefined"
          :placeholder="placeholder(c)"
          aria-label="Value"
        />
        <span v-if="info(c)?.type === 'date'" class="qb-hint">UTC</span>
        <button type="button" class="qb-icon qb-x" aria-label="Remove condition" @click="remove(i)">×</button>
      </div>
    </template>

    <div class="qb-group-add">
      <button type="button" class="qb-add" :disabled="!filterable.length" @click="addCond">+ Condition</button>
      <button type="button" class="qb-add" :disabled="depth >= MAX_DEPTH || !filterable.length" @click="group.children.push(newGroup('or'))">+ Group</button>
      <span v-if="!filterable.length" class="qb-empty">No filterable fields in this schema.</span>
    </div>
  </div>
</template>

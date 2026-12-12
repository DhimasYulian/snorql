<script setup lang="ts">
import { newSort, type FieldInfo, type SortRow } from './model'

const props = defineProps<{ rows: SortRow[]; fields: FieldInfo[] }>()
const sortable = () => props.fields.filter((f) => f.sort)

function add() {
  const f = sortable()[0]
  if (f) props.rows.push(newSort(f.key))
}
function move(i: number, d: number) {
  const j = i + d
  if (j < 0 || j >= props.rows.length) return
  props.rows.splice(j, 0, props.rows.splice(i, 1)[0])
}
</script>

<template>
  <div class="qb-list">
    <div v-for="(r, i) in rows" :key="r.id" class="qb-row">
      <span class="qb-ord">{{ i + 1 }}</span>
      <select v-model="r.field" aria-label="Sort field">
        <option v-for="f in sortable()" :key="f.key" :value="f.key">{{ f.key }}</option>
      </select>
      <select v-model="r.dir" aria-label="Direction">
        <option value="asc">asc</option>
        <option value="desc">desc</option>
      </select>
      <button type="button" class="qb-icon" :disabled="i === 0" aria-label="Move up" @click="move(i, -1)">↑</button>
      <button type="button" class="qb-icon" :disabled="i === rows.length - 1" aria-label="Move down" @click="move(i, 1)">↓</button>
      <button type="button" class="qb-icon qb-x" aria-label="Remove sort" @click="rows.splice(i, 1)">×</button>
    </div>
    <button type="button" class="qb-add" :disabled="!sortable().length" @click="add">+ Add sort</button>
    <span v-if="!sortable().length" class="qb-empty">No sortable fields in this schema.</span>
  </div>
</template>

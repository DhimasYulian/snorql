<script setup lang="ts">
import { computed } from 'vue'
import ChipPicker from './ChipPicker.vue'
import SortList from './SortList.vue'
import FilterGroup from './FilterGroup.vue'
import { listFields, newPop, type PopNode, type SchemaNode } from './model'

// One populated relation: its fields, sort, filters and nested relations.
// Everything is checked against the relation's own schema.
const props = defineProps<{ node: PopNode; schema: SchemaNode | undefined }>()
const emit = defineEmits<{ remove: [] }>()

const fields = computed(() => listFields(props.schema))
const own = computed(() => fields.value.filter((f) => f.path.length === 1))
const selectable = computed(() => own.value.filter((f) => f.select).map((f) => f.key))
const available = computed(() =>
  Object.keys(props.schema?.relations ?? {}).filter((r) => !props.node.children.some((c) => c.relation === r))
)
</script>

<template>
  <div class="qb-pop">
    <div class="qb-pop-head">
      <code>{{ node.relation }}</code>
      <button type="button" class="qb-icon qb-x" :aria-label="`Remove ${node.relation}`" @click="emit('remove')">×</button>
    </div>

    <div class="qb-sub">
      <div class="qb-sub-title">Fields</div>
      <ChipPicker v-model="node.fields" :options="selectable" :label="`Fields of ${node.relation}`" />
    </div>
    <div class="qb-sub">
      <div class="qb-sub-title">Sort</div>
      <SortList :rows="node.sort" :fields="own" />
    </div>
    <div class="qb-sub">
      <div class="qb-sub-title">Filters</div>
      <FilterGroup :group="node.filters" :fields="fields" />
    </div>
    <div class="qb-sub" v-if="available.length || node.children.length">
      <div class="qb-sub-title">Nested relations</div>
      <div class="qb-chips">
        <button v-for="r in available" :key="r" type="button" class="qb-chip" @click="node.children.push(newPop(r))">+ {{ r }}</button>
      </div>
      <PopulateNode
        v-for="(c, i) in node.children"
        :key="c.id"
        :node="c"
        :schema="schema?.relations?.[c.relation]"
        @remove="node.children.splice(i, 1)"
      />
    </div>
  </div>
</template>

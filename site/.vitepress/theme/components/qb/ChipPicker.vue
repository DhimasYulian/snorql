<script setup lang="ts">
// Toggle chips for picking several names from a list (fields, groupBy, ...).
const props = defineProps<{ options: string[]; modelValue: string[]; label: string }>()
const emit = defineEmits<{ 'update:modelValue': [string[]] }>()
function toggle(o: string) {
  const cur = props.modelValue
  emit('update:modelValue', cur.includes(o) ? cur.filter((x) => x !== o) : [...cur, o])
}
</script>

<template>
  <div class="qb-chips" role="group" :aria-label="label">
    <button
      v-for="o in options"
      :key="o"
      type="button"
      class="qb-chip"
      :class="{ on: modelValue.includes(o) }"
      :aria-pressed="modelValue.includes(o)"
      @click="toggle(o)"
    >{{ o }}</button>
    <span v-if="!options.length" class="qb-empty">Nothing in the schema allows this.</span>
  </div>
</template>

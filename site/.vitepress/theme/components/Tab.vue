<script setup lang="ts">
defineProps<{ label: string }>()
</script>

<template>
  <div class="snorql-tab-panel"><slot /></div>
</template>

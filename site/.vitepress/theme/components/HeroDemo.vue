<script setup lang="ts">
import JsonTree from './JsonTree.vue'

const parsed = {
  filters: {
    type: 'and',
    filters: [
      { type: 'condition', field: 'title', op: '$containsi', values: ['go'] },
      { type: 'condition', field: 'views', op: '$gt', values: [100] }
    ]
  },
  sort: [{ path: ['views'], direction: 'desc' }],
  pagination: { limit: 10 }
}
</script>

<template>
  <div class="hero-demo">
    <div class="hero-demo-req">
      <div class="hero-demo-label">Incoming request</div>
      <code>
        <span class="m">GET</span> /articles?<span class="r">filters</span>[title][<span class="o">$containsi</span>]=<span class="v">go</span><br />
        &amp;<span class="r">filters</span>[views][<span class="o">$gt</span>]=<span class="v">100</span><br />
        &amp;<span class="r">sort</span>[0]=<span class="v">views:desc</span>&amp;<span class="r">pagination</span>[limit]=<span class="v">10</span>
      </code>
    </div>
    <div class="hero-demo-arrow" aria-hidden="true">validated against your schema ↓</div>
    <JsonTree :data="parsed" title="*snorql.Query" :depth="3" flat />
  </div>
</template>

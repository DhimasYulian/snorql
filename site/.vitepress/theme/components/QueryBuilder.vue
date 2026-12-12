<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { withBase } from 'vitepress'
import JsonTree from './JsonTree.vue'
import ChipPicker from './qb/ChipPicker.vue'
import SortList from './qb/SortList.vue'
import FilterGroup from './qb/FilterGroup.vue'
import PopulateNode from './qb/PopulateNode.vue'
import { BLOG, SHOP } from './qb/presets'
import { engineError, engineReady, loadEngine, runEngine } from './qb/engine'
import { highlight, initHighlighter, highlighter, type Lang } from './qb/highlight'
import {
  buildQuery, emptyState, hasUnsafe, jsSnippet, listFields, newAgg, newCond, newGroup, newPop, newSort,
  parseSchema, toPairs, toRequest, type BuilderState, type SchemaNode
} from './qb/model'

/* ---------- schema ---------- */
type Example = [string, () => BuilderState]
const C = newCond
const EXAMPLES: Record<string, Example[]> = {
  Blog: [
    ['Search + sort', () => {
      const s = emptyState()
      s.filters.children.push(C('title', '$containsi', 'go'), C('views', '$gt', '100'))
      s.sort.push(newSort('views', 'desc'))
      s.limit = '10'
      return s
    }],
    ['OR group', () => {
      const s = emptyState()
      s.filters.type = 'or'
      s.filters.children.push(C('status', '$eq', 'draft'), C('views', '$gte', '500'))
      return s
    }],
    ['Not a draft, popular', () => {
      const s = emptyState()
      s.filters.children.push(newGroup('not', [C('status', '$eq', 'draft')]), C('views', '$gt', '100'))
      return s
    }],
    ['Date range', () => {
      const s = emptyState()
      s.filters.children.push(C('createdAt', '$between', '2026-01-01T00:00', '2026-12-31T23:59'))
      return s
    }],
    ['Group & count', () => {
      const s = emptyState()
      s.groupBy = ['status']
      s.agg.push(newAgg('total', 'count'), newAgg('views', 'sum', 'views'))
      return s
    }],
    ['Populate author', () => {
      const s = emptyState()
      const a = newPop('author')
      a.fields = ['name']
      const p = newPop('profile')
      p.fields = ['bio']
      a.children.push(p)
      s.populate.push(a)
      return s
    }]
  ],
  Shop: [
    ['Cheap & in stock', () => {
      const s = emptyState()
      s.filters.children.push(C('price', '$lt', '20'), C('inStock', '$eq', 'true'))
      s.sort.push(newSort('price', 'asc'))
      return s
    }],
    ['Category stats', () => {
      const s = emptyState()
      s.groupBy = ['category']
      s.agg.push(newAgg('avgPrice', 'avg', 'price'))
      return s
    }],
    ['With brand', () => {
      const s = emptyState()
      const b = newPop('brand')
      b.fields = ['title']
      s.populate.push(b)
      return s
    }]
  ]
}
const SCHEMAS: Record<string, string> = { Blog: BLOG, Shop: SHOP }

const preset = ref('Blog')
const schemaText = ref(BLOG)
const lastGood = ref<SchemaNode | undefined>(parseSchema(BLOG).schema)
const schemaError = ref('')
watch(schemaText, (t) => {
  const r = parseSchema(t)
  schemaError.value = r.error ?? ''
  if (r.schema) lastGood.value = r.schema
})
const schema = computed(() => lastGood.value)
const fields = computed(() => listFields(schema.value))
const own = computed(() => fields.value.filter((f) => f.path.length === 1))
const relations = computed(() => Object.keys(schema.value?.relations ?? {}))

const st = reactive<BuilderState>(emptyState())
function load(s: BuilderState) {
  Object.assign(st, s)
}
function pickPreset(name: string) {
  preset.value = name
  schemaText.value = SCHEMAS[name]
  load(emptyState())
}

/* ---------- output ---------- */
const view = ref<'request' | 'json' | 'js' | 'parsed' | 'sql'>('request')
const dialect = ref<'postgres' | 'mysql' | 'sqlite'>('postgres')
const encode = ref(false)
const copied = ref('')

const built = computed(() => buildQuery(st, schema.value))
const query = computed(() => built.value.query)
const table = computed(() => (schema.value?.name || 'item').replace(/s$/, '') + 's')
const path = computed(() => `/${table.value}`)
const pairs = computed(() => toPairs(query.value, encode.value ? 'values' : 'none'))
const requestText = computed(() => toRequest(path.value, pairs.value))
const urlText = computed(() => (pairs.value.length ? `${path.value}?${pairs.value.join('&')}` : path.value))
const jsonText = computed(() => JSON.stringify(query.value, null, 2))
const jsText = computed(() => jsSnippet(query.value, path.value))
const needsEncoding = computed(() => !encode.value && hasUnsafe(query.value))

// The real engine validates exactly what the builder produced.
const res = computed(() => {
  if (!engineReady.value || schemaError.value) return null
  try {
    return runEngine('qs', toPairs(query.value, 'all').join('&'), schemaText.value)
  } catch {
    return null
  }
})
const queryTree = computed(() => {
  const q = res.value?.query
  if (!q) return null
  const lc = (o: any): any =>
    Array.isArray(o) ? o.map(lc)
      : o && typeof o === 'object' ? Object.fromEntries(Object.entries(o).map(([k, v]) => [k[0].toLowerCase() + k.slice(1), lc(v)]))
      : o
  const tidy = (v: any): any => {
    if (Array.isArray(v)) return v.length ? v.map(tidy) : undefined
    if (v && typeof v === 'object') {
      const out: any = {}
      for (const [k, x] of Object.entries(v)) {
        const t = tidy(x)
        if (t !== undefined && t !== null) out[k] = t
      }
      return out
    }
    return v
  }
  return tidy(lc(q))
})
const sqlOut = computed(() => {
  const d = res.value?.sql?.[dialect.value]
  if (!d) return { text: '', error: '' }
  if (d.error) return { text: '', error: d.error }
  return { text: `${d.sql}\n\n-- args: ${JSON.stringify(d.args ?? [])}`, error: '' }
})

const shown = computed<{ text: string; lang: Lang } | null>(() => {
  switch (view.value) {
    case 'request': return { text: requestText.value, lang: 'qs' }
    case 'json': return { text: jsonText.value, lang: 'json' }
    case 'js': return { text: jsText.value, lang: 'js' }
    case 'sql': return sqlOut.value.text ? { text: sqlOut.value.text, lang: 'sql' } : null
    default: return null
  }
})
const html = computed(() => {
  void highlighter.value
  return shown.value ? highlight(shown.value.text, shown.value.lang) : null
})
const copyText = computed(() => {
  switch (view.value) {
    case 'request': return urlText.value
    case 'json': return jsonText.value
    case 'js': return jsText.value
    case 'sql': return sqlOut.value.text
    default: return JSON.stringify(queryTree.value, null, 2)
  }
})
async function copy() {
  try {
    await navigator.clipboard.writeText(copyText.value)
    copied.value = view.value
    setTimeout(() => (copied.value = ''), 1400)
  } catch {
    /* clipboard unavailable */
  }
}

/* ---------- section helpers ---------- */
const countFilters = (g: any): number => g.children.reduce((n: number, c: any) => n + (c.kind === 'group' ? countFilters(c) : 1), 0)
const availableRelations = computed(() => relations.value.filter((r) => !st.populate.some((p) => p.relation === r)))
const selectableFields = computed(() => own.value.filter((f) => f.select).map((f) => f.key))
const groupFields = computed(() => own.value.filter((f) => f.group).map((f) => f.key))
const aggFields = computed(() => own.value.filter((f) => f.aggregate).map((f) => f.key))
const maxLimit = computed(() => schema.value?.maxLimit)

function addAgg() {
  st.agg.push(newAgg('', 'count'))
}
function onAggFunc(a: (typeof st.agg)[number]) {
  if (a.func !== 'count' && !a.field) a.field = aggFields.value[0] ?? ''
}

onMounted(() => {
  loadEngine()
  initHighlighter()
})
</script>

<template>
  <div class="qb">
    <div class="qb-form">
      <div class="qb-top">
        <span class="qb-top-label">Start from</span>
        <button type="button" class="qb-chip" @click="load(emptyState())">Empty</button>
        <button v-for="[name, make] in EXAMPLES[preset] ?? []" :key="name" type="button" class="qb-chip" @click="load(make())">{{ name }}</button>
      </div>

      <details class="qb-sec">
        <summary><span class="qb-sec-title">Schema</span><span class="qb-sec-hint">what this builder is allowed to do</span></summary>
        <div class="qb-body">
          <div class="qb-row">
            <select :value="preset" aria-label="Example schema" @change="pickPreset(($event.target as HTMLSelectElement).value)">
              <option v-for="(_, n) in SCHEMAS" :key="n" :value="n">Example: {{ n }}</option>
              <option v-if="preset === 'Custom'" value="Custom" disabled>Custom (edited)</option>
            </select>
          </div>
          <textarea v-model="schemaText" class="qb-schema" spellcheck="false" aria-label="Schema JSON" @input="preset = SCHEMAS[preset] === schemaText ? preset : 'Custom'"></textarea>
          <p v-if="schemaError" class="qb-warn">Invalid JSON, using the last valid schema: {{ schemaError }}</p>
          <p v-else-if="res?.schemaError" class="qb-warn">Schema problem: {{ res.schemaError }}</p>
          <p class="qb-note">Only fields, operators and relations declared here appear in the builder. It is the same JSON as the <a :href="withBase('/playground')">playground</a>.</p>
        </div>
      </details>

      <details class="qb-sec" open>
        <summary><span class="qb-sec-title">Filters</span><span class="qb-sec-hint">filters</span><span v-if="countFilters(st.filters)" class="qb-count">{{ countFilters(st.filters) }}</span></summary>
        <div class="qb-body"><FilterGroup :group="st.filters" :fields="fields" /></div>
      </details>

      <details class="qb-sec" open>
        <summary><span class="qb-sec-title">Fields</span><span class="qb-sec-hint">fields</span><span v-if="st.fields.length" class="qb-count">{{ st.fields.length }}</span></summary>
        <div class="qb-body"><ChipPicker v-model="st.fields" :options="selectableFields" label="Fields" /></div>
      </details>

      <details class="qb-sec" open>
        <summary><span class="qb-sec-title">Sort</span><span class="qb-sec-hint">sort</span><span v-if="st.sort.length" class="qb-count">{{ st.sort.length }}</span></summary>
        <div class="qb-body"><SortList :rows="st.sort" :fields="fields" /></div>
      </details>

      <details class="qb-sec" open>
        <summary><span class="qb-sec-title">Pagination</span><span class="qb-sec-hint">pagination</span></summary>
        <div class="qb-body qb-row">
          <label class="qb-field">start<input v-model="st.start" type="number" min="0" step="1" placeholder="0" /></label>
          <label class="qb-field">limit<input v-model="st.limit" type="number" min="1" step="1" :max="maxLimit" :placeholder="String(schema?.defaultLimit ?? maxLimit ?? '')" /></label>
          <span v-if="maxLimit" class="qb-hint">max {{ maxLimit }}</span>
        </div>
      </details>

      <details class="qb-sec" :open="!!relations.length">
        <summary><span class="qb-sec-title">Populate</span><span class="qb-sec-hint">populate</span><span v-if="st.populateAll || st.populate.length" class="qb-count">{{ st.populateAll ? '*' : st.populate.length }}</span></summary>
        <div class="qb-body">
          <p v-if="!relations.length" class="qb-empty">This schema declares no relations.</p>
          <template v-else>
            <label class="qb-check"><input v-model="st.populateAll" type="checkbox" /> All relations <code>*</code></label>
            <template v-if="!st.populateAll">
              <div class="qb-chips" v-if="availableRelations.length">
                <button v-for="r in availableRelations" :key="r" type="button" class="qb-chip" @click="st.populate.push(newPop(r))">+ {{ r }}</button>
              </div>
              <PopulateNode v-for="(n, i) in st.populate" :key="n.id" :node="n" :schema="schema?.relations?.[n.relation]" @remove="st.populate.splice(i, 1)" />
            </template>
          </template>
        </div>
      </details>

      <details class="qb-sec">
        <summary><span class="qb-sec-title">Group by &amp; aggregations</span><span class="qb-sec-hint">groupBy, agg</span><span v-if="st.groupBy.length + st.agg.length" class="qb-count">{{ st.groupBy.length + st.agg.length }}</span></summary>
        <div class="qb-body">
          <div class="qb-sub-title">Group by</div>
          <ChipPicker v-model="st.groupBy" :options="groupFields" label="Group by" />
          <div class="qb-sub-title">Aggregations</div>
          <div class="qb-list">
            <div v-for="(a, i) in st.agg" :key="a.id" class="qb-row">
              <input v-model="a.alias" class="qb-alias" placeholder="alias" pattern="[A-Za-z_][A-Za-z0-9_]*" aria-label="Alias" />
              <select v-model="a.func" aria-label="Function" @change="onAggFunc(a)">
                <option value="count">count</option>
                <option value="sum">sum</option>
                <option value="avg">avg</option>
              </select>
              <select v-model="a.field" aria-label="Field">
                <option v-if="a.func === 'count'" value="">(rows)</option>
                <option v-for="f in aggFields" :key="f" :value="f">{{ f }}</option>
              </select>
              <button type="button" class="qb-icon qb-x" aria-label="Remove aggregation" @click="st.agg.splice(i, 1)">×</button>
            </div>
            <button type="button" class="qb-add" @click="addAgg">+ Add aggregation</button>
          </div>
        </div>
      </details>
    </div>

    <div class="qb-out">
      <div class="pg-status" :class="{ ok: res?.ok, err: res && !res.ok }" role="status">
        <template v-if="engineError">Could not load the engine ({{ engineError }}). The output below is still correct; it just is not validated.</template>
        <template v-else-if="!engineReady">Loading the engine…</template>
        <template v-else-if="schemaError || res?.schemaError"><b>Fix the schema</b> The query is checked once it is valid.</template>
        <template v-else-if="res"><b>{{ res.ok ? 'Valid' : 'Rejected' }}</b> {{ res.ok ? 'Snorql accepts this query against your schema.' : res.error }}</template>
      </div>

      <div v-if="built.notes.length" class="qb-warn">
        <p v-for="n in built.notes" :key="n">{{ n }}</p>
      </div>

      <div class="qb-panel">
        <div class="pg-tabs" role="tablist">
          <button v-for="[id, name] in ([['request', 'Query string'], ['json', 'JSON body'], ['js', 'JavaScript'], ['parsed', 'Parsed query'], ['sql', 'SQL']] as const)" :key="id" type="button" role="tab" :aria-selected="view === id" :class="{ on: view === id }" @click="view = id">{{ name }}</button>
        </div>

        <div v-if="view === 'sql'" class="pg-tabs">
          <button v-for="d in (['postgres', 'mysql', 'sqlite'] as const)" :key="d" type="button" class="pg-pill" :class="{ on: dialect === d }" @click="dialect = d">{{ d }}</button>
        </div>
        <label v-if="view === 'request'" class="qb-check"><input v-model="encode" type="checkbox" /> URL-encode values</label>

        <div class="qb-code">
          <button v-if="view !== 'parsed' && (view !== 'sql' || sqlOut.text)" type="button" class="qb-copy" @click="copy">{{ copied === view ? 'Copied' : 'Copy' }}</button>
          <template v-if="view === 'parsed'">
            <JsonTree v-if="queryTree" :data="queryTree" title="*snorql.Query" :depth="4" flat />
            <p v-else class="qb-empty qb-pad">{{ engineReady ? 'The query is not valid yet.' : 'Waiting for the engine…' }}</p>
          </template>
          <template v-else-if="view === 'sql' && !sqlOut.text">
            <p class="qb-empty qb-pad">{{ sqlOut.error || (res?.ok ? 'No SQL for this query.' : 'The query is not valid yet.') }}</p>
          </template>
          <template v-else-if="shown">
            <div v-if="html" v-html="html"></div>
            <pre v-else>{{ shown.text }}</pre>
          </template>
        </div>

        <p v-if="view === 'request' && needsEncoding" class="qb-note">A value contains characters such as <code>&amp;</code>, <code>#</code>, <code>+</code>, <code>%</code> or spaces. Turn on <b>URL-encode values</b> before you send this.</p>
        <p v-if="view === 'json'" class="qb-note">Send this as the body of <code>QUERY {{ path }}</code> with <code>Content-Type: application/json</code>.</p>
        <p v-if="view === 'sql' && sqlOut.text" class="qb-note">Populate is not part of this statement: <code>sql.Loader</code> runs it as one extra query per relation.</p>
      </div>
    </div>
  </div>
</template>

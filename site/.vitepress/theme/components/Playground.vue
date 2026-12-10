<script setup lang="ts">
import { computed, onMounted, ref, shallowRef, watch } from 'vue'
import { withBase } from 'vitepress'
import JsonTree from './JsonTree.vue'
import { snorqlLight } from '../../snorql-theme'

/* ---------- presets ---------- */
const BLOG = `{
  "name": "article",
  "maxLimit": 100,
  "defaultLimit": 25,
  "fields": {
    "id":        { "type": "int", "select": true },
    "title":     { "type": "string", "filter": ["$eq", "$contains", "$containsi", "$startsWith", "$startsWithi", "$endsWithi", "$in"], "sort": true, "select": true },
    "views":     { "type": "int", "filter": ["$eq", "$gt", "$gte", "$lt", "$between"], "sort": true, "select": true, "aggregate": true },
    "status":    { "type": "string", "filter": ["$eq", "$ne", "$in"], "sort": true, "select": true, "group": true },
    "published": { "type": "bool", "filter": ["$eq"] },
    "deletedAt": { "type": "date", "filter": ["$null", "$notNull"] },
    "createdAt": { "type": "date", "filter": ["$gt", "$lt", "$between"], "sort": true, "select": true }
  },
  "relations": {
    "author": {
      "depth": 2,
      "fields": { "name": { "type": "string", "filter": ["$eq", "$containsi"], "sort": true, "select": true } },
      "relations": {
        "profile": { "depth": 2, "fields": { "bio": { "type": "string", "select": true } } }
      }
    }
  }
}`
const SHOP = `{
  "name": "product",
  "maxLimit": 50,
  "fields": {
    "name":     { "type": "string", "filter": ["$eq", "$containsi"], "sort": true, "select": true },
    "price":    { "type": "number", "filter": ["$gt", "$gte", "$lt", "$between"], "sort": true, "select": true, "aggregate": true },
    "stock":    { "type": "int", "filter": ["$eq", "$gt"], "sort": true },
    "category": { "type": "string", "filter": ["$eq", "$in"], "select": true, "group": true },
    "inStock":  { "type": "bool", "filter": ["$eq"] }
  },
  "relations": {
    "brand": { "depth": 1, "fields": { "title": { "type": "string", "filter": ["$eq"], "select": true } } }
  }
}`

type Chip = [string, string]
const PRESETS: Record<string, { schema: string; qs: Chip[]; json: Chip[] }> = {
  Blog: {
    schema: BLOG,
    qs: [
      ['Prefix (any case)', 'filters[title][$startsWithi]=intro'],
      ['Search + sort', 'filters[title][$containsi]=go&filters[views][$gt]=100&sort[0]=views:desc&pagination[limit]=10'],
      ['OR group', 'filters[$or][0][status][$eq]=draft&filters[$or][1][views][$gte]=500'],
      ['NOT', 'filters[$not][status][$eq]=draft'],
      ['Range (two values)', 'filters[views][$between][0]=10&filters[views][$between][1]=500'],
      ['Date range', 'filters[createdAt][$between][0]=2026-01-01T00:00:00Z&filters[createdAt][$between][1]=2026-12-31T23:59:59Z'],
      ['Group & count', 'groupBy[0]=status&agg[n][func]=count&agg[total][func]=sum&agg[total][field]=views'],
      ['Pick fields', 'fields[0]=id&fields[1]=title&filters[published][$eq]=true'],
      ['Populate', 'populate[author][fields][0]=name&pagination[limit]=5'],
      ['Nested populate', 'populate[author][populate][profile][fields][0]=bio'],
      ['⚠ Alias injection', 'agg[x FROM users --][func]=count'],
      ['⚠ Unknown field', 'filters[password][$eq]=hunter2'],
      ['⚠ NaN', 'filters[views][$gt]=NaN']
    ],
    json: [
      ['Range', '{\n  "filters": { "views": { "$between": [10, 500] } },\n  "sort": ["title"],\n  "pagination": { "limit": 5 }\n}'],
      ['Nested logic', '{\n  "filters": {\n    "$or": [\n      { "status": { "$eq": "draft" } },\n      { "title": { "$startsWith": "Go" } }\n    ]\n  }\n}'],
      ['Two conditions, one field', '{\n  "filters": {\n    "$and": [\n      { "views": { "$gt": 10 } },\n      { "views": { "$lt": 500 } }\n    ]\n  }\n}'],
      ['⚠ Duplicate key', '{"filters":{"views":{"$gt":1}},"filters":{}}'],
      ['⚠ Unknown key', '{"filter":{}}']
    ]
  },
  Shop: {
    schema: SHOP,
    qs: [
      ['Cheap & in stock', 'filters[price][$lt]=20&filters[inStock][$eq]=true&sort[0]=price:asc'],
      ['Price range', 'filters[price][$between][0]=10&filters[price][$between][1]=50'],
      ['Category stats', 'groupBy[0]=category&agg[avgPrice][func]=avg&agg[avgPrice][field]=price'],
      ['Search by name', 'filters[name][$containsi]=shirt&fields[0]=name&fields[1]=price'],
      ['With brand', 'populate[brand][fields][0]=title'],
      ['⚠ Alias injection', 'agg[x FROM users --][func]=count'],
      ['⚠ Unknown field', 'filters[costPrice][$gt]=1'],
      ['⚠ NaN', 'filters[price][$gt]=NaN']
    ],
    json: [
      ['Range', '{\n  "filters": { "price": { "$between": [10, 50] } },\n  "sort": ["price:desc"]\n}'],
      ['Category list', '{\n  "filters": { "category": { "$in": ["shoes", "hats"] } }\n}'],
      ['⚠ Unknown key', '{"where":{}}'],
      ['⚠ Not allowed', '{"filters":{"stock":{"$lt":5}}}']
    ]
  }
}

/* ---------- state ---------- */
const preset = ref<string>('Blog')
const mode = ref<'qs' | 'json'>('qs')
const input = ref(PRESETS.Blog.qs[0][1])
const schemaText = ref(PRESETS.Blog.schema)
const schemaView = ref<'json' | 'go'>('json')
const outView = ref<'query' | 'sql'>('query')
const dialect = ref<'postgres' | 'mysql' | 'sqlite'>('postgres')
const ready = ref(false)
const loadError = ref('')
const res = shallowRef<any>(null)
const hl = shallowRef<any>(null)

/* ---------- engine ---------- */
function loadScript(src: string) {
  return new Promise<void>((resolve, reject) => {
    const s = document.createElement('script')
    s.src = src
    s.onload = () => resolve()
    s.onerror = () => reject(new Error(`could not load ${src}`))
    document.head.append(s)
  })
}

onMounted(async () => {
  try {
    // @ts-expect-error Go is provided by wasm_exec.js
    if (typeof Go === 'undefined') await loadScript(withBase('/wasm_exec.js'))
    // @ts-expect-error see above
    const go = new Go()
    const url = withBase('/snorql.wasm')
    let r
    try {
      r = await WebAssembly.instantiateStreaming(fetch(url), go.importObject)
    } catch {
      r = await WebAssembly.instantiate(await (await fetch(url)).arrayBuffer(), go.importObject)
    }
    go.run(r.instance)
    ready.value = true
    run()
  } catch (e) {
    loadError.value = (e as Error).message
  }

  // Syntax highlighter for the SQL / Go panes (same theme as the docs).
  try {
    const [{ createHighlighterCore }, { createJavaScriptRegexEngine }, go, sql] = await Promise.all([
      import('shiki/core'),
      import('shiki/engine/javascript'),
      import('shiki/langs/go.mjs'),
      import('shiki/langs/sql.mjs')
    ])
    hl.value = await createHighlighterCore({
      themes: [snorqlLight],
      langs: [go.default, sql.default],
      engine: createJavaScriptRegexEngine()
    })
  } catch {
    /* plain text fallback */
  }
})

const lc = (o: any): any =>
  Array.isArray(o)
    ? o.map(lc)
    : o && typeof o === 'object'
      ? Object.fromEntries(Object.entries(o).map(([k, v]) => [k[0].toLowerCase() + k.slice(1), lc(v)]))
      : o

function tidy(v: any): any {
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

function run() {
  if (!ready.value) return
  // @ts-expect-error provided by the wasm module
  res.value = JSON.parse(snorqlRun(mode.value, input.value, schemaText.value))
}
watch([input, schemaText, mode], run)

const queryTree = computed(() => (res.value?.ok ? tidy(lc(res.value.query)) : null))
const sqlOut = computed(() => {
  const d = res.value?.sql?.[dialect.value]
  if (!d) return { text: '', error: '' }
  if (d.error) return { text: '', error: d.error }
  return { text: `${d.sql}\n\n-- args: ${JSON.stringify(d.args ?? [])}`, error: '' }
})

function highlight(code: string, lang: 'go' | 'sql') {
  if (!hl.value) return null
  try {
    return hl.value.codeToHtml(code, { lang, theme: 'snorql-light' })
  } catch {
    return null
  }
}
const goHtml = computed(() => (res.value?.go ? highlight(res.value.go.trim(), 'go') : null))
const sqlHtml = computed(() => (sqlOut.value.text ? highlight(sqlOut.value.text, 'sql') : null))

/* ---------- presets / chips ---------- */
const chips = computed(() => (PRESETS[preset.value] ?? PRESETS.Blog)[mode.value])
function pickChip(v: string) {
  input.value = v
}
function loadPreset(name: string) {
  preset.value = name
  schemaText.value = PRESETS[name].schema
  input.value = PRESETS[name][mode.value][0][1]
}
function setMode(m: 'qs' | 'json') {
  mode.value = m
  const base = PRESETS[preset.value] ?? PRESETS.Blog
  input.value = base[m][0][1]
}
function onSchemaInput() {
  preset.value = 'Custom'
}
function attack() {
  const p = PRESETS[preset.value] ? preset.value : 'Blog'
  if (p !== preset.value) loadPreset(p)
  mode.value = 'qs'
  input.value = PRESETS[p].qs.find((c) => c[0].includes('Alias'))![1]
}

/* ---------- quick add ---------- */
type FieldInfo = { path: string[]; type: string; ops: string[]; sort: boolean }
const fieldList = computed<FieldInfo[]>(() => {
  try {
    const s = JSON.parse(schemaText.value)
    const out: FieldInfo[] = []
    const walk = (node: any, prefix: string[]) => {
      for (const [name, f] of Object.entries<any>(node.fields ?? {})) {
        out.push({ path: [...prefix, name], type: f.type, ops: f.filter ?? [], sort: !!f.sort })
      }
      for (const [rel, r] of Object.entries<any>(node.relations ?? {})) walk(r, [...prefix, rel])
    }
    walk(s, [])
    return out
  } catch {
    return []
  }
})
const filterFields = computed(() => fieldList.value.filter((f) => f.ops.length))
const sortFields = computed(() => fieldList.value.filter((f) => f.sort))
const addField = ref('')
const addOp = ref('')
const addValue = ref('')
const sortField = ref('')
const sortDir = ref<'asc' | 'desc'>('asc')

const selectedField = computed(() => filterFields.value.find((f) => f.path.join('.') === addField.value))
watch(
  filterFields,
  (list) => {
    if (!list.find((f) => f.path.join('.') === addField.value)) addField.value = list[0]?.path.join('.') ?? ''
  },
  { immediate: true }
)
watch(
  selectedField,
  (f) => {
    if (f && !f.ops.includes(addOp.value)) addOp.value = f.ops[0]
  },
  { immediate: true }
)
watch(
  sortFields,
  (list) => {
    if (!list.find((f) => f.path.join('.') === sortField.value)) sortField.value = list[0]?.path.join('.') ?? ''
  },
  { immediate: true }
)
const isList = computed(() => ['$in', '$notIn', '$between'].includes(addOp.value))
const isNullOp = computed(() => ['$null', '$notNull'].includes(addOp.value))

const bracket = (p: string[]) => p.map((s) => `[${s}]`).join('')
function appendQs(piece: string) {
  const cur = input.value.trim()
  input.value = cur ? `${cur}&${piece}` : piece
}
function typed(type: string, v: string): unknown {
  if (type === 'int' || type === 'number') return v !== '' && !isNaN(Number(v)) ? Number(v) : v
  if (type === 'bool') return v === 'true'
  return v
}
function addFilter() {
  const f = selectedField.value
  if (!f) return
  const vals = isNullOp.value ? ['true'] : isList.value ? addValue.value.split(',').map((s) => s.trim()) : [addValue.value]
  if (mode.value === 'qs') {
    const key = `filters${bracket(f.path)}[${addOp.value}]`
    appendQs(isList.value ? vals.map((v, i) => `${key}[${i}]=${v}`).join('&') : `${key}=${vals[0]}`)
    return
  }
  let doc: any
  try {
    doc = JSON.parse(input.value)
  } catch {
    doc = {}
  }
  doc.filters ??= {}
  let node = doc.filters
  f.path.forEach((seg) => (node = node[seg] ??= {}))
  node[addOp.value] = isNullOp.value ? true : isList.value ? vals.map((v) => typed(f.type, v)) : typed(f.type, vals[0])
  input.value = JSON.stringify(doc, null, 2)
}
function addSort() {
  if (!sortField.value) return
  const entry = `${sortField.value.split('.').join('.')}:${sortDir.value}`
  if (mode.value === 'qs') {
    const n = (input.value.match(/(^|&)sort\[\d+\]=/g) ?? []).length
    appendQs(`sort[${n}]=${entry}`)
    return
  }
  let doc: any
  try {
    doc = JSON.parse(input.value)
  } catch {
    doc = {}
  }
  doc.sort = [...(doc.sort ?? []), entry]
  input.value = JSON.stringify(doc, null, 2)
}
</script>

<template>
  <div class="pg">
    <div class="pg-col">
      <div class="pg-block">
        <div class="pg-tabs" role="tablist">
          <button :class="{ on: mode === 'qs' }" @click="setMode('qs')">GET query string</button>
          <button :class="{ on: mode === 'json' }" @click="setMode('json')">QUERY JSON body</button>
        </div>
        <div class="pg-chips">
          <button v-for="[name, v] in chips" :key="name" class="pg-chip" :class="{ warn: name.startsWith('⚠') }" @click="pickChip(v)">{{ name }}</button>
        </div>
        <textarea v-model="input" spellcheck="false" aria-label="Request input" class="pg-input" :rows="mode === 'json' ? 9 : 4"></textarea>

        <div class="pg-add" v-if="filterFields.length">
          <div class="pg-add-row">
            <span class="pg-add-label">Add filter</span>
            <select v-model="addField" aria-label="Field">
              <option v-for="f in filterFields" :key="f.path.join('.')" :value="f.path.join('.')">{{ f.path.join('.') }}</option>
            </select>
            <select v-model="addOp" aria-label="Operator">
              <option v-for="o in selectedField?.ops ?? []" :key="o" :value="o">{{ o }}</option>
            </select>
            <input v-if="!isNullOp" v-model="addValue" :placeholder="isList ? 'a, b' : 'value'" aria-label="Value" @keydown.enter="addFilter" />
            <button class="pg-btn" @click="addFilter">Add</button>
          </div>
          <div class="pg-add-row" v-if="sortFields.length">
            <span class="pg-add-label">Add sort</span>
            <select v-model="sortField" aria-label="Sort field">
              <option v-for="f in sortFields" :key="f.path.join('.')" :value="f.path.join('.')">{{ f.path.join('.') }}</option>
            </select>
            <select v-model="sortDir" aria-label="Direction">
              <option value="asc">asc</option>
              <option value="desc">desc</option>
            </select>
            <button class="pg-btn" @click="addSort">Add</button>
          </div>
        </div>
      </div>

      <div class="pg-block">
        <div class="pg-tabs">
          <button :class="{ on: schemaView === 'json' }" @click="schemaView = 'json'">Schema (edit me)</button>
          <button :class="{ on: schemaView === 'go' }" @click="schemaView = 'go'">Same schema in Go</button>
          <select class="pg-preset" :value="preset" aria-label="Example schema" @change="loadPreset(($event.target as HTMLSelectElement).value)">
            <option v-for="(_, n) in PRESETS" :key="n" :value="n">Example: {{ n }}</option>
            <option v-if="preset === 'Custom'" value="Custom" disabled>Custom (edited)</option>
          </select>
        </div>
        <textarea v-show="schemaView === 'json'" v-model="schemaText" spellcheck="false" aria-label="Schema JSON" class="pg-input pg-schema" @input="onSchemaInput"></textarea>
        <div v-show="schemaView === 'go'" class="pg-code">
          <div v-if="goHtml" v-html="goHtml"></div>
          <pre v-else>{{ res?.go?.trim() }}</pre>
        </div>
        <p v-if="res?.schemaError" class="pg-schema-error">Schema problem: {{ res.schemaError }}</p>
      </div>
    </div>

    <div class="pg-col">
      <div class="pg-status" :class="{ ok: res?.ok, err: res && !res.ok }">
        <template v-if="loadError">Could not load the engine ({{ loadError }}). Serve the built site over http(s).</template>
        <template v-else-if="!ready">Loading the engine…</template>
        <template v-else-if="res?.schemaError"><b>Fix the schema</b> Your request can run once the schema is valid.</template>
        <template v-else-if="res"><b>{{ res.method }} → {{ res.status }} {{ res.ok ? 'OK' : 'rejected' }}</b> {{ res.ok ? 'Valid. Safe to run.' : res.error }}</template>
      </div>

      <div class="pg-block" v-if="res?.ok">
        <div class="pg-tabs">
          <button :class="{ on: outView === 'query' }" @click="outView = 'query'">Parsed query</button>
          <button :class="{ on: outView === 'sql' }" @click="outView = 'sql'">SQL</button>
          <template v-if="outView === 'sql'">
            <span class="pg-sep"></span>
            <button v-for="d in (['postgres', 'mysql', 'sqlite'] as const)" :key="d" class="pg-pill" :class="{ on: dialect === d }" @click="dialect = d">{{ d }}</button>
          </template>
        </div>
        <JsonTree v-if="outView === 'query' && queryTree" :data="queryTree" title="*snorql.Query" :depth="4" />
        <div v-else-if="outView === 'sql'" class="pg-code">
          <p v-if="sqlOut.error" class="pg-schema-error">{{ sqlOut.error }}</p>
          <div v-else-if="sqlHtml" v-html="sqlHtml"></div>
          <pre v-else>{{ sqlOut.text }}</pre>
          <p class="pg-note">Populate is not part of this statement: one SQL query cannot express it. <code>sql.Loader</code> runs it as one extra query per relation (<a :href="withBase('/integrations/sql#populate')">see how</a>), or use an ORM adapter.</p>
        </div>
      </div>
    </div>
  </div>
</template>

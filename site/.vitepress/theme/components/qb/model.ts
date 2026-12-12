// Query builder model: the editable state, and the pure functions that turn it
// into the query object every output (query string, JSON, qs, ...) derives from.

export interface FieldDef {
  type: string
  filter?: string[]
  sort?: boolean
  select?: boolean
  group?: boolean
  aggregate?: boolean
}
export interface SchemaNode {
  name?: string
  maxLimit?: number
  defaultLimit?: number
  depth?: number
  hidden?: boolean
  fields?: Record<string, FieldDef>
  relations?: Record<string, SchemaNode>
}
export interface FieldInfo {
  path: string[]
  key: string // dotted path, e.g. author.name
  type: string
  ops: string[]
  sort: boolean
  select: boolean
  group: boolean
  aggregate: boolean
}

/** Every field of a schema, relations included (as dotted paths). */
export function listFields(node: SchemaNode | undefined, prefix: string[] = []): FieldInfo[] {
  if (!node) return []
  const out: FieldInfo[] = []
  for (const [name, f] of Object.entries(node.fields ?? {})) {
    out.push({
      path: [...prefix, name],
      key: [...prefix, name].join('.'),
      type: f.type,
      ops: f.filter ?? [],
      sort: !!f.sort,
      select: !!f.select,
      group: !!f.group,
      aggregate: !!f.aggregate
    })
  }
  for (const [rel, r] of Object.entries(node.relations ?? {})) out.push(...listFields(r, [...prefix, rel]))
  return out
}

export function parseSchema(text: string): { schema?: SchemaNode; error?: string } {
  try {
    const s = JSON.parse(text)
    if (!s || typeof s !== 'object' || Array.isArray(s)) return { error: 'The schema must be a JSON object.' }
    return { schema: s as SchemaNode }
  } catch (e) {
    return { error: (e as Error).message }
  }
}

/* ---------- state ---------- */
export interface Cond { id: number; kind: 'cond'; field: string; op: string; value: string; value2: string }
export interface Group { id: number; kind: 'group'; type: 'and' | 'or' | 'not'; children: (Cond | Group)[] }
export interface SortRow { id: number; field: string; dir: 'asc' | 'desc' }
export interface AggRow { id: number; alias: string; func: 'count' | 'sum' | 'avg'; field: string }
export interface PopNode { id: number; relation: string; fields: string[]; sort: SortRow[]; filters: Group; children: PopNode[] }
export interface BuilderState {
  filters: Group
  fields: string[]
  sort: SortRow[]
  start: string
  limit: string
  populateAll: boolean
  populate: PopNode[]
  groupBy: string[]
  agg: AggRow[]
}

let seq = 0
export const nextId = () => ++seq
export const newGroup = (type: Group['type'] = 'and', children: Group['children'] = []): Group => ({ id: nextId(), kind: 'group', type, children })
export const newCond = (field = '', op = '', value = '', value2 = ''): Cond => ({ id: nextId(), kind: 'cond', field, op, value, value2 })
export const newSort = (field = '', dir: 'asc' | 'desc' = 'asc'): SortRow => ({ id: nextId(), field, dir })
export const newAgg = (alias = '', func: AggRow['func'] = 'count', field = ''): AggRow => ({ id: nextId(), alias, func, field })
export const newPop = (relation: string): PopNode => ({ id: nextId(), relation, fields: [], sort: [], filters: newGroup(), children: [] })
export const emptyState = (): BuilderState => ({
  filters: newGroup(), fields: [], sort: [], start: '', limit: '', populateAll: false, populate: [], groupBy: [], agg: []
})

export const NULL_OPS = ['$null', '$notNull']
export const LIST_OPS = ['$in', '$notIn']

/* ---------- values ---------- */
// <input type="number"> + v-model stores a number, so always go through str().
const str = (v: unknown) => (v === undefined || v === null ? '' : String(v))

function typed(type: string, raw: unknown): unknown {
  const v = str(raw).trim()
  if (type === 'int' || type === 'number') return v !== '' && !isNaN(Number(v)) ? Number(v) : v
  if (type === 'bool') return v === 'true'
  if (type === 'date') {
    // <input type="datetime-local"> gives YYYY-MM-DDTHH:mm; the engine wants RFC 3339.
    if (/^\d{4}-\d\d-\d\dT\d\d:\d\d$/.test(v)) return v + ':00Z'
    if (/^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d$/.test(v)) return v + 'Z'
  }
  return v
}

/** The value of a condition, or undefined while it is incomplete. */
export function condValue(c: Cond, f: FieldInfo | undefined): unknown {
  const type = f?.type ?? 'string'
  const v1 = str(c.value)
  const v2 = str(c.value2)
  if (NULL_OPS.includes(c.op)) return v1 !== 'false'
  if (type === 'bool') return v1 === 'false' ? false : true
  if (LIST_OPS.includes(c.op)) {
    const items = v1.split(',').map((s) => s.trim()).filter(Boolean)
    return items.length ? items.map((s) => typed(type, s)) : undefined
  }
  if (c.op === '$between') {
    return v1.trim() && v2.trim() ? [typed(type, v1), typed(type, v2)] : undefined
  }
  return v1.trim() === '' ? undefined : typed(type, v1)
}

/* ---------- filters ---------- */
type Obj = Record<string, any>

function condChain(c: Cond, fields: FieldInfo[]): Obj | undefined {
  if (!c.field || !c.op) return undefined
  const f = fields.find((x) => x.key === c.field)
  const v = condValue(c, f)
  if (v === undefined) return undefined
  const path = c.field.split('.')
  return path.reduceRight<any>((inner, seg) => ({ [seg]: inner }), { [c.op]: v })
}

/**
 * Snorql accepts exactly one child per path level, so a filter inside $and / $or
 * / $not is always a single chain. Only the top level may hold several keys
 * (implicit AND), and only while their first keys are distinct.
 */
export function groupFilter(g: Group, fields: FieldInfo[], root = true): Obj | undefined {
  const chains = g.children
    .map((c) => (c.kind === 'cond' ? condChain(c, fields) : groupFilter(c, fields, false)))
    .filter((x): x is Obj => x !== undefined)
  if (!chains.length) return undefined
  if (g.type === 'or') return { $or: chains }
  if (g.type === 'not') return { $not: chains.length === 1 ? chains[0] : { $and: chains } }
  if (root) {
    const keys = chains.map((c) => Object.keys(c)[0])
    if (new Set(keys).size === keys.length) return Object.assign({}, ...chains)
  }
  return { $and: chains }
}

/* ---------- the query object ---------- */
const sortList = (rows: SortRow[]) => rows.filter((r) => r.field).map((r) => `${r.field}:${r.dir}`)

export function hasContent(n: PopNode, rel: SchemaNode | undefined): boolean {
  return (
    n.fields.length > 0 ||
    sortList(n.sort).length > 0 ||
    groupFilter(n.filters, listFields(rel)) !== undefined ||
    n.children.some((c) => hasContent(c, rel?.relations?.[c.relation]))
  )
}

function popOptions(n: PopNode, rel: SchemaNode | undefined, path: string, notes: string[]): Obj {
  const o: Obj = {}
  if (n.fields.length) o.fields = [...n.fields]
  const s = sortList(n.sort)
  if (s.length) o.sort = s
  const f = groupFilter(n.filters, listFields(rel))
  if (f) o.filters = f
  const kids: Obj = {}
  for (const c of n.children) {
    const cr = rel?.relations?.[c.relation]
    const p = `${path}.${c.relation}`
    if (hasContent(c, cr)) kids[c.relation] = popOptions(c, cr, p, notes)
    else notes.push(`${p} is left out: a nested relation needs at least one of fields, sort or filters.`)
  }
  if (Object.keys(kids).length) o.populate = kids
  return o
}

export function buildQuery(st: BuilderState, schema: SchemaNode | undefined): { query: Obj; notes: string[] } {
  const notes: string[] = []
  const q: Obj = {}
  const fields = listFields(schema)

  const filters = groupFilter(st.filters, fields)
  if (filters) q.filters = filters
  if (st.fields.length) q.fields = [...st.fields]
  const sort = sortList(st.sort)
  if (sort.length) q.sort = sort

  const page: Obj = {}
  if (str(st.start).trim() !== '') page.start = Number(st.start)
  if (str(st.limit).trim() !== '') page.limit = Number(st.limit)
  if (Object.keys(page).length) q.pagination = page

  if (st.populateAll) q.populate = '*'
  else if (st.populate.length) {
    const rel = (n: PopNode) => schema?.relations?.[n.relation]
    const full = st.populate.filter((n) => hasContent(n, rel(n)))
    if (!full.length) {
      // Bare relations: the list form is the only way to ask for them.
      q.populate = st.populate.map((n) => n.relation)
      st.populate.forEach((n) => popOptions(n, rel(n), n.relation, notes))
    } else {
      q.populate = {}
      for (const n of st.populate) {
        if (hasContent(n, rel(n))) q.populate[n.relation] = popOptions(n, rel(n), n.relation, notes)
        else notes.push(`${n.relation} is left out: the list form and the keyed form cannot be mixed, and a keyed relation needs at least one of fields, sort or filters.`)
      }
    }
  }

  if (st.groupBy.length) q.groupBy = [...st.groupBy]
  const agg: Obj = {}
  for (const a of st.agg) {
    if (!a.alias.trim()) continue
    agg[a.alias.trim()] = a.field ? { func: a.func, field: a.field } : { func: a.func }
  }
  if (Object.keys(agg).length) q.agg = agg
  return { query: q, notes }
}

/* ---------- serialisation ---------- */
/** Flatten to bracket notation pairs: filters[a][$eq] / list[0]. */
export function flatten(v: unknown, key = ''): [string, string][] {
  if (Array.isArray(v)) return v.flatMap((x, i) => flatten(x, `${key}[${i}]`))
  if (v && typeof v === 'object') {
    return Object.entries(v).flatMap(([k, x]) => flatten(x, key ? `${key}[${k}]` : k))
  }
  return [[key, String(v)]]
}

export const UNSAFE = /[&#+%\s]|[^\x00-\x7f]/
export function toPairs(q: Obj, encode: 'none' | 'values' | 'all'): string[] {
  const e = encodeURIComponent
  return flatten(q).map(([k, v]) => `${encode === 'all' ? e(k) : k}=${encode === 'none' ? v : e(v)}`)
}
export const hasUnsafe = (q: Obj) => flatten(q).some(([, v]) => UNSAFE.test(v))

/** Multi-line display, the way the reference pages write requests. */
export function toRequest(path: string, pairs: string[]): string {
  if (!pairs.length) return `GET ${path}`
  return `GET ${path}\n` + pairs.map((p, i) => `  ${i === 0 ? '?' : '&'}${p}`).join('\n')
}

const IDENT = /^[A-Za-z_$][\w$]*$/
export function toJs(v: unknown, indent = 0): string {
  const pad = '  '.repeat(indent)
  const inner = '  '.repeat(indent + 1)
  if (Array.isArray(v)) {
    if (v.every((x) => x === null || typeof x !== 'object')) return `[${v.map((x) => toJs(x)).join(', ')}]`
    return `[\n${v.map((x) => inner + toJs(x, indent + 1)).join(',\n')},\n${pad}]`
  }
  if (v && typeof v === 'object') {
    const e = Object.entries(v)
    if (!e.length) return '{}'
    return `{\n${e.map(([k, x]) => `${inner}${IDENT.test(k) ? k : toJs(k)}: ${toJs(x, indent + 1)}`).join(',\n')},\n${pad}}`
  }
  if (typeof v === 'string') return `'${v.replace(/\\/g, '\\\\').replace(/'/g, "\\'").replace(/\n/g, '\\n')}'`
  return String(v)
}

export function jsSnippet(q: Obj, path: string): string {
  const obj = Object.keys(q).length ? toJs(q, 1) : '{}'
  return `import qs from 'qs'

const query = qs.stringify(
  ${obj},
  { encodeValuesOnly: true },
)

const res = await fetch(\`${path}?\${query}\`)`
}

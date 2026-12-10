#!/usr/bin/env bun
// Builds site/public/llms-full.txt: every documentation page flattened to plain
// Markdown (no Vue components, no VitePress containers) so an LLM can ingest
// the whole docs in one request.
//
//   bun site/scripts/build-llms.mjs          # (re)write the file
//   bun site/scripts/build-llms.mjs --check  # exit 1 if it is out of date (CI)
//
// llms.txt (the index) is hand-written; this script only generates llms-full.txt.
import { readFileSync, writeFileSync, existsSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const siteDir = join(dirname(fileURLToPath(import.meta.url)), '..')
const out = join(siteDir, 'public', 'llms-full.txt')

// Reading order matters: concepts first, reference last.
const pages = [
  'guide/introduction.md',
  'guide/getting-started.md',
  'guide/schema.md',
  'query/parameters.md',
  'query/filters.md',
  'query/sort.md',
  'query/pagination.md',
  'query/fields.md',
  'query/populate.md',
  'query/aggregations.md',
  'query/http-query.md',
  'integrations/index.md',
  'integrations/sql.md',
  'integrations/gorm.md',
  'integrations/mongo.md',
  'integrations/custom.md',
  'reference/operators.md',
  'reference/errors.md',
  'reference/security.md',
  'reference/api.md',
]

function clean(src) {
  let s = src.replace(/\r\n/g, '\n')
  s = s.replace(/^---\n[\s\S]*?\n---\n/, '') // front matter

  // ```json-tree depth=3 title="..."  ->  ```json   (title kept as a comment line)
  s = s.replace(/^```json-tree(?:[ \t]+([^\n]*))?$/gm, (_m, attrs = '') => {
    const t = /title="([^"]*)"/.exec(attrs)?.[1]
    return (t ? `*${t}*\n\n` : '') + '```json'
  })

  // <Tabs>/<Tab label="x"> -> bold label before each tab's content
  s = s.replace(/<Tabs[^>]*>\s*/g, '')
  s = s.replace(/<\/Tabs>\s*/g, '')
  s = s.replace(/<Tab label="([^"]*)">\s*/g, '**$1**\n\n')
  s = s.replace(/<\/Tab>\s*/g, '')

  // ::: tip Title ... ::: containers -> blockquotes
  s = s.replace(/^:::[ \t]*(\w+)[ \t]*([^\n]*)\n([\s\S]*?)^:::[ \t]*$/gm, (_m, kind, title, body) => {
    const head = `**${title.trim() || kind[0].toUpperCase() + kind.slice(1)}.**`
    const lines = (head + ' ' + body.trim()).split('\n')
    return lines.map((l) => (l ? `> ${l}` : '>')).join('\n') + '\n'
  })

  // inline presentation markup
  s = s.replace(/<div class="snorql-pipeline">([\s\S]*?)<\/div>/g, (_m, inner) =>
    inner.replace(/<i>[^<]*<\/i>/g, ' -> ').replace(/<[^>]+>/g, '').trim() + '\n')
  s = s.replace(/<div class="snorql-err">([\s\S]*?)<\/div>/g, (_m, inner) => {
    const status = /<span[^>]*>([^<]*)<\/span>/.exec(inner)?.[1] ?? ''
    const msg = /<code>([\s\S]*?)<\/code>/.exec(inner)?.[1] ?? ''
    return `Response: ${status} \`${msg}\`\n`
  })
  s = s.replace(/<p class="lead">([\s\S]*?)<\/p>/g, '$1')
  s = s.replace(/<span class="badge-ok">([^<]*)<\/span>/g, '$1')
  s = s.replace(/<span class="badge-no">([^<]*)<\/span>/g, '$1')
  s = s.replace(/<div class="table-wrap">|<\/div>/g, '')
  s = s.replace(/<a href="([^"]*)">([^<]*)<\/a>/g, '[$2]($1)')
  s = s.replace(/<code>([^<]*)<\/code>/g, '`$1`')
  s = s.replace(/<(strong|b)>([^<]*)<\/\1>/g, '**$2**')
  s = s.replace(/<(em|i)>([^<]*)<\/\1>/g, '*$2*')
  s = s.replace(/&lt;/g, '<').replace(/&gt;/g, '>').replace(/&amp;/g, '&')

  // site-absolute links -> absolute URLs, so they still work out of context
  s = s.replace(/\]\((\/[^)\s]*)\)/g, (_m, p) => `](https://dhimasyulian.github.io/snorql${p})`)

  return s.replace(/\n{3,}/g, '\n\n').trim() + '\n'
}

const header = `# snorql: full documentation

> snorql is a Go library (module github.com/DhimasYulian/snorql, Go 1.26+) that turns
> untrusted URL query strings and JSON request bodies into a validated, typed
> *snorql.Query, restricted by an allow-list Schema you declare. Adapters turn that
> query into SQL, GORM scopes or MongoDB filters and pipelines.

This file is generated from the pages under site/ by site/scripts/build-llms.mjs.
Do not edit it by hand. A shorter index is at llms.txt.

`

const parts = pages.map((p) => {
  const f = join(siteDir, p)
  if (!existsSync(f)) throw new Error(`missing page: ${p}`)
  return `\n<!-- source: site/${p} -->\n\n` + clean(readFileSync(f, 'utf8'))
})

const result = header + parts.join('\n---\n')

if (process.argv.includes('--check')) {
  const current = existsSync(out) ? readFileSync(out, 'utf8') : ''
  if (current !== result) {
    console.error('site/public/llms-full.txt is out of date: run `make llms`')
    process.exit(1)
  }
} else {
  writeFileSync(out, result)
  console.log(`wrote ${out} (${(result.length / 1024).toFixed(0)} KiB)`)
}

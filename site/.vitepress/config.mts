import { defineConfig } from 'vitepress'
import { snorqlLight } from './snorql-theme'
import { snorqlQs } from './snorql-qs'

const base = (process.env.DOCS_BASE ?? '/snorql/') as `/${string}/`

export default defineConfig({
  lang: 'en-US',
  title: 'snorql',
  titleTemplate: ':title · snorql',
  description:
    'Turn untrusted query strings and JSON bodies into a validated Go query. Filters, sort, pagination, populate and aggregations, restricted by a schema you declare.',
  base,
  cleanUrls: true,
  appearance: false, // light mode only
  head: [
    ['link', { rel: 'icon', type: 'image/svg+xml', href: `${base}favicon.svg` }],
    ['meta', { name: 'theme-color', content: '#102C38' }]
  ],

  markdown: {
    theme: snorqlLight,
    languages: [snorqlQs],
    lineNumbers: false,
    config(md) {
      // Wide tables scroll inside their own box instead of overflowing the page.
      md.renderer.rules.table_open = () => '<div class="table-wrap"><table>\n'
      md.renderer.rules.table_close = () => '</table></div>\n'
      // ```json-tree [depth=N] [title="..."]  →  collapsible JSON tree
      // with a "JSON" tab that shows the syntax-highlighted source.
      const fence = md.renderer.rules.fence!
      md.renderer.rules.fence = (tokens, idx, options, env, self) => {
        const token = tokens[idx]
        const m = /^json-tree(?:\s+(.*))?$/.exec(token.info.trim())
        if (!m) return fence(tokens, idx, options, env, self)

        const attrs = m[1] ?? ''
        const depth = /depth=(\d+)/.exec(attrs)?.[1] ?? '3'
        const title = /title="([^"]*)"/.exec(attrs)?.[1] ?? ''

        const saved = token.info
        token.info = 'json'
        const highlighted = fence(tokens, idx, options, env, self)
        token.info = saved

        const raw = md.utils.escapeHtml(token.content)
        const t = md.utils.escapeHtml(title)
        return `<JsonTree raw="${raw}" title="${t}" :depth="${depth}">${highlighted}</JsonTree>\n`
      }
    }
  },

  themeConfig: {
    logo: '/logo.svg',
    siteTitle: 'snorql',
    search: { provider: 'local' },
    outline: { level: [2, 3], label: 'On this page' },
    nav: [
      { text: 'Guide', link: '/guide/getting-started', activeMatch: '/guide/' },
      { text: 'Query reference', link: '/query/parameters', activeMatch: '/query/(?!builder)' },
      { text: 'Query builder', link: '/query/builder' },
      { text: 'Integrations', link: '/integrations/', activeMatch: '/integrations/' },
      { text: 'Reference', link: '/reference/operators', activeMatch: '/reference/' },
      { text: 'Playground', link: '/playground' }
    ],
    sidebar: [
      {
        text: 'Guide',
        items: [
          { text: 'Introduction', link: '/guide/introduction' },
          { text: 'Getting started', link: '/guide/getting-started' },
          { text: 'Defining a schema', link: '/guide/schema' }
        ]
      },
      {
        text: 'Query reference',
        items: [
          { text: 'Parameters overview', link: '/query/parameters' },
          { text: 'Interactive query builder', link: '/query/builder' },
          { text: 'Filters', link: '/query/filters' },
          { text: 'Sort', link: '/query/sort' },
          { text: 'Pagination', link: '/query/pagination' },
          { text: 'Fields', link: '/query/fields' },
          { text: 'Populate', link: '/query/populate' },
          { text: 'Group by & aggregations', link: '/query/aggregations' },
          { text: 'JSON bodies & HTTP QUERY', link: '/query/http-query' }
        ]
      },
      {
        text: 'Running the query',
        items: [
          { text: 'Choosing an adapter', link: '/integrations/' },
          { text: 'SQL builder', link: '/integrations/sql' },
          { text: 'GORM', link: '/integrations/gorm' },
          { text: 'MongoDB', link: '/integrations/mongo' },
          { text: 'Write your own adapter', link: '/integrations/custom' }
        ]
      },
      {
        text: 'Reference',
        items: [
          { text: 'Operators', link: '/reference/operators' },
          { text: 'Errors & status codes', link: '/reference/errors' },
          { text: 'Security & limits', link: '/reference/security' },
          { text: 'Go API', link: '/reference/api' }
        ]
      },
      { text: 'Playground', link: '/playground' }
    ],
    socialLinks: [{ icon: 'github', link: 'https://github.com/DhimasYulian/snorql' }],
    editLink: {
      pattern: 'https://github.com/DhimasYulian/snorql/edit/master/site/:path',
      text: 'Edit this page on GitHub'
    },
    docFooter: { prev: 'Previous', next: 'Next' },
    footer: {
      message: 'Released under the MIT License.',
      copyright: 'snorql · RFC 10008 QUERY ready'
    }
  }
})

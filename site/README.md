# Documentation site

Built with [VitePress](https://vitepress.dev) (Markdown + Vue). Light theme only, flat colors, Inter, navy / misty / hot pink.

```bash
make serve     # builds the WebAssembly playground engine, then http://localhost:5173/snorql/
make site      # production build into site/.vitepress/dist
```

Only Go (for the WebAssembly engine) and [Bun](https://bun.sh) 1.2+ are needed.

## Layout

| Path | What |
| --- | --- |
| `*.md`, `guide/`, `query/`, `integrations/`, `reference/` | Pages. Edit the Markdown. |
| `.vitepress/config.mts` | Navigation, sidebar, search, Shiki setup. |
| `.vitepress/snorql-theme.ts` | Syntax-highlighting colors (Shiki theme). |
| `.vitepress/snorql-qs.ts` | Grammar for the ```` ```qs ```` fences (query strings). |
| `.vitepress/theme/style.css` | All colors and fonts, as CSS variables at the top. |
| `.vitepress/theme/components/` | `JsonTree`, `Tabs`/`Tab`, `Playground`, `QueryBuilder`, `HeroDemo`. |
| `.vitepress/theme/components/qb/` | Query builder internals: `model.ts` (state and query serialisation), the recursive filter/populate editors, the shared engine loader. |
| `public/` | Static files. `snorql.wasm` and `wasm_exec.js` are build outputs (git-ignored). |

The query builder (`query/builder.md`) emits only shapes the engine accepts: when the filter or populate rules change, update `qb/model.ts` and re-check it against the engine.

## Writing pages

- ```` ```go ````, ```` ```sql ````, ```` ```bash ```` ... are highlighted at build time.
- ```` ```qs ```` highlights Snorql query strings.
- ```` ```json-tree ```` renders JSON as a collapsible tree with a "JSON" tab for the highlighted source. Options: `depth=N` (levels open by default), `title="..."`.
- `<Tabs group="req"><Tab label="...">` groups content; tabs with the same `group` switch together.

The example outputs in the query reference (parsed query trees, SQL) were produced by running the real engine.
`$` in query strings needs no escaping inside fences.

`DOCS_BASE` sets the URL prefix (default `/snorql/`, for GitHub Pages project sites).

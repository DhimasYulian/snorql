# AGENTS.md

Guidance for AI coding agents working in this repository. Humans: see README.md.

## What this is

`github.com/DhimasYulian/snorql`: a Go library that parses and validates structured query strings (and HTTP QUERY / JSON bodies) against an allow-list `Schema`. Go 1.26+. The core has no ORM or driver dependency. GORM and MongoDB adapters live in separate repos (`snorql-gorm`, `snorql-mongo`).

## Layout

| Path | What |
| --- | --- |
| `*.go` (root) | Public API: `Parse`, `ParseRequest`, `Schema`/`SchemaBuilder`, `Query`, errors, helpers |
| `internal/parse`, `internal/validate`, `internal/...` | Parsing, building and validation stages (not importable by users) |
| `sql/` | Dependency-free SQL builder (PostgreSQL, MySQL, SQLite) |
| `_example/` | Filter-walker porting contract for new adapters |
| `playground/` | Go to WebAssembly entrypoint used by the docs site |
| `site/` | VitePress docs. Pages are the source of truth for behaviour |
| `site/public/llms.txt` | Hand-written LLM index (keep in sync with the docs) |
| `site/public/llms-full.txt` | Generated. Do not edit; run `make llms` |
| `docs/brand.md` | Brand reference: name, palette, type, logo rules |
| `skills/snorql/SKILL.md` | Agent skill for people *using* Snorql |

## Commands

```bash
make test      # go test -v -race ./...
make lint      # golangci-lint run ./...
make fmt       # gofmt -s -w . and goimports -w .
make fuzz      # fuzz the query-string and JSON parsers
make llms      # regenerate site/public/llms-full.txt after editing docs
make site      # build the docs site
```

## Rules

- Security first: the library sits behind untrusted input. Keep schemas immutable, values bound, identifiers validated, limits enforced, and adapters failing closed. Never add a code path that lets a client reach an undeclared field, operator or relation.
- Public behaviour changes need a test and an update to the matching page under `site/` (then `make llms`).
- Keep the core free of third-party runtime dependencies.
- Parameter names: `filters`, `sort`, `pagination`, `fields`, `populate`, `groupBy`, `agg`.
- Run `make test` and `make lint` before finishing.
- Branding: write **Snorql** in prose and lowercase `snorql` for the wordmark and code. Use the palette and fonts in `docs/brand.md`; no gradients, no new accent colors.

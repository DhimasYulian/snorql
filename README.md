<p align="center"><img src="site/public/logo.svg" width="72" alt="snorql"></p>

# Snorql

[![Go Reference](https://pkg.go.dev/badge/github.com/DhimasYulian/snorql.svg)](https://pkg.go.dev/github.com/DhimasYulian/snorql)
[![Go Report Card](https://goreportcard.com/badge/github.com/DhimasYulian/snorql)](https://goreportcard.com/report/github.com/DhimasYulian/snorql)
[![GitHub release](https://img.shields.io/github/v/release/DhimasYulian/snorql)](https://github.com/DhimasYulian/snorql/releases)

A Go library for parsing and validating structured query strings from URL parameters.

Snorql turns URL query strings like `filters[title][$containsi]=go&sort[0]=createdAt:desc&fields[0]=title` into a typed, validated `Query` object you can use to drive database queries, API filters, or search logic.

## Why?

Building an API means dealing with query parameters like filters, sorting, field selection, pagination. Doing it ad-hoc leads to:

- **Repetitive boilerplate** every endpoint reimplements the same parsing and validation
- **Inconsistent errors** each endpoint reports validation failures differently
- **Security gaps** missing validation leaves your API open to malicious queries
- **Maintenance burden** schema changes require hunting down scattered parsing code

## Install

```bash
go get github.com/DhimasYulian/snorql
```

## Quick Start

```go
package main

import (
    "fmt"
    "net/url"

    "github.com/DhimasYulian/snorql"
)

func main() {
    // 1. Define a schema (what fields/operators are allowed)
    schema, err := snorql.NewSchema("article").
        Filterable("title", snorql.TypeString, snorql.OpEq, snorql.OpContainsi).
        Filterable("views", snorql.TypeInt, snorql.OpGt, snorql.OpLt).
        Sortable("title", "createdAt").
        Selectable("title", "body", "createdAt").
        MaxLimit(100).
        Build()
    if err != nil {
        panic(err)
    }

    // 2. Parse query string values into a validated Query
    values := url.Values{
        "filters[title][$containsi]": {"go"},
        "sort[0]":                    {"createdAt:desc"},
        "fields[0]":                  {"title"},
        "pagination[limit]":          {"25"},
    }

    query, err := snorql.Parse(values, schema)
    if err != nil {
        fmt.Println("validation error:", err)
        return
    }

    fmt.Printf("%+v\n", query)
}
```

## How It Works

Snorql processes query strings through a three-stage pipeline:

```
url.Values  -->  Parse  -->  Build  -->  Validate  -->  *Query
```

1. **Parse** -- Splits URL parameter keys into structured path segments using
   **LHS (left-hand side) bracket notation** — the path structure is encoded in
   the key itself, not the value.
   `filters[title][$containsi]` becomes `["filters", "title", "$containsi"]`.

2. **Build** -- Assembles parsed segments into a typed query tree.
   Produces `Query` with `Filters`, `Fields`, `Sort`, `Pagination`, and `Populates`.

3. **Validate** -- Checks the query against a `Schema` to ensure only declared
   fields, operators, and paths are used. Returns structured errors with context.

## Main Types

| Type          | Description                                                                                                                                           |
| ------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Schema`      | Defines which fields are filterable, sortable, selectable, groupable, and aggregatable, and which relations are available. Built via `SchemaBuilder`. |
| `Query`       | The parsed and validated result. Contains `Filters`, `Fields`, `Sort`, `GroupBy`, `Aggregations`, `Pagination`, and `Populates`.                      |
| `Filter`      | Interface for filter nodes: `Condition`, `And`, `Or`, `Not`.                                                                                          |
| `Condition`   | A leaf filter: a field path + operator + value(s).                                                                                                    |
| `Sort`        | A field path and direction for ordering.                                                                                                              |
| `Aggregation` | A computed aggregate function (`count`, `sum`, `avg`) with an alias and optional field.                                                               |
| `Pagination`  | Optional `Start` and `Limit` values.                                                                                                    |
| `Populate`    | A relation to include, optionally with its own fields, sorts, filters, and nested populates.                                                          |
| `Error`       | Structured validation error with `Kind`, `Path`, `Field`, `Operator`, and `Message`.                                                                  |

## Supported Operators

| Operator      | Constant       | Description                        |
| ------------- | -------------- | ---------------------------------- |
| `$eq`         | `OpEq`         | Equal                              |
| `$ne`         | `OpNe`         | Not equal                          |
| `$gt`         | `OpGt`         | Greater than                       |
| `$gte`        | `OpGte`        | Greater than or equal              |
| `$lt`         | `OpLt`         | Less than                          |
| `$lte`        | `OpLte`        | Less than or equal                 |
| `$in`         | `OpIn`         | In list                            |
| `$notIn`      | `OpNotIn`      | Not in list                        |
| `$between`    | `OpBetween`    | Between two values                 |
| `$contains`   | `OpContains`   | String contains                    |
| `$containsi`  | `OpContainsi`  | String contains (case-insensitive) |
| `$startsWith` | `OpStartsWith` | String starts with                 |
| `$startsWithi`| `OpStartsWithi`| String starts with (case-insensitive) |
| `$endsWith`   | `OpEndsWith`   | String ends with                   |
| `$endsWithi`  | `OpEndsWithi`  | String ends with (case-insensitive) |
| `$null`       | `OpNull`       | Is null (`$null=false` means not null) |
| `$notNull`    | `OpNotNull`    | Is not null                        |

## Query String Syntax

### Filters

```
filters[field][$operator]=value
filters[relation][field][$operator]=value
filters[$and][0][field][$operator]=value
filters[$or][0][field][$operator]=value
filters[$not][field][$operator]=value
```

### Fields (select specific columns)

```
fields[0]=title
fields[1]=body
```

### Sort

```
sort[0]=createdAt:desc
sort[1]=title:asc
```

Direction defaults to `asc` if omitted.

### Group By

```
groupBy[0]=status
groupBy[1]=category
```

Shorthand (single value): `groupBy=status`

Fields must be declared `Groupable` in the schema.

### Aggregations (`agg`)

```
agg[total][func]=count
agg[totalSalary][func]=sum
agg[totalSalary][field]=salary
agg[avgAge][func]=avg
agg[avgAge][field]=age
```

Supported functions: `count`, `sum`, `avg`. The `field` parameter is optional for `count` (defaults to `*`), required for `sum` and `avg`. Fields must be declared `Aggregatable` in the schema.

### Pagination

```
pagination[start]=0
pagination[limit]=25
```

`limit` defaults to the schema's `DefaultLimit` when omitted, so every query
is bounded. Adapters fetch exactly `limit` rows.

### Populate (include relations)

```
populate[0]=author
populate[author][fields][0]=name
populate[author][sort][0]=name:asc
populate[author][filters][name][$eq]=Alice
populate[author][populate][profile][fields][0]=bio
```

Wildcard (select all relations):

```
populate=*
```

## Error Handling

Snorql returns structured errors that you can inspect with `errors.Is` and `errors.As`:

```go
query, err := snorql.Parse(values, schema)
if err != nil {
    var qerr *snorql.Error
    if errors.As(err, &qerr) {
        fmt.Println("kind:", qerr.Kind)       // e.g. ErrOperatorNotAllowed
        fmt.Println("field:", qerr.Field)      // e.g. "title"
        fmt.Println("operator:", qerr.Operator) // e.g. "$containsi"
        fmt.Println("message:", qerr.Message)
    }
}
```

Parse and build errors fail on the first error. Validation errors accumulate across all sections (filters, fields, sort, populate, pagination) and are joined via `errors.Join`.

> **[Try Snorql in your browser →](https://dhimasyulian.github.io/snorql/)** The docs site has a live playground running the real engine (WebAssembly). Build it locally with `make serve`. Full documentation lives in [`site/`](./site).

## HTTP QUERY and JSON bodies

[RFC 10008](https://www.rfc-editor.org/rfc/rfc10008) standardises the HTTP
`QUERY` method: a safe, idempotent, cacheable request that carries the query in
its body, so large filters never hit URL-length limits or end up in access logs.
Snorql accepts it directly:

```go
func list(w http.ResponseWriter, r *http.Request) {
    q, err := snorql.ParseRequest(r, schema)
    if err != nil {
        http.Error(w, err.Error(), snorql.HTTPStatus(r.Method, err))
        return
    }
    w.Header().Set("Accept-Query", snorql.AcceptQuery)
    // ... run q through an adapter ...
}
```

`ParseRequest` reads the URL for `GET`/`HEAD` and the body for `QUERY`/`POST`.
Two body media types are supported: `application/x-www-form-urlencoded`
(the exact bracket syntax) and `application/json`:

```http
QUERY /articles HTTP/1.1
Content-Type: application/json

{
  "filters": {
    "title":  {"$containsi": "go"},
    "views":  {"$between": [10, 500]},
    "$or": [{"status": {"$eq": "draft"}}, {"status": {"$in": ["a", "b"]}}]
  },
  "fields": ["title", "status"],
  "sort": ["createdAt:desc"],
  "pagination": {"limit": 25},
  "populate": {"author": {"fields": ["name"]}}
}
```

The JSON mirrors the bracket syntax one-to-one (objects become path segments,
arrays become indices), so it runs through the same validation and yields an
identical `Query`. Unknown top-level keys, duplicate keys, `null`, invalid
UTF-8, trailing data and excessive nesting are rejected. See
[docs/http-query.md](./docs/http-query.md).

## SQL without an ORM

The optional, dependency-free `snorql/sql` package turns a validated `Query` into
a statement plus bound arguments for PostgreSQL, MySQL or SQLite:

```go
import hsql "github.com/DhimasYulian/snorql/sql"

b := hsql.Builder{Dialect: hsql.Postgres, Table: "articles"}
stmt, err := b.Select(schema, q)
rows, err := db.QueryContext(ctx, stmt.SQL, stmt.Args...)
```

Values are always bound, identifiers are always quoted, and field names are
re-checked against the schema. See [docs/sql.md](./docs/sql.md).

## Adapters

The core has no ORM or driver dependencies. Adapters live in their own modules:

| Adapter | Module | Targets |
| ------- | ------ | ------- |
| GORM    | [`github.com/DhimasYulian/snorql-gorm`](https://github.com/DhimasYulian/snorql-gorm)   | `db.Scopes(...)` and preloads |
| MongoDB | [`github.com/DhimasYulian/snorql-mongo`](https://github.com/DhimasYulian/snorql-mongo) | `bson` filters, find options and aggregation pipelines (mongo-driver v2) |

## Security and limits

Snorql is designed to sit directly behind untrusted input.

- **Allow-list schema.** Only declared fields, operators, relations and
  aggregations (`agg`) are reachable. Operators must be valid for the field type
  (pattern operators are string-only), checked when the schema is built.
- **Resource limits** on every parse (`snorql.DefaultLimits()`): 512 parameters,
  512-byte keys, 1 KiB values, 32 path segments, 100 values per `$in`, 256 KiB
  bodies. Override with `snorql.WithLimits`.
- **Bounded results.** A request without `pagination[limit]` gets the schema's
  default limit (`DefaultLimit`, defaulting to `MaxLimit`); `limit` must be
  1..`MaxLimit`; `start` is capped by `MaxStart`.
- **Safe identifiers.** Aggregation aliases must match
  `[A-Za-z_][A-Za-z0-9_]{0,62}`.
- **Strict mode.** `snorql.Strict()` rejects unknown top-level parameters
  instead of ignoring them (always on for request bodies).
- **Exact numbers.** `TypeInt` keeps full 64-bit precision; `TypeNumber`
  rejects `NaN` and `Inf`.
- **Immutable schemas.** A built `Schema` cannot be modified through its
  getters or its builder.

## Example

The [`_example/`](./_example) directory contains the official porting contract
for integrating Snorql with a database or query builder that does not yet have an
adapter. Its `main.go` demonstrates every Snorql feature and teaches
the filter-walker pattern a new adapter must support:

```bash
go run ./_example
```

See [`_example/README.md`](./_example/README.md) for details on the porting
contract.

## For LLMs and AI agents

- [`llms.txt`](https://dhimasyulian.github.io/snorql/llms.txt): an index of the docs with the rules that are easiest to get wrong.
- [`llms-full.txt`](https://dhimasyulian.github.io/snorql/llms-full.txt): the whole documentation as one plain Markdown file.
- [`skills/snorql/SKILL.md`](./skills/snorql/SKILL.md): an agent skill (workflow, syntax cheat sheet, pitfalls) for adding Snorql to a Go API. Copy `skills/snorql/` into your agent's skills directory, for example `.claude/skills/snorql/`.
- [`AGENTS.md`](./AGENTS.md): conventions for agents working on this repository.

`llms-full.txt` is generated from `site/` with `make llms`.

## License

Snorql is released under the [MIT License](http://www.opensource.org/licenses/MIT).

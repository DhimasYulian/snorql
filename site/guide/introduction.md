# Introduction

<p class="lead">Snorql turns an untrusted query string, or a JSON body, into a <b>validated Go query</b>. You declare once which fields, operators and relations a client may touch. Everything else is rejected before it reaches your database.</p>

## The problem

Every list endpoint ends up needing filtering, sorting and paging. The two usual answers are both painful.

**Hand-rolled** parsing repeats on every endpoint, and every copy is a chance to leak something:

```go
if t := r.URL.Query().Get("title"); t != "" {
    db = db.Where("title LIKE ?", "%"+t+"%") // % and _ are not escaped
}
col := r.URL.Query().Get("sort")
db = db.Order(col)                            // SQL injection
// ...and 40 more lines per endpoint
```

**A generic query language** (GraphQL, OData, a REST filter DSL) gives clients far more power than they need, and you still have to defend it.

Snorql sits in between. Clients get a small, familiar, bracket-style syntax (`filters[title][$containsi]=go`). You get a typed `*snorql.Query` that is guaranteed to contain only what your schema allows.

```go
q, err := snorql.ParseRequest(r, schema)
if err != nil {
    http.Error(w, err.Error(), snorql.HTTPStatus(r.Method, err))
    return
}
stmt, _ := builder.Select(schema, q)
rows, _ := db.QueryContext(ctx, stmt.SQL, stmt.Args...)
```

## How it works

<div class="snorql-pipeline"><span>url.Values or JSON body</span><i>→</i><span>Parse</span><i>→</i><span>Build</span><i>→</i><span class="hot">Validate against Schema</span><i>→</i><span>*snorql.Query</span></div>

1. **Parse** splits each key into path segments using bracket (LHS) notation. `filters[title][$containsi]` becomes `["filters", "title", "$containsi"]`. Resource limits are enforced here, before any schema work.
2. **Build** assembles the segments into a typed tree: `Filters`, `Fields`, `Sort`, `GroupBy`, `Aggregations` (the `agg` parameter), `Pagination` and `Populates`.
3. **Validate** checks the tree against your `Schema`: every field, operator, relation and alias must be declared, and every value is coerced to the field's declared type.

The same request, as a query string and as a JSON body, produces an identical result:

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles
  ?filters[title][$containsi]=go
  &filters[views][$gt]=100
  &sort[0]=views:desc
  &pagination[limit]=10
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "filters": {
    "title": {
      "$containsi": "go"
    },
    "views": {
      "$gt": 100
    }
  },
  "sort": [
    "views:desc"
  ],
  "pagination": {
    "limit": 10
  }
}
```

</Tab>
<Tab label="Parsed query">

```json-tree depth=9 title="*snorql.Query"
{
  "filters": {
    "filters": [
      {
        "field": "title",
        "op": "$containsi",
        "type": "condition",
        "values": [
          "go"
        ]
      },
      {
        "field": "views",
        "op": "$gt",
        "type": "condition",
        "values": [
          100
        ]
      }
    ],
    "type": "and"
  },
  "pagination": {
    "limit": 10
  },
  "sort": [
    {
      "path": [
        "views"
      ],
      "direction": "desc"
    }
  ]
}
```

</Tab>
<Tab label="SQL">

```sql
SELECT * FROM "articles" WHERE ("title" ILIKE $1 ESCAPE '!' AND "views" > $2) ORDER BY "views" DESC LIMIT 10

-- args: ["%go%",100]
```

</Tab>
</Tabs>

A request that steps outside the schema never gets past validation:

```qs
GET /articles?filters[password][$eq]=hunter2
```

<div class="snorql-err"><span class="badge-no">400 Bad Request</span> <code>snorql: unknown field: "password" is not filterable</code></div>

## What is in the box

| Package | What it does |
| --- | --- |
| [`snorql`](/reference/api) | The core: schema builder, query-string and JSON parsing, validation, helpers. No ORM or driver dependencies. |
| [`snorql/sql`](/integrations/sql) | Dependency-free SQL builder for PostgreSQL, MySQL and SQLite. Bound values, quoted identifiers. |
| [`snorql-gorm`](/integrations/gorm) | GORM scopes (`db.Scopes`) and `Preload` for populate. Separate module. |
| [`snorql-mongo`](/integrations/mongo) | `bson` filters, find options and aggregation pipelines (mongo-driver v2). Separate module. |

## Design principles

- **Allow-lists, not block-lists.** A field, operator or relation that is not in your schema does not exist for the client.
- **Typed values.** Values are coerced to `int64`, `float64`, `bool`, `time.Time` or `string` according to the schema, so adapters bind real types, never raw strings.
- **Bounded work.** Every parse is limited in parameter count, key and value size, nesting, list size and body size. Every request gets a bounded page.
- **Fail closed.** Anything an adapter cannot translate is an error. Nothing is silently dropped.
- **One syntax, two transports.** The bracket syntax works in a URL, in a form body and, as JSON, in a `QUERY` body (RFC 10008).

## What Snorql is not

Snorql validates and translates **read queries**. It does not authenticate users, decide who may see which rows, or write data. Row-level rules (for example `tenant_id = ?`) belong in your own code, applied next to the Snorql query. See [Security & limits](/reference/security#authorization-is-yours).

## Next steps

- [Getting started](/guide/getting-started): install, define a schema, handle a request.
- [Defining a schema](/guide/schema): every builder method, field types and the operator matrix.
- [Query reference](/query/parameters): every parameter, with live examples.
- [Playground](/playground): run the real engine in your browser.

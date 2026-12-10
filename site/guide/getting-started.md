# Getting started

<p class="lead">From <code>go get</code> to a working, safe list endpoint in four steps.</p>

## Install

Snorql needs **Go 1.26 or newer**.

```bash
go get github.com/DhimasYulian/snorql
```

The core has no ORM or database driver dependency. Add an adapter only if you want one:

```bash
go get github.com/DhimasYulian/snorql-gorm    # GORM scopes + Preload
go get github.com/DhimasYulian/snorql-mongo   # MongoDB filters + pipelines
```

The SQL builder (`github.com/DhimasYulian/snorql/sql`) ships inside the core module.

## 1. Declare a schema

A schema is the contract between your API and its clients. Build it once at startup and share it: a built `Schema` is immutable and safe for concurrent use.

```go
schema, err := snorql.NewSchema("article").
    Filterable("title", snorql.TypeString, snorql.OpEq, snorql.OpContainsi).
    Filterable("views", snorql.TypeInt, snorql.OpGt, snorql.OpBetween).
    Filterable("status", snorql.TypeString, snorql.OpEq, snorql.OpIn).
    Sortable("title", "views").
    Selectable("id", "title", "views", "status").
    Groupable("status").
    Aggregatable("views").
    MaxLimit(100).
    DefaultLimit(25).
    Build()
if err != nil {
    log.Fatal(err) // every builder mistake is reported here, joined
}
```

See [Defining a schema](/guide/schema) for the full list of methods and rules.

## 2. Parse the request

`ParseRequest` reads the URL query string for `GET` and `HEAD`, and the body for `QUERY` and `POST`:

```go
func list(w http.ResponseWriter, r *http.Request) {
    q, err := snorql.ParseRequest(r, schema, snorql.Strict())
    if err != nil {
        http.Error(w, err.Error(), snorql.HTTPStatus(r.Method, err))
        return
    }
    // q is a validated *snorql.Query
}
```

`snorql.Strict()` rejects unknown top-level parameters, so a typo such as `filter[title]` is an error instead of silently doing nothing. Leave it off only if the same query string carries unrelated parameters. Request bodies are always strict.

Already have a `url.Values`? Call `snorql.Parse(values, schema)` instead.

## 3. Handle errors

Errors are structured. Use `errors.As` to inspect them, and `snorql.HTTPStatus` to choose a status code:

```go
q, err := snorql.ParseRequest(r, schema)
if err != nil {
    var qerr *snorql.Error
    if errors.As(err, &qerr) {
        log.Printf("kind=%v field=%q operator=%q", qerr.Kind, qerr.Field, qerr.Operator)
    }
    http.Error(w, err.Error(), snorql.HTTPStatus(r.Method, err))
    return
}
```

Parse and build errors stop at the first problem. Validation errors are collected across filters, fields, sort, populate and pagination and joined with `errors.Join`. See [Errors & status codes](/reference/errors).

## 4. Run the query

Pick the integration that matches your data layer. All of them receive the same `*snorql.Query`.

<Tabs group="adapter">
<Tab label="database/sql">

```go
import hsql "github.com/DhimasYulian/snorql/sql"

b := hsql.Builder{Dialect: hsql.Postgres, Table: "articles"}
stmt, err := b.Select(schema, q)
if err != nil { /* 500: the query passed snorql but cannot be built */ }

rows, err := db.QueryContext(ctx, stmt.SQL, stmt.Args...)
// SELECT * FROM "articles" WHERE "views" > $1 ORDER BY "title" ASC LIMIT 26
```

</Tab>
<Tab label="GORM">

```go
import snorqlgorm "github.com/DhimasYulian/snorql-gorm"

var articles []Article
err := db.Model(&Article{}).
    Scopes(snorqlgorm.Scopes(schema, q)).
    Find(&articles).Error

```

</Tab>
<Tab label="MongoDB">

```go
import snorqlmongo "github.com/DhimasYulian/snorql-mongo"

filter, _ := snorqlmongo.Filter(schema, q)
opts, _ := snorqlmongo.FindOptions(schema, q)
cur, err := coll.Find(ctx, filter, opts)

// grouping or populate: pipe, _ := snorqlmongo.Pipeline(schema, q)
```

</Tab>
</Tabs>

Every query is bounded: a request without `limit` gets the schema's `DefaultLimit`. See [Pagination](/query/pagination).

## A complete server

```go
package main

import (
    "database/sql"
    "encoding/json"
    "log"
    "net/http"

    "github.com/DhimasYulian/snorql"
    hsql "github.com/DhimasYulian/snorql/sql"
)

func main() {
    schema, err := snorql.NewSchema("article").
        Filterable("title", snorql.TypeString, snorql.OpEq, snorql.OpContainsi).
        Filterable("views", snorql.TypeInt, snorql.OpGt, snorql.OpBetween).
        Sortable("title", "views").
        Selectable("id", "title", "views").
        MaxLimit(100).
        Build()
    if err != nil {
        log.Fatal(err)
    }

    var db *sql.DB // open your database here
    b := hsql.Builder{Dialect: hsql.Postgres, Table: "articles"}

    list := func(w http.ResponseWriter, r *http.Request) {
        q, err := snorql.ParseRequest(r, schema, snorql.Strict())
        if err != nil {
            http.Error(w, err.Error(), snorql.HTTPStatus(r.Method, err))
            return
        }
        stmt, err := b.Select(schema, q)
        if err != nil {
            http.Error(w, "internal error", http.StatusInternalServerError)
            return
        }
        rows, err := db.QueryContext(r.Context(), stmt.SQL, stmt.Args...)
        if err != nil {
            http.Error(w, "internal error", http.StatusInternalServerError)
            return
        }
        defer rows.Close()

        var items []map[string]any
        // ... scan rows into items ...

        if r.Method == snorql.MethodQuery {
            w.Header().Set("Accept-Query", snorql.AcceptQuery)
        }
        json.NewEncoder(w).Encode(map[string]any{"data": items})
    }

    mux := http.NewServeMux()
    mux.HandleFunc("GET /articles", list)
    mux.HandleFunc("QUERY /articles", list) // RFC 10008
    log.Fatal(http.ListenAndServe(":8080", mux))
}
```

Try it:

```bash
# query string
curl -G 'localhost:8080/articles' \
  --data-urlencode 'filters[title][$containsi]=go' \
  --data-urlencode 'sort[0]=views:desc'

# HTTP QUERY with a JSON body
curl -X QUERY 'localhost:8080/articles' \
  -H 'Content-Type: application/json' \
  -d '{"filters":{"views":{"$gt":100}},"sort":["views:desc"]}'
```

::: tip Escaping in the shell
`$` is special in most shells and `[` `]` are special in `curl` globbing. Use `curl -G --data-urlencode` (as above) or single quotes with `--globoff`.
:::

## Next steps

- [Defining a schema](/guide/schema)
- [Parameters overview](/query/parameters)
- [Choosing an adapter](/integrations/)
- [Playground](/playground)

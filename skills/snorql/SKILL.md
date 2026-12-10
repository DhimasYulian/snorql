---
name: snorql
description: Use when adding or changing filtering, sorting, pagination, field selection, populate/relations, group-by or aggregation on a Go HTTP API, or when code imports github.com/DhimasYulian/snorql (or snorql-gorm, snorql-mongo, snorql/sql). Covers declaring the allow-list Schema, parsing query strings or HTTP QUERY/JSON bodies safely, mapping errors to HTTP status, and running the validated query with database/sql, GORM or MongoDB.
---

# Snorql

Snorql turns untrusted query strings (`filters[title][$containsi]=go&sort[0]=views:desc`) and JSON bodies into a validated `*snorql.Query`. A `Schema` is an allow-list: anything not declared in it is rejected. Adapters translate the query for a datastore.

Snorql checks the **shape** of a query. It does not decide who may see which rows. Add tenant/owner conditions yourself.

Full docs for lookups: https://dhimasyulian.github.io/snorql/llms-full.txt (index: https://dhimasyulian.github.io/snorql/llms.txt). If the repo is checked out, the same pages are under `site/`.

## Workflow

1. **Check the Go version.** The module needs Go 1.26+.
2. **Install** only what is used:
   ```bash
   go get github.com/DhimasYulian/snorql
   go get github.com/DhimasYulian/snorql-gorm    # only for GORM
   go get github.com/DhimasYulian/snorql-mongo   # only for MongoDB
   ```
   The SQL builder (`github.com/DhimasYulian/snorql/sql`) is in the core module.
3. **Declare a schema once at startup** (package-level var or constructor). Start small: declare only what clients need.
   ```go
   schema, err := snorql.NewSchema("article").
       Filterable("id", snorql.TypeInt, snorql.OpEq, snorql.OpIn).
       Filterable("title", snorql.TypeString, snorql.OpEq, snorql.OpContainsi).
       Filterable("views", snorql.TypeInt, snorql.OpGt, snorql.OpBetween).
       Sortable("title", "views").
       Selectable("id", "title", "views").
       MaxLimit(100).DefaultLimit(25).
       Build()
   if err != nil { log.Fatal(err) }
   ```
4. **Parse in the handler**, with `Strict()`, and map errors to status:
   ```go
   q, err := snorql.ParseRequest(r, schema, snorql.Strict())
   if err != nil {
       http.Error(w, err.Error(), snorql.HTTPStatus(r.Method, err))
       return
   }
   ```
   Use `snorql.Parse(r.URL.Query(), schema, ...)` if you only have `url.Values`.
5. **Add authorization yourself** (tenant, owner, soft-delete) outside the client-controlled query.
6. **Run the query** with an adapter:
   - `database/sql`:
     ```go
     b := sq.Builder{Dialect: sq.Postgres, Table: "articles"}
     stmt, err := b.Select(schema, q) // error here = 500, the query already passed validation
     rows, err := db.QueryContext(ctx, stmt.SQL, stmt.Args...)
     ```
     For a tenant filter or a join, use `b.Parts(schema, q)` and compose the statement.
   - GORM: `db.Model(&Article{}).Scopes(snorqlgorm.Scopes(schema, q)).Find(&rows).Error`
   - MongoDB: `filter, _ := snorqlmongo.Filter(schema, q)`, `opts, _ := snorqlmongo.FindOptions(schema, q)`, `coll.Find(ctx, filter, opts)`; use `snorqlmongo.Pipeline` for group, aggregate or populate.
7. **Test** with real query strings, including rejected ones (undeclared field, wrong operator, `limit=0`). See `snorql_test.go` for the pattern.

## Query syntax cheat sheet

| Want | Query string |
| --- | --- |
| Filter | `filters[title][$containsi]=go` |
| Through a relation | `filters[author][name][$eq]=Ada` |
| In / between | `filters[id][$in][0]=3&filters[id][$in][1]=6`, `filters[views][$between][0]=100&filters[views][$between][1]=500` |
| Or / and / not | `filters[$or][0][status][$eq]=draft`, `filters[$and][0]...`, `filters[$not][status][$eq]=x` |
| Null checks | `filters[deletedAt][$null]=true` (`=false` means NOT NULL) |
| Sort | `sort[0]=views:desc&sort[1]=title:asc` |
| Select fields | `fields[0]=title&fields[1]=views` |
| Pagination | `pagination[start]=0&pagination[limit]=25` |
| Populate | `populate[0]=author`, `populate[author][fields][0]=name`, `populate=*` |
| Group / aggregate | `groupBy[0]=status&agg[total][func]=count&agg[sumViews][func]=sum&agg[sumViews][field]=views` |

Operators: `$eq $ne $gt $gte $lt $lte $in $notIn $between $contains $containsi $startsWith $startsWithi $endsWith $endsWithi $null $notNull`. JSON bodies (`QUERY` or `POST`, `application/json`) mirror this one-to-one: objects are path segments, arrays are indices.

## Pitfalls

- `$in`, `$notIn`, `$between` need indexed values. `filters[id][$in]=1,2` is an error.
- The aggregation parameter is `agg`.
- Pattern operators (`$contains*`, `$startsWith*`, `$endsWith*`) are string-only; booleans take only `$eq $ne $null $notNull`. Wrong declarations fail at `Build()`, so check its error.
- Use `TypeInt` for ids and counters (`TypeNumber` is float64 and loses precision above 2^53). Dates must be RFC 3339.
- Capabilities are independent: filterable does not make a field sortable or selectable.
- Omitted `limit` becomes `DefaultLimit` (never unbounded). `limit` must be 1..`MaxLimit` (max 1000); `start` is capped by `MaxStart`.
- Grouped queries: `fields` and `sort` must be `groupBy` fields; `agg` `sum`/`avg` fields must be `Aggregatable`, `groupBy` fields `Groupable`. Aliases match `[A-Za-z_][A-Za-z0-9_]{0,62}`.
- Nested populate rejected with `ErrNestingTooDeep`: raise `maxDepth` on the **inner** relation. `snorql.Hidden()` keeps a relation out of `populate=*`.
- `Builder.Select` rejects populate. Use `sql.Loader` with a `Link` per relation (`Find` or `Populate`); it runs one validated `IN (...)` statement per relation, not one per row.
- GORM and the SQL builder cannot filter or sort through a relation path; use `populate[rel][filters]` (GORM) instead. Adapters fail closed, so these show up as errors, not as silently wider results.
- Never make password hashes or internal columns `Selectable`. Do not make tenant/owner columns `Filterable` unless clients should pick them. `$containsi`, `$contains`, `$endsWith` cannot use a plain index.
- Without `snorql.Strict()`, unknown top-level parameters are silently ignored in query strings.
- The GORM and Mongo adapters are separate modules (`snorql-gorm`, package `snorqlgorm`; `snorql-mongo`, package `snorqlmongo`), not packages of the core module.

## Error handling

```go
var qerr *snorql.Error
if errors.As(err, &qerr) { /* qerr.Kind, .Path, .Field, .Operator, .Message */ }
if errors.Is(err, snorql.ErrUnknownField) { /* ... */ }
```

`snorql.HTTPStatus(method, err)`: 400 for syntax, limits and (on GET) schema failures; 422 for schema failures on QUERY/POST; 413 body too large; 415 media type; 405 method; 500 for a nil schema or a non-snorql error. Validation errors are collected (`errors.Join`); parse errors stop at the first.

## Writing an adapter for another datastore

Copy the filter-walker in `_example/main.go`: type-switch over `snorql.Filter` (`Condition`, `And`, `Or`, `Not`), read typed values from `Condition.Values`, escape patterns with `snorql.EscapeLike`/`EscapeLikeWith`, detect value-less operators with `snorql.IsNullOperator`/`IsNotNullOperator`, and return an error for anything you cannot translate.

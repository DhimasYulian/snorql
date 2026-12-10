# MongoDB

<p class="lead"><a href="https://github.com/DhimasYulian/snorql-mongo">snorql-mongo</a> turns a validated Snorql query into a filter, find options or an aggregation pipeline, using the official Go driver <b>v2</b>.</p>

```bash
go get github.com/DhimasYulian/snorql-mongo
```

## Find

```go
import (
    "github.com/DhimasYulian/snorql"
    snorqlmongo "github.com/DhimasYulian/snorql-mongo"
)

q, err := snorql.ParseRequest(r, schema)

filter, err := snorqlmongo.Filter(schema, q)
opts, err := snorqlmongo.FindOptions(schema, q) // never nil
cur, err := coll.Find(ctx, filter, opts)

var docs []bson.M
err = cur.All(ctx, &docs)
```

`FindOptions` covers fields, sort, skip and limit. Queries that group, aggregate or populate return `snorqlmongo.ErrUnsupported`; use a pipeline.

## Aggregate

```go
pipe, err := snorqlmongo.Pipeline(schema, q)
cur, err := coll.Aggregate(ctx, pipe)
```

Stage order: `$match`, `$group`, `$sort`, `$skip`, `$limit`, `$lookup`, `$project`.

- Grouping happens **before** pagination, so limit and skip page over groups.
- Grouped results carry the key in `_id`: `{_id: v}` for one `groupBy` field, `{_id: {a: v, b: w}}` for several.
- `$lookup` runs after `$limit`, so only returned rows are joined. Its results are always arrays, including for to-one relations.
- `populate=*` expands to every relation not declared `snorql.Hidden()`.

## Counting with a facet

`snorqlmongo.PipelineFacet` returns one `$facet` stage producing `{results: [...], totalCount: [{totalCount: n}]}`, with an exact count (groups for grouped queries). The facet output is a single BSON document and is subject to the 16 MiB limit.

## Naming and values

Customise collection names, local and foreign fields, field names and value conversion with a `Translator`:

```go
tr := snorqlmongo.Translator{
    CollectionName: func(rel string) string { return rel + "s" },   // default
    LocalField:     func(rel string) string { return rel + "_id" }, // default
    ForeignField:   "_id",                                          // default
    FieldName: func(f string) string {
        if f == "id" {
            return "_id"
        }
        return f
    },
    Value: func(field string, v any) (any, error) {
        if field == "id" {
            return bson.ObjectIDFromHex(v.(string))
        }
        return v, nil
    },
}
filter, err := tr.Filter(schema, q)
```

## Behaviour to know

- **Fail closed.** A filter or sort through a relation path, an undeclared field, an invalid alias or an unknown function is an error.
- **Re-validation.** Fields and operators are re-checked against the schema.
- **Semantics differ from SQL.** `$ne` and `$notIn` also match documents where the field is missing, and `$null` matches both `null` and missing.
- **Pattern operators** use `$regex` with the user's text quoted, so it matches literally. They cannot use a plain index.
- **`$lookup` with a `pipeline`** needs MongoDB 5.0 or newer.

## Testing

```bash
go test ./...                  # unit tests, no server needed
go test -tags mongo ./...      # integration tests; SNORQL_TEST_MONGODB_URI overrides mongodb://localhost:27017
```

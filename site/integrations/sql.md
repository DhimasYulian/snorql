# SQL builder

<p class="lead"><code>github.com/DhimasYulian/snorql/sql</code> converts a validated <code>*snorql.Query</code> into SQL text and bound arguments for PostgreSQL, MySQL or SQLite. It imports only the standard library and Snorql.</p>

```go
import hsql "github.com/DhimasYulian/snorql/sql"

b := hsql.Builder{Dialect: hsql.Postgres, Table: "public.articles"}

stmt, err := b.Select(schema, q)   // SELECT ... WHERE ... ORDER BY ... LIMIT ...
rows, err := db.QueryContext(ctx, stmt.SQL, stmt.Args...)

total, err := b.Count(schema, q)   // exact COUNT(*) of the filtered set
parts, err := b.Parts(schema, q)   // individual clauses, to compose your own statement
```

## Builder fields

| Field | Meaning |
| --- | --- |
| `Dialect` | `hsql.Postgres`, `hsql.MySQL` or `hsql.SQLite`. Required. |
| `Table` | Table name, optionally schema-qualified. Required for `Select` and `Count`. |
| `Column` | Maps a Snorql field name to a column. Default `hsql.SnakeCase` (`publishedAt` becomes `published_at`). |
| `IgnorePopulate` | Skip populate instead of returning `ErrUnsupported`. |

## What each dialect produces

| | PostgreSQL | MySQL | SQLite |
| --- | --- | --- | --- |
| Placeholders | `$1, $2` | `?` | `?` |
| Identifiers | `"name"` | `` `name` `` | `"name"` |
| `$containsi`, `$startsWithi`, `$endsWithi` | `ILIKE` | `LOWER(c) LIKE LOWER(?)` | `LOWER(c) LIKE LOWER(?)` |

`LIKE` patterns use `ESCAPE '!'`, with `%`, `_` and `!` escaped by `snorql.EscapeLikeWith`. That works in all three dialects; a backslash escape does not (MySQL reads `'\'` as an unterminated string).

## Example

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles
  ?filters[title][$containsi]=go
  &filters[$or][0][status][$eq]=draft
  &filters[$or][1][views][$gte]=500
  &sort[0]=views:desc
  &pagination[start]=20
  &pagination[limit]=10
```

</Tab>
<Tab label="SQL">

```sql
SELECT * FROM "articles" WHERE (("status" = $1 OR "views" >= $2) AND "title" ILIKE $3 ESCAPE '!') ORDER BY "views" DESC LIMIT 10 OFFSET 20

-- args: ["draft",500,"%go%"]
```

</Tab>
</Tabs>

## Guarantees

- Values are **bound**, never concatenated.
- Table, column and alias names are **quoted**, with embedded quotes doubled.
- Every field is **re-checked against the schema** (filterable with that operator, selectable, sortable, groupable, aggregatable).
- Raw values of hand-built conditions are coerced with the schema's field type.

## Counting

`Count` returns an exact `COUNT(*)` for the filtered set, ignoring pagination. Use it only when a client really needs a total:

```go
total, err := b.Count(schema, q)
```

## Composing your own statement

`Parts` hands back the clauses separately, so you can add a join, a tenant filter or a hint:

```go
parts, err := b.Parts(schema, q)
// parts.Columns, parts.Where (+ parts.Args), parts.GroupBy, parts.OrderBy, parts.Limit, parts.Offset
// assemble: SELECT <columns> FROM articles a JOIN ... WHERE <parts.Where> AND a.tenant_id = $n ...
```

## Semantics to know

- `$ne` and `$notIn` follow SQL `NULL` semantics: rows where the column is `NULL` do not match. Combine with `$null` if you need them.
- `$contains`, `$startsWith` and `$endsWith` are case-sensitive on PostgreSQL. MySQL and SQLite follow the column collation.
- Grouped queries select the `groupBy` columns plus the aggregates. Core validation guarantees selected fields and sort keys are group columns.
- The statement uses exactly `LIMIT limit`.

## Not supported

These return `ErrUnsupported`:

- **Filtering or sorting through a relation** (`filters[author][name]...`) needs a `JOIN`. Use `Parts` with your own join, or an ORM adapter.
- **Populate.** One statement cannot express it. Set `IgnorePopulate` and load relations yourself:

```go
for _, p := range snorql.ResolvePopulates(schema, q) {
    rel, _ := schema.Relation(p.Relation)
    sub := snorql.PopulateQuery(p)
    stmt, err := hsql.Builder{Dialect: d, Table: "authors"}.Select(rel.Target, sub)
    // add your own "WHERE author_id IN (...)" via Parts if needed
}
```

## Errors

`ErrInvalid` (the query does not match the schema), `ErrUnsupported`, and `ErrConfig` (a bad `Builder`). Test them with `errors.Is`.

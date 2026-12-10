# SQL builder

<p class="lead"><code>github.com/DhimasYulian/snorql/sql</code> converts a validated <code>*snorql.Query</code> into SQL text and bound arguments for PostgreSQL, MySQL or SQLite. It imports only the standard library and Snorql.</p>

```go
import sq "github.com/DhimasYulian/snorql/sql"

b := sq.Builder{Dialect: sq.Postgres, Table: "public.articles"}

stmt, err := b.Select(schema, q)   // SELECT ... WHERE ... ORDER BY ... LIMIT ...
rows, err := db.QueryContext(ctx, stmt.SQL, stmt.Args...)

total, err := b.Count(schema, q)   // exact COUNT(*) of the filtered set
parts, err := b.Parts(schema, q)   // individual clauses, to compose your own statement
```

## Builder fields

| Field | Meaning |
| --- | --- |
| `Dialect` | `sq.Postgres`, `sq.MySQL` or `sq.SQLite`. Required. |
| `Table` | Table name, optionally schema-qualified. Required for `Select` and `Count`. |
| `Column` | Maps a Snorql field name to a column. Default `sq.SnakeCase` (`publishedAt` becomes `published_at`). |
| `IgnorePopulate` | Skip populate instead of returning `ErrUnsupported`. The [`Loader`](#populate) sets it for the root query. |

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
- **Populate in a single statement.** One statement cannot express it, so `Select` fails with `ErrUnsupported` (or skips populate when `IgnorePopulate` is set). Use the [`Loader`](#populate) below.

## Populate

A `Loader` runs the extra statements populate needs: **one per relation per level**, however many parent rows there are, never one per row. Joining `articles` to `authors` would duplicate rows and cannot build nested objects, so each relation is a separate, schema-validated `SELECT ... WHERE key IN (...)`.

A `Schema` knows a relation exists but not which columns join it, so register a `Link` for each one, keyed by schema name and relation name:

```go
l := sq.Loader{
    Builder: sq.Builder{Dialect: sq.Postgres, Table: "articles"},
    Links: map[sq.RelationRef]sq.Link{
        {Schema: "article", Relation: "author"}:   {Kind: sq.BelongsTo, Table: "authors",  LocalKey: "author_id", RelatedKey: "id"},
        {Schema: "article", Relation: "comments"}: {Kind: sq.HasMany,   Table: "comments", LocalKey: "id",        RelatedKey: "article_id"},
        {Schema: "article", Relation: "tags"}: {
            Kind: sq.ManyToMany, Table: "tags", LocalKey: "id", RelatedKey: "id",
            JoinTable: "article_tags", JoinLocalKey: "article_id", JoinRelatedKey: "tag_id",
        },
        {Schema: "author", Relation: "profile"}: {Kind: sq.HasOne, Table: "profiles", LocalKey: "id", RelatedKey: "author_id"},
    },
}

rows, err := l.Find(ctx, db, schema, q) // root query + populate
```

`db` is anything with `QueryContext` returning `*sql.Rows`: `*sql.DB`, `*sql.Tx` or `*sql.Conn`. If you run the root statement yourself (for example with `IgnorePopulate` and your own joins or tenant filter), call `l.Populate(ctx, db, schema, q, rows)` on the rows you scanned into `[]map[string]any`.

| Kind | Key on the owner | Key on the related table | Result |
| --- | --- | --- | --- |
| `BelongsTo` | `LocalKey` (`author_id`) | `RelatedKey` (`id`) | object, or `null` |
| `HasOne` | `LocalKey` (`id`) | `RelatedKey` (`author_id`) | object, or `null` |
| `HasMany` | `LocalKey` (`id`) | `RelatedKey` (`article_id`) | array, `[]` when empty |
| `ManyToMany` | `LocalKey` (`id`) | `RelatedKey` (`id`), through `JoinTable` | array, `[]` when empty |

All `Link` names are **column names**, quoted like every other identifier. Rows are maps keyed by column name, and `[]byte` values are returned as strings.

What the loader guarantees:

- Each populated relation's `fields`, `filters`, `sort` and nested `populate` are validated against **that relation's own schema**, through the same `Builder.Parts` code as the root query. The `maxDepth` of each relation is enforced.
- The whole populate tree is validated **before any statement runs**. A relation with no `Link`, an invalid `Link`, or an unknown relation fails with `ErrConfig` or `ErrInvalid` even when the tables are empty.
- Join keys are **bound** in `IN (...)` lists of at most `BatchSize` keys (default 500). `NULL` keys match nothing.
- Each relation loads at most `MaxRows` rows (default 1000) per level; more fails with `ErrLimit` instead of filling memory. The root query of `Find` is limited by the query's own pagination.
- Join columns the client did not select (the `fields` list) are fetched anyway and **removed again**, so they never leak into the response.
- `populate=*` expands to the relations that are not `Hidden`, and each of them needs a `Link`.

Things to know:

- Related rows are shared: two articles with the same author point at the same `map`. Copy it before mutating one of them.
- A `ManyToMany` with a `sort` that needs more keys than `BatchSize` returns `ErrUnsupported`, because ordering across separate batches would be wrong. Raise `BatchSize`.
- Key types must agree after normalisation (integers compare as `int64`, `[]byte` as `string`). A text key never matches an integer key.
- A populated relation is stored under its relation name. If the parent row already has a column of that name, the loader fails with `ErrConfig` rather than overwrite it.
- A grouped query (`groupBy`, `agg`) cannot be populated.

## Errors

`ErrInvalid` (the query does not match the schema), `ErrUnsupported`, `ErrConfig` (a bad `Builder`, `Loader` or `Link`) and `ErrLimit` (a populate matched more than `MaxRows`). Test them with `errors.Is`.

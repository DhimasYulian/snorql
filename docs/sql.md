# snorql/sql

`github.com/DhimasYulian/snorql/sql` converts a validated `*snorql.Query` into SQL
text and bound arguments. It imports only the standard library and Snorql.

```go
import hsql "github.com/DhimasYulian/snorql/sql"

b := hsql.Builder{Dialect: hsql.Postgres, Table: "public.articles"}

stmt, err := b.Select(schema, q)            // SELECT ... WHERE ... ORDER BY ... LIMIT ...
rows, err := db.QueryContext(ctx, stmt.SQL, stmt.Args...)

total, err := b.Count(schema, q)            // exact COUNT(*) of the filtered set
parts, err := b.Parts(schema, q)            // individual clauses, to compose your own statement
```

## Builder

| Field | Meaning |
| ----- | ------- |
| `Dialect` | `Postgres`, `MySQL` or `SQLite` (required). |
| `Table` | Table name, optionally schema-qualified. Required for `Select`/`Count`. |
| `Column` | Maps a Snorql field to a column. Default `hsql.SnakeCase` (`createdAt` → `created_at`). |
| `IgnorePopulate` | Skip populate instead of returning `ErrUnsupported`. |

## What each dialect produces

| | Postgres | MySQL | SQLite |
| - | - | - | - |
| Placeholders | `$1, $2` | `?` | `?` |
| Identifiers | `"x"` | `` `x` `` | `"x"` |
| `$containsi` | `ILIKE` | `LOWER(c) LIKE LOWER(?)` | `LOWER(c) LIKE LOWER(?)` |

LIKE patterns use `ESCAPE '!'` with `%`, `_` and `!` escaped by
`snorql.EscapeLikeWith`, which is valid in all three dialects (a backslash escape
is not portable: MySQL reads `'\'` as an unterminated string).

## Guarantees

- Values are **bound**, never concatenated.
- Table, column and alias names are **quoted** with embedded quotes doubled.
- Every field is **re-checked against the schema** (filterable with the operator
  allowed, selectable, sortable, groupable, aggregatable), so a hand-built
  `Query` that never went through `snorql.Parse` cannot reach an undeclared
  column.
- Raw values of hand-built conditions are coerced with the schema's field type.

## Semantics to be aware of

- `$ne` and `$notIn` follow SQL NULL semantics: rows with a NULL column do not
  match. Combine with `$null` if you need them.
- `$contains`, `$startsWith`, `$endsWith` are case-sensitive on PostgreSQL;
  MySQL and SQLite follow the column collation. `$containsi`, `$startsWithi`
  and `$endsWithi` are always case-insensitive.
- Pagination fetches exactly `limit` rows.
- Grouped queries select the `groupBy` columns plus the aggregates
  (`COUNT(*) AS "alias"`). Core validation guarantees selected fields and sort
  keys are group columns.

## Not supported (returns `ErrUnsupported`)

- Filtering or sorting through a relation (`filters[author][name]...`): needs a
  JOIN. Use `Parts` with your own join, or an ORM adapter.
- Populate: one statement cannot express it. Set `IgnorePopulate` and load
  relations yourself:

```go
for _, p := range snorql.ResolvePopulates(schema, q) {
    rel, _ := schema.Relation(p.Relation)
    sub := snorql.PopulateQuery(p)
    stmt, err := hsql.Builder{Dialect: d, Table: "authors"}.Select(rel.Target, sub)
    // add your own "WHERE author_id IN (...)" via Parts if needed
}
```

## Errors

`ErrInvalid` (query does not match the schema), `ErrUnsupported`, `ErrConfig`
(bad Builder). Use `errors.Is`.

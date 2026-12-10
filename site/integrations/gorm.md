# GORM

<p class="lead"><a href="https://github.com/DhimasYulian/snorql-gorm">snorql-gorm</a> turns a validated Snorql query into GORM clauses with <code>db.Scopes</code>.</p>

```bash
go get github.com/DhimasYulian/snorql-gorm
```

```go
import (
    "github.com/DhimasYulian/snorql"
    snorqlgorm "github.com/DhimasYulian/snorql-gorm"
)

q, err := snorql.ParseRequest(r, schema)
if err != nil { /* 400 or 422 */ }

var articles []Article
err = db.Model(&Article{}).
    Scopes(snorqlgorm.Scopes(schema, q)).
    Find(&articles).Error

```

## What it applies

| Snorql | GORM |
| --- | --- |
| `fields`, `groupBy`, `agg` | `SELECT` with dialect-quoted columns; `COUNT/SUM/AVG(...) AS "alias"` |
| `filters` | `WHERE` tree: typed values, `ESCAPE '!'` LIKE, correct `AND`/`OR`/`NOT` grouping |
| `sort` | `ORDER BY` |
| `groupBy` | `GROUP BY` |
| `pagination` | `LIMIT` and `OFFSET` |
| `populate`, `populate=*` | `Preload`, with per-relation fields, sort, filters and max depth |

## Behaviour to know

- **Fail closed.** Anything that cannot be translated safely (a filter or sort through a relation path, an undeclared field, an unknown relation, an invalid alias) is recorded with `db.AddError` and shows up on `db.Error`. Nothing is dropped silently.
- **Relation filters.** Filtering by a related table's column (`filters[author][name]`) needs a join and is not supported. Filter inside `populate[author][filters]` instead.
- **Relation names.** The Snorql relation `author` maps to the GORM field `Author`. Use `snorqlgorm.WithRelationName` if your field names differ.
- **NULL semantics.** `$ne` and `$notIn` follow SQL: rows with `NULL` do not match.
- **`$containsi`, `$startsWithi` and `$endsWithi`** are `LOWER(col) LIKE LOWER(?)` and cannot use a plain index.
- **Nested populate with `fields`** automatically keeps the key columns GORM needs to attach rows.

## Testing

```bash
go test ./...                    # SQLite, in memory
go test -tags postgres ./...     # needs PostgreSQL; SNORQL_TEST_PG_DSN overrides the default DSN
```

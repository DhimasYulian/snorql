# Operators

<p class="lead">The complete operator set. Each operator must be declared per field in your schema, and must make sense for the field's type.</p>

## Comparison and matching

| Operator | Go constant | Description | Value | Types | PostgreSQL | MongoDB |
| --- | --- | --- | --- | --- | --- | --- |
| `$eq` | `OpEq` | Equal | one | all | `c = $1` | `{c: v}` |
| `$ne` | `OpNe` | Not equal | one | all | `c <> $1` | `{c: {$ne: v}}` |
| `$gt` | `OpGt` | Greater than | one | string, int, number, date | `c > $1` | `$gt` |
| `$gte` | `OpGte` | Greater than or equal | one | string, int, number, date | `c >= $1` | `$gte` |
| `$lt` | `OpLt` | Less than | one | string, int, number, date | `c < $1` | `$lt` |
| `$lte` | `OpLte` | Less than or equal | one | string, int, number, date | `c <= $1` | `$lte` |
| `$in` | `OpIn` | In a list | indexed, 1 to 100 | string, int, number, date | `c IN ($1, $2)` | `$in` |
| `$notIn` | `OpNotIn` | Not in a list | indexed, 1 to 100 | string, int, number, date | `c NOT IN ($1, $2)` | `$nin` |
| `$between` | `OpBetween` | Inclusive range | indexed, exactly 2 | string, int, number, date | `c BETWEEN $1 AND $2` | `$gte` and `$lte` |
| `$contains` | `OpContains` | Contains | one | string | `c LIKE $1 ESCAPE '!'` | `$regex` (quoted) |
| `$containsi` | `OpContainsi` | Contains, case-insensitive | one | string | `c ILIKE $1 ESCAPE '!'` | `$regex` with `i` |
| `$startsWith` | `OpStartsWith` | Starts with | one | string | `c LIKE $1 ESCAPE '!'` | `$regex` anchored `^` |
| `$startsWithi` | `OpStartsWithi` | Starts with, case-insensitive | one | string | `c ILIKE $1 ESCAPE '!'` | `$regex` anchored `^` with `i` |
| `$endsWith` | `OpEndsWith` | Ends with | one | string | `c LIKE $1 ESCAPE '!'` | `$regex` anchored at the end |
| `$endsWithi` | `OpEndsWithi` | Ends with, case-insensitive | one | string | `c ILIKE $1 ESCAPE '!'` | `$regex` anchored at the end with `i` |
| `$null` | `OpNull` | Is null | `true` or `false` | all | `c IS NULL` | `null` or missing |
| `$notNull` | `OpNotNull` | Is not null | `true` or `false` | all | `c IS NOT NULL` | not null |

`$null=false` is normalised to `$notNull`, and `$notNull=false` to `$null`. Booleans support only `$eq`, `$ne`, `$null` and `$notNull`.

## Logical

| Operator | Go type | Takes | Description |
| --- | --- | --- | --- |
| `$and` | `snorql.And` | indexed list of filters | All must match. |
| `$or` | `snorql.Or` | indexed list of filters | At least one must match. |
| `$not` | `snorql.Not` | one filter | Negates its filter. |

Several fields directly under `filters` are joined with an implicit AND. Logical operators nest up to ten levels deep, and each needs at least one filter.

## Value shapes

| Shape | Query string | JSON body |
| --- | --- | --- |
| One value | `filters[views][$gt]=100` | `{"views": {"$gt": 100}}` |
| List | `filters[id][$in][0]=3&filters[id][$in][1]=6` | `{"id": {"$in": [3, 6]}}` |
| Range | `filters[views][$between][0]=1&filters[views][$between][1]=9` | `{"views": {"$between": [1, 9]}}` |
| Null check | `filters[deletedAt][$null]=true` | `{"deletedAt": {"$null": true}}` |

A single value for a list operator (`filters[id][$in]=3`), indexed values for a single-value operator, and nested objects as values are all rejected.

## Semantics that differ by database

- `$ne` and `$notIn` follow SQL `NULL` rules: rows where the column is `NULL` do not match. In MongoDB they also match documents where the field is missing.
- `$contains`, `$startsWith` and `$endsWith` are case-sensitive on PostgreSQL; MySQL and SQLite follow the column collation.
- `$containsi`, `$startsWithi` and `$endsWithi` on MySQL and SQLite are `LOWER(c) LIKE LOWER(?)`.
- Pattern operators cannot use a plain B-tree index.


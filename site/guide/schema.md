# Defining a schema

<p class="lead">A schema declares everything a client is allowed to ask for. Nothing outside it can be reached: not a field, not an operator, not a relation.</p>

## The builder

Start with `snorql.NewSchema(name)`, chain declarations, and finish with `Build()`.

```go
schema, err := snorql.NewSchema("article").
    // what can be filtered, with which operators
    Filterable("title", snorql.TypeString, snorql.OpEq, snorql.OpContainsi, snorql.OpStartsWith).
    Filterable("views", snorql.TypeInt, snorql.OpGt, snorql.OpGte, snorql.OpBetween).
    Filterable("publishedAt", snorql.TypeDate, snorql.OpGt, snorql.OpLt, snorql.OpNull).
    // what can be sorted, selected, grouped and aggregated
    Sortable("title", "views", "publishedAt").
    Selectable("id", "title", "views", "publishedAt").
    Groupable("status").
    Aggregatable("views").
    // related schemas, and how deep a client may reach
    Relation("author", authorSchema, 2).
    Relation("revisions", revisionSchema, 1, snorql.Hidden()).
    // paging limits
    MaxLimit(100).
    DefaultLimit(25).
    MaxStart(10_000).
    Build()
```

| Method | Declares |
| --- | --- |
| `Filterable(name, type, ops...)` | A field that may appear in `filters`, its type, and the operators allowed on it. |
| `Sortable(names...)` | Fields allowed in `sort`. |
| `Selectable(names...)` | Fields allowed in `fields` (projection). |
| `Groupable(names...)` | Fields allowed in `groupBy`. |
| `Aggregatable(names...)` | Fields allowed as the `field` of a `sum` or `avg` aggregation. |
| `Relation(name, target, maxDepth, opts...)` | A named relation to another schema. |
| `MaxLimit(n)` | The largest `pagination[limit]` a client may ask for. Default `100`, hard cap `1000`. |
| `DefaultLimit(n)` | The limit applied when the request has none. Defaults to `MaxLimit`. |
| `MaxStart(n)` | The largest `pagination[start]` offset. Default `1,000,000`. |

Each capability is declared **independently**. A field that is filterable is not automatically sortable or selectable, and the other way round. This is deliberate: you may want clients to filter by `status` without ever seeing it, or select `body` without filtering on it.

## Field types

`Filterable` takes a `FieldType`. The type decides how the raw text of a query value is turned into a Go value, and which operators make sense.

| Constant | Value | Query value is parsed as | Go value |
| --- | --- | --- | --- |
| `snorql.TypeString` | `"string"` | any text | `string` |
| `snorql.TypeInt` | `"int"` | base-10 integer, full 64-bit precision | `int64` |
| `snorql.TypeNumber` | `"number"` | decimal number. `NaN` and `Inf` are rejected | `float64` |
| `snorql.TypeBool` | `"bool"` | `1 t T TRUE true True`, or `0 f F FALSE false False` | `bool` |
| `snorql.TypeDate` | `"date"` | RFC 3339 timestamp, for example `2026-12-06T10:00:00Z` | `time.Time` |

::: tip Prefer TypeInt for ids and counters
`TypeNumber` is a `float64`, which loses precision above 2^53. `TypeInt` keeps every digit of an `int64`.
:::

Values that do not parse are rejected with `ErrInvalidValue`:

```qs
GET /articles?filters[views][$gt]=1.5
```

<div class="snorql-err"><span class="badge-no">400 Bad Request</span> <code>snorql: invalid value: field "views": "1.5" is not a valid integer</code></div>
```qs
GET /articles?filters[publishedAt][$gt]=2026-01-01
```

<div class="snorql-err"><span class="badge-no">400 Bad Request</span> <code>snorql: invalid value: field "publishedAt": "2026-01-01" is not a valid RFC3339 date</code></div>
```qs
GET /articles?filters[rating][$gt]=NaN
```

<div class="snorql-err"><span class="badge-no">400 Bad Request</span> <code>snorql: invalid value: field "rating": "NaN" is not a valid number</code></div>

## Operators per type

The builder checks every operator against the field's type, so a mistake is caught when the schema is built, not on a customer's request. Declaring an operator that does not fit returns `ErrOperatorTypeMismatch`.

| Operator | string | int | number | date | bool |
| --- | :-: | :-: | :-: | :-: | :-: |
| `$eq` `$ne` | <span class="badge-ok">yes</span> | <span class="badge-ok">yes</span> | <span class="badge-ok">yes</span> | <span class="badge-ok">yes</span> | <span class="badge-ok">yes</span> |
| `$gt` `$gte` `$lt` `$lte` | <span class="badge-ok">yes</span> | <span class="badge-ok">yes</span> | <span class="badge-ok">yes</span> | <span class="badge-ok">yes</span> | <span class="badge-no">no</span> |
| `$in` `$notIn` `$between` | <span class="badge-ok">yes</span> | <span class="badge-ok">yes</span> | <span class="badge-ok">yes</span> | <span class="badge-ok">yes</span> | <span class="badge-no">no</span> |
| `$contains` `$containsi` `$startsWith` `$startsWithi` `$endsWith` `$endsWithi` | <span class="badge-ok">yes</span> | <span class="badge-no">no</span> | <span class="badge-no">no</span> | <span class="badge-no">no</span> | <span class="badge-no">no</span> |
| `$null` `$notNull` | <span class="badge-ok">yes</span> | <span class="badge-ok">yes</span> | <span class="badge-ok">yes</span> | <span class="badge-ok">yes</span> | <span class="badge-ok">yes</span> |

Pattern operators are string-only because `LIKE` on a number is a bug in disguise (a float such as `1e+06` would become the pattern `%1e+06%`).

## Sortable, selectable, groupable, aggregatable

These four take plain field names:

```go
Sortable("title", "views", "publishedAt")
Selectable("id", "title", "views")
Groupable("status", "country")
Aggregatable("views", "rating")
```

- **Selectable** is your column allow-list. Anything you leave out (a password hash, internal notes) can never be returned through `fields`. See [Fields](/query/fields).
- **Groupable** and **Aggregatable** are separate on purpose: grouping by `status` is cheap, summing a field is a different decision. See [Group by & aggregations](/query/aggregations).

Names must not be empty. Declaring the same name twice in `Filterable` is `ErrDuplicateField`.

## Relations

A relation points at **another schema**, so each related resource gets its own allow-list:

```go
authorSchema, _ := snorql.NewSchema("author").
    Filterable("name", snorql.TypeString, snorql.OpEq, snorql.OpContainsi).
    Sortable("name").
    Selectable("id", "name").
    Build()

articleSchema, _ := snorql.NewSchema("article").
    Filterable("title", snorql.TypeString, snorql.OpEq).
    Relation("author", authorSchema, 2).
    Build()
```

With that in place a client may populate `author`, filter through it (`filters[author][name][$eq]=Ada`), and, inside a populate, filter, sort and select using **the author schema's** rules.

### maxDepth

The third argument says how deep a client may reach this relation, counted from the root query:

- `1`: only directly on the resource (`populate[author]`).
- `2`: also one level down, inside another populate (`populate[comments][populate][author]`).
- and so on.

A relation that you want clients to reach through a parent must be declared with a depth of at least that level. If a nested populate is rejected with `ErrNestingTooDeep`, raise the depth of the **inner** relation.

### Hidden from the wildcard

`populate=*` expands to every relation of the schema. Mark expensive or sensitive relations with `snorql.Hidden()` to keep them out of the wildcard. A client can still ask for them by name:

```go
Relation("revisions", revisionSchema, 1, snorql.Hidden())
```

## Limits

| Setting | Default | Allowed | Effect |
| --- | --- | --- | --- |
| `MaxLimit` | `100` | `1` to `1000` | Upper bound for `pagination[limit]`. |
| `DefaultLimit` | `MaxLimit` | `1` to `MaxLimit` | Applied when the request has no `limit`, so a query can never be unbounded. |
| `MaxStart` | `1,000,000` | `0` and up | Upper bound for `pagination[start]`. Large offsets make the database scan and discard rows. |

## Build errors

`Build()` collects every problem and returns them joined with `errors.Join`, so you see all of them at once. Check each with `errors.Is`:

| Error | Raised when |
| --- | --- |
| `ErrEmptyName` | A schema, field or relation name is empty. |
| `ErrNoOperators` | A `Filterable` field lists no operators. |
| `ErrUnknownOperator` | An operator is not one of the 17 Snorql operators. |
| `ErrOperatorTypeMismatch` | An operator does not apply to the field's type, for example `$contains` on an `int`. |
| `ErrUnknownFieldType` | The type is not `string`, `int`, `number`, `bool` or `date`. |
| `ErrDuplicateField` / `ErrDuplicateRelation` | A name is declared twice. |
| `ErrNilTarget` | A relation's target schema is `nil`. |
| `ErrInvalidMaxDepth` | A relation's `maxDepth` is below 1. |
| `ErrInvalidMaxLimit` | `MaxLimit` is outside `1..1000`. |
| `ErrInvalidDefaultLimit` | `DefaultLimit` is outside `1..MaxLimit`. |
| `ErrInvalidMaxStart` | `MaxStart` is negative. |

## Immutability

`Build()` returns an immutable snapshot. Changing the builder afterwards does not touch a schema you already built, and the getters return copies. Build your schemas once at startup and share them between goroutines freely.

## A complete example

The documentation uses one schema throughout. Here it is in Go:

```go
authorSchema, _ := snorql.NewSchema("author").
    Filterable("name", snorql.TypeString, snorql.OpEq, snorql.OpNe, snorql.OpContainsi, snorql.OpStartsWith).
    Filterable("country", snorql.TypeString, snorql.OpEq, snorql.OpIn).
    Sortable("name", "country").
    Selectable("name", "country").
    Relation("profile", profileSchema, 3).
    Build()

articleSchema, err := snorql.NewSchema("article").
    Filterable("id", snorql.TypeInt, snorql.OpEq, snorql.OpIn).
    Filterable("title", snorql.TypeString, snorql.OpEq, snorql.OpNe, snorql.OpContains, snorql.OpContainsi,
        snorql.OpStartsWith, snorql.OpStartsWithi, snorql.OpEndsWith, snorql.OpEndsWithi, snorql.OpIn, snorql.OpNotIn, snorql.OpNull, snorql.OpNotNull).
    Filterable("body", snorql.TypeString, snorql.OpContainsi).
    Filterable("views", snorql.TypeInt, snorql.OpEq, snorql.OpNe, snorql.OpGt, snorql.OpGte, snorql.OpLt, snorql.OpLte,
        snorql.OpIn, snorql.OpBetween).
    Filterable("rating", snorql.TypeNumber, snorql.OpGt, snorql.OpGte, snorql.OpLt, snorql.OpLte, snorql.OpBetween).
    Filterable("status", snorql.TypeString, snorql.OpEq, snorql.OpNe, snorql.OpIn, snorql.OpNotIn).
    Filterable("featured", snorql.TypeBool, snorql.OpEq, snorql.OpNe).
    Filterable("deletedAt", snorql.TypeDate, snorql.OpNull, snorql.OpNotNull).
    Filterable("publishedAt", snorql.TypeDate, snorql.OpGt, snorql.OpGte, snorql.OpLt, snorql.OpLte,
        snorql.OpBetween, snorql.OpNull, snorql.OpNotNull).
    Sortable("id", "title", "views", "rating", "status", "publishedAt").
    Selectable("id", "title", "body", "views", "rating", "status", "featured", "publishedAt").
    Groupable("status").
    Aggregatable("views", "rating").
    Relation("author", authorSchema, 3).
    Relation("tags", tagSchema, 2).
    Relation("revisions", revisionSchema, 1, snorql.Hidden()).
    MaxLimit(100).
    DefaultLimit(25).
    Build()
```

## Schema as JSON (playground format)

The [playground](/playground) accepts the same schema as a JSON document and shows the equivalent Go for you. It is handy for experiments: edit it, and watch which requests start or stop being valid. This is not a production configuration format; in your application you build schemas with the Go builder.

```json-tree depth=3 title="Schema (playground JSON format)"
{
  "name": "article",
  "maxLimit": 100,
  "defaultLimit": 25,
  "fields": {
    "id": {
      "type": "int",
      "filter": [
        "$eq",
        "$in"
      ],
      "sort": true,
      "select": true
    },
    "title": {
      "type": "string",
      "filter": [
        "$eq",
        "$ne",
        "$contains",
        "$containsi",
        "$startsWith",
        "$startsWithi",
        "$endsWith",
        "$endsWithi",
        "$in",
        "$notIn",
        "$null",
        "$notNull"
      ],
      "sort": true,
      "select": true
    },
    "body": {
      "type": "string",
      "filter": [
        "$containsi"
      ],
      "select": true
    },
    "views": {
      "type": "int",
      "filter": [
        "$eq",
        "$ne",
        "$gt",
        "$gte",
        "$lt",
        "$lte",
        "$in",
        "$between"
      ],
      "sort": true,
      "select": true,
      "aggregate": true
    },
    "rating": {
      "type": "number",
      "filter": [
        "$gt",
        "$gte",
        "$lt",
        "$lte",
        "$between"
      ],
      "sort": true,
      "select": true,
      "aggregate": true
    },
    "status": {
      "type": "string",
      "filter": [
        "$eq",
        "$ne",
        "$in",
        "$notIn"
      ],
      "sort": true,
      "select": true,
      "group": true
    },
    "featured": {
      "type": "bool",
      "filter": [
        "$eq",
        "$ne"
      ],
      "select": true
    },
    "deletedAt": {
      "type": "date",
      "filter": [
        "$null",
        "$notNull"
      ]
    },
    "publishedAt": {
      "type": "date",
      "filter": [
        "$gt",
        "$gte",
        "$lt",
        "$lte",
        "$between",
        "$null",
        "$notNull"
      ],
      "sort": true,
      "select": true
    }
  },
  "relations": {
    "author": {
      "depth": 3,
      "fields": {
        "name": {
          "type": "string",
          "filter": [
            "$eq",
            "$ne",
            "$containsi",
            "$startsWith"
          ],
          "sort": true,
          "select": true
        },
        "country": {
          "type": "string",
          "filter": [
            "$eq",
            "$in"
          ],
          "sort": true,
          "select": true
        }
      },
      "relations": {
        "profile": {
          "depth": 3,
          "fields": {
            "bio": {
              "type": "string",
              "select": true
            },
            "website": {
              "type": "string",
              "filter": [
                "$notNull"
              ],
              "select": true
            }
          }
        }
      }
    },
    "tags": {
      "depth": 2,
      "fields": {
        "label": {
          "type": "string",
          "filter": [
            "$eq",
            "$in"
          ],
          "sort": true,
          "select": true
        }
      }
    },
    "revisions": {
      "depth": 1,
      "hidden": true,
      "fields": {
        "note": {
          "type": "string",
          "select": true
        }
      }
    }
  }
}
```

| Key | Meaning |
| --- | --- |
| `type` | `string`, `int`, `number`, `bool` or `date` |
| `filter` | list of allowed operators; omit if the field is not filterable |
| `sort`, `select`, `group`, `aggregate` | booleans |
| `relations.<name>.depth` | the relation's `maxDepth` |
| `relations.<name>.hidden` | `true` for `snorql.Hidden()` |
| `maxLimit`, `defaultLimit` | paging limits |

## Design tips

- **Start small.** Declare only what the client needs. Adding a field later is a one-line change; removing one breaks callers.
- **Never make secrets selectable.** The `Selectable` allow-list is the only thing between a client and your `password_hash` column.
- **Think about indexes.** `$contains`, `$containsi` and `$endsWith` cannot use a plain B-tree index. Offer them on columns where a scan is acceptable, or add a trigram or full-text index.
- **Cap relations.** A small `maxDepth` and `Hidden()` keep `populate=*` from becoming an accidental data export.

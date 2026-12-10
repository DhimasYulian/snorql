# Filters

<p class="lead">Filter results with <code>filters[field][operator]=value</code>. Only fields declared with <code>Filterable</code>, and only the operators declared for them, are accepted.</p>

```qs
GET /articles?filters[field][$operator]=value
```

Fields of a related schema are reached by adding the relation name: `filters[author][name][$eq]=Ada`.

## Operators

| Operator | Meaning | Value |
| --- | --- | --- |
| `$eq` | Equal | one |
| `$ne` | Not equal | one |
| `$lt` `$lte` | Less than, less than or equal | one |
| `$gt` `$gte` | Greater than, greater than or equal | one |
| `$in` `$notIn` | In, or not in, a list | indexed list, 1 to 100 |
| `$between` | Between two values, inclusive | indexed list of exactly 2 |
| `$contains` | Contains (case-sensitive on PostgreSQL) | one, string fields only |
| `$containsi` | Contains, case-insensitive | one, string fields only |
| `$startsWith` `$endsWith` | Starts or ends with | one, string fields only |
| `$startsWithi` `$endsWithi` | Starts or ends with, case-insensitive | one, string fields only |
| `$null` | Is null | `true` or `false` |
| `$notNull` | Is not null | `true` or `false` |
| `$and` `$or` `$not` | Logical combinators | see [below](#combining-filters) |

The complete table, with the SQL and MongoDB each operator becomes, is in the [operator reference](/reference/operators).

## Filter values

Query-string values are text. Snorql coerces each one to the type you declared for the field, and rejects it if it does not fit:

| Field type | Accepted | Rejected |
| --- | --- | --- |
| `string` | anything | |
| `int` | `42`, `-7` | `1.5`, `abc`, empty |
| `number` | `4.5`, `1e3` | `NaN`, `Inf`, `abc` |
| `bool` | `true`, `false`, `1`, `0`, `t`, `f` (any case) | `yes`, `no`, empty |
| `date` | RFC 3339: `2026-12-06T10:00:00Z` | `2026-12-06`, `yesterday` |

`$null` and `$notNull` take a boolean: `$null=false` means "is not null", and `$notNull=false` means "is null".

## Comparison

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles?filters[status][$eq]=published
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "filters": {
    "status": {
      "$eq": "published"
    }
  }
}
```

</Tab>
<Tab label="Parsed query">

```json-tree depth=9 title="*snorql.Query"
{
  "filters": {
    "field": "status",
    "op": "$eq",
    "type": "condition",
    "values": [
      "published"
    ]
  },
  "pagination": {
    "limit": 25
  }
}
```

</Tab>
<Tab label="SQL">

```sql
SELECT * FROM "articles" WHERE "status" = $1 LIMIT 25

-- args: ["published"]
```

</Tab>
</Tabs>

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles?filters[status][$ne]=draft
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "filters": {
    "status": {
      "$ne": "draft"
    }
  }
}
```

</Tab>
<Tab label="Parsed query">

```json-tree depth=9 title="*snorql.Query"
{
  "filters": {
    "field": "status",
    "op": "$ne",
    "type": "condition",
    "values": [
      "draft"
    ]
  },
  "pagination": {
    "limit": 25
  }
}
```

</Tab>
<Tab label="SQL">

```sql
SELECT * FROM "articles" WHERE "status" <> $1 LIMIT 25

-- args: ["draft"]
```

</Tab>
</Tabs>

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles?filters[views][$gt]=100
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "filters": {
    "views": {
      "$gt": 100
    }
  }
}
```

</Tab>
<Tab label="Parsed query">

```json-tree depth=9 title="*snorql.Query"
{
  "filters": {
    "field": "views",
    "op": "$gt",
    "type": "condition",
    "values": [
      100
    ]
  },
  "pagination": {
    "limit": 25
  }
}
```

</Tab>
<Tab label="SQL">

```sql
SELECT * FROM "articles" WHERE "views" > $1 LIMIT 25

-- args: [100]
```

</Tab>
</Tabs>

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles?filters[views][$gte]=100
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "filters": {
    "views": {
      "$gte": 100
    }
  }
}
```

</Tab>
<Tab label="Parsed query">

```json-tree depth=9 title="*snorql.Query"
{
  "filters": {
    "field": "views",
    "op": "$gte",
    "type": "condition",
    "values": [
      100
    ]
  },
  "pagination": {
    "limit": 25
  }
}
```

</Tab>
<Tab label="SQL">

```sql
SELECT * FROM "articles" WHERE "views" >= $1 LIMIT 25

-- args: [100]
```

</Tab>
</Tabs>

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles?filters[rating][$lt]=3.5
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "filters": {
    "rating": {
      "$lt": 3.5
    }
  }
}
```

</Tab>
<Tab label="Parsed query">

```json-tree depth=9 title="*snorql.Query"
{
  "filters": {
    "field": "rating",
    "op": "$lt",
    "type": "condition",
    "values": [
      3.5
    ]
  },
  "pagination": {
    "limit": 25
  }
}
```

</Tab>
<Tab label="SQL">

```sql
SELECT * FROM "articles" WHERE "rating" < $1 LIMIT 25

-- args: [3.5]
```

</Tab>
</Tabs>

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles?filters[views][$lte]=10
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "filters": {
    "views": {
      "$lte": 10
    }
  }
}
```

</Tab>
<Tab label="Parsed query">

```json-tree depth=9 title="*snorql.Query"
{
  "filters": {
    "field": "views",
    "op": "$lte",
    "type": "condition",
    "values": [
      10
    ]
  },
  "pagination": {
    "limit": 25
  }
}
```

</Tab>
<Tab label="SQL">

```sql
SELECT * FROM "articles" WHERE "views" <= $1 LIMIT 25

-- args: [10]
```

</Tab>
</Tabs>

## Lists and ranges

`$in`, `$notIn` and `$between` need **indexed values**. A single `filters[id][$in]=1,2` is rejected.

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles
  ?filters[id][$in][0]=3
  &filters[id][$in][1]=6
  &filters[id][$in][2]=8
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "filters": {
    "id": {
      "$in": [
        3,
        6,
        8
      ]
    }
  }
}
```

</Tab>
<Tab label="Parsed query">

```json-tree depth=9 title="*snorql.Query"
{
  "filters": {
    "field": "id",
    "op": "$in",
    "type": "condition",
    "values": [
      3,
      6,
      8
    ]
  },
  "pagination": {
    "limit": 25
  }
}
```

</Tab>
<Tab label="SQL">

```sql
SELECT * FROM "articles" WHERE "id" IN ($1, $2, $3) LIMIT 25

-- args: [3,6,8]
```

</Tab>
</Tabs>

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles
  ?filters[status][$notIn][0]=draft
  &filters[status][$notIn][1]=archived
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "filters": {
    "status": {
      "$notIn": [
        "draft",
        "archived"
      ]
    }
  }
}
```

</Tab>
<Tab label="Parsed query">

```json-tree depth=9 title="*snorql.Query"
{
  "filters": {
    "field": "status",
    "op": "$notIn",
    "type": "condition",
    "values": [
      "draft",
      "archived"
    ]
  },
  "pagination": {
    "limit": 25
  }
}
```

</Tab>
<Tab label="SQL">

```sql
SELECT * FROM "articles" WHERE "status" NOT IN ($1, $2) LIMIT 25

-- args: ["draft","archived"]
```

</Tab>
</Tabs>

`$between` is inclusive and takes exactly two values:

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles
  ?filters[views][$between][0]=100
  &filters[views][$between][1]=500
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "filters": {
    "views": {
      "$between": [
        100,
        500
      ]
    }
  }
}
```

</Tab>
<Tab label="Parsed query">

```json-tree depth=9 title="*snorql.Query"
{
  "filters": {
    "field": "views",
    "op": "$between",
    "type": "condition",
    "values": [
      100,
      500
    ]
  },
  "pagination": {
    "limit": 25
  }
}
```

</Tab>
<Tab label="SQL">

```sql
SELECT * FROM "articles" WHERE "views" BETWEEN $1 AND $2 LIMIT 25

-- args: [100,500]
```

</Tab>
</Tabs>

Dates work the same way:

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles
  ?filters[publishedAt][$between][0]=2026-01-01T00:00:00Z
  &filters[publishedAt][$between][1]=2026-12-31T23:59:59Z
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "filters": {
    "publishedAt": {
      "$between": [
        "2026-01-01T00:00:00Z",
        "2026-12-31T23:59:59Z"
      ]
    }
  }
}
```

</Tab>
<Tab label="Parsed query">

```json-tree depth=9 title="*snorql.Query"
{
  "filters": {
    "field": "publishedAt",
    "op": "$between",
    "type": "condition",
    "values": [
      "2026-01-01T00:00:00Z",
      "2026-12-31T23:59:59Z"
    ]
  },
  "pagination": {
    "limit": 25
  }
}
```

</Tab>
<Tab label="SQL">

```sql
SELECT * FROM "articles" WHERE "published_at" BETWEEN $1 AND $2 LIMIT 25

-- args: ["2026-01-01T00:00:00Z","2026-12-31T23:59:59Z"]
```

</Tab>
</Tabs>

## Text search

User text is matched **literally**: `%`, `_` and the escape character are escaped before they reach a `LIKE` pattern, so a client cannot turn a search into a wildcard scan.

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles?filters[title][$contains]=Go
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "filters": {
    "title": {
      "$contains": "Go"
    }
  }
}
```

</Tab>
<Tab label="Parsed query">

```json-tree depth=9 title="*snorql.Query"
{
  "filters": {
    "field": "title",
    "op": "$contains",
    "type": "condition",
    "values": [
      "Go"
    ]
  },
  "pagination": {
    "limit": 25
  }
}
```

</Tab>
<Tab label="SQL">

```sql
SELECT * FROM "articles" WHERE "title" LIKE $1 ESCAPE '!' LIMIT 25

-- args: ["%Go%"]
```

</Tab>
</Tabs>

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles?filters[title][$containsi]=go
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "filters": {
    "title": {
      "$containsi": "go"
    }
  }
}
```

</Tab>
<Tab label="Parsed query">

```json-tree depth=9 title="*snorql.Query"
{
  "filters": {
    "field": "title",
    "op": "$containsi",
    "type": "condition",
    "values": [
      "go"
    ]
  },
  "pagination": {
    "limit": 25
  }
}
```

</Tab>
<Tab label="SQL">

```sql
SELECT * FROM "articles" WHERE "title" ILIKE $1 ESCAPE '!' LIMIT 25

-- args: ["%go%"]
```

</Tab>
</Tabs>

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles?filters[title][$startsWith]=Intro
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "filters": {
    "title": {
      "$startsWith": "Intro"
    }
  }
}
```

</Tab>
<Tab label="Parsed query">

```json-tree depth=9 title="*snorql.Query"
{
  "filters": {
    "field": "title",
    "op": "$startsWith",
    "type": "condition",
    "values": [
      "Intro"
    ]
  },
  "pagination": {
    "limit": 25
  }
}
```

</Tab>
<Tab label="SQL">

```sql
SELECT * FROM "articles" WHERE "title" LIKE $1 ESCAPE '!' LIMIT 25

-- args: ["Intro%"]
```

</Tab>
</Tabs>

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles?filters[title][$endsWith]=guide
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "filters": {
    "title": {
      "$endsWith": "guide"
    }
  }
}
```

</Tab>
<Tab label="Parsed query">

```json-tree depth=9 title="*snorql.Query"
{
  "filters": {
    "field": "title",
    "op": "$endsWith",
    "type": "condition",
    "values": [
      "guide"
    ]
  },
  "pagination": {
    "limit": 25
  }
}
```

</Tab>
<Tab label="SQL">

```sql
SELECT * FROM "articles" WHERE "title" LIKE $1 ESCAPE '!' LIMIT 25

-- args: ["%guide"]
```

</Tab>
</Tabs>

The `i` variants ignore case, like `$containsi`:

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles?filters[title][$startsWithi]=intro
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "filters": {
    "title": {
      "$startsWithi": "intro"
    }
  }
}
```

</Tab>
<Tab label="Parsed query">

```json-tree depth=9 title="*snorql.Query"
{
  "filters": {
    "field": "title",
    "op": "$startsWithi",
    "type": "condition",
    "values": [
      "intro"
    ]
  },
  "pagination": {
    "limit": 25
  }
}
```

</Tab>
<Tab label="SQL">

```sql
SELECT * FROM "articles" WHERE "title" ILIKE $1 ESCAPE '!' LIMIT 25

-- args: ["intro%"]
```

</Tab>
</Tabs>

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles?filters[title][$endsWithi]=GUIDE
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "filters": {
    "title": {
      "$endsWithi": "GUIDE"
    }
  }
}
```

</Tab>
<Tab label="Parsed query">

```json-tree depth=9 title="*snorql.Query"
{
  "filters": {
    "field": "title",
    "op": "$endsWithi",
    "type": "condition",
    "values": [
      "GUIDE"
    ]
  },
  "pagination": {
    "limit": 25
  }
}
```

</Tab>
<Tab label="SQL">

```sql
SELECT * FROM "articles" WHERE "title" ILIKE $1 ESCAPE '!' LIMIT 25

-- args: ["%GUIDE"]
```

</Tab>
</Tabs>

::: warning Case sensitivity differs by database
`$contains`, `$startsWith` and `$endsWith` are case-sensitive on PostgreSQL. MySQL and SQLite follow the column collation. `$containsi`, `$startsWithi` and `$endsWithi` are always case-insensitive. All pattern operators skip plain indexes.
:::

## Null checks

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles?filters[deletedAt][$null]=true
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "filters": {
    "deletedAt": {
      "$null": true
    }
  }
}
```

</Tab>
<Tab label="Parsed query">

```json-tree depth=9 title="*snorql.Query"
{
  "filters": {
    "field": "deletedAt",
    "op": "$null",
    "type": "condition"
  },
  "pagination": {
    "limit": 25
  }
}
```

</Tab>
<Tab label="SQL">

```sql
SELECT * FROM "articles" WHERE "deleted_at" IS NULL LIMIT 25

-- args: []
```

</Tab>
</Tabs>

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles?filters[publishedAt][$notNull]=true
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "filters": {
    "publishedAt": {
      "$notNull": true
    }
  }
}
```

</Tab>
<Tab label="Parsed query">

```json-tree depth=9 title="*snorql.Query"
{
  "filters": {
    "field": "publishedAt",
    "op": "$notNull",
    "type": "condition"
  },
  "pagination": {
    "limit": 25
  }
}
```

</Tab>
<Tab label="SQL">

```sql
SELECT * FROM "articles" WHERE "published_at" IS NOT NULL LIMIT 25

-- args: []
```

</Tab>
</Tabs>

`$null=false` is normalised to `$notNull`, so an adapter only ever sees the operator that describes the SQL it must write:

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles?filters[title][$null]=false
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "filters": {
    "title": {
      "$null": false
    }
  }
}
```

</Tab>
<Tab label="Parsed query">

```json-tree depth=9 title="*snorql.Query"
{
  "filters": {
    "field": "title",
    "op": "$notNull",
    "type": "condition"
  },
  "pagination": {
    "limit": 25
  }
}
```

</Tab>
<Tab label="SQL">

```sql
SELECT * FROM "articles" WHERE "title" IS NOT NULL LIMIT 25

-- args: []
```

</Tab>
</Tabs>

## Combining filters

### Implicit AND

Several fields in `filters` are joined with AND:

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles
  ?filters[status][$eq]=published
  &filters[views][$gt]=100
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "filters": {
    "status": {
      "$eq": "published"
    },
    "views": {
      "$gt": 100
    }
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
        "field": "status",
        "op": "$eq",
        "type": "condition",
        "values": [
          "published"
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
    "limit": 25
  }
}
```

</Tab>
<Tab label="SQL">

```sql
SELECT * FROM "articles" WHERE ("status" = $1 AND "views" > $2) LIMIT 25

-- args: ["published",100]
```

</Tab>
</Tabs>

### $and, $or and $not

`$and` and `$or` take an indexed list of filters. `$not` takes one filter. They can be nested up to ten levels deep.

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles
  ?filters[$or][0][status][$eq]=draft
  &filters[$or][1][views][$gte]=500
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "filters": {
    "$or": [
      {
        "status": {
          "$eq": "draft"
        }
      },
      {
        "views": {
          "$gte": 500
        }
      }
    ]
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
        "field": "status",
        "op": "$eq",
        "type": "condition",
        "values": [
          "draft"
        ]
      },
      {
        "field": "views",
        "op": "$gte",
        "type": "condition",
        "values": [
          500
        ]
      }
    ],
    "type": "or"
  },
  "pagination": {
    "limit": 25
  }
}
```

</Tab>
<Tab label="SQL">

```sql
SELECT * FROM "articles" WHERE ("status" = $1 OR "views" >= $2) LIMIT 25

-- args: ["draft",500]
```

</Tab>
</Tabs>

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles?filters[$not][status][$eq]=draft
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "filters": {
    "$not": {
      "status": {
        "$eq": "draft"
      }
    }
  }
}
```

</Tab>
<Tab label="Parsed query">

```json-tree depth=9 title="*snorql.Query"
{
  "filters": {
    "filter": {
      "field": "status",
      "op": "$eq",
      "type": "condition",
      "values": [
        "draft"
      ]
    },
    "type": "not"
  },
  "pagination": {
    "limit": 25
  }
}
```

</Tab>
<Tab label="SQL">

```sql
SELECT * FROM "articles" WHERE NOT ("status" = $1) LIMIT 25

-- args: ["draft"]
```

</Tab>
</Tabs>

Nesting, here "(draft OR archived) AND views over 10":

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles
  ?filters[$and][0][$or][0][status][$eq]=draft
  &filters[$and][0][$or][1][status][$eq]=archived
  &filters[$and][1][views][$gt]=10
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "filters": {
    "$and": [
      {
        "$or": [
          {
            "status": {
              "$eq": "draft"
            }
          },
          {
            "status": {
              "$eq": "archived"
            }
          }
        ]
      },
      {
        "views": {
          "$gt": 10
        }
      }
    ]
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
        "filters": [
          {
            "field": "status",
            "op": "$eq",
            "type": "condition",
            "values": [
              "draft"
            ]
          },
          {
            "field": "status",
            "op": "$eq",
            "type": "condition",
            "values": [
              "archived"
            ]
          }
        ],
        "type": "or"
      },
      {
        "field": "views",
        "op": "$gt",
        "type": "condition",
        "values": [
          10
        ]
      }
    ],
    "type": "and"
  },
  "pagination": {
    "limit": 25
  }
}
```

</Tab>
<Tab label="SQL">

```sql
SELECT * FROM "articles" WHERE (("status" = $1 OR "status" = $2) AND "views" > $3) LIMIT 25

-- args: ["draft","archived",10]
```

</Tab>
</Tabs>

### Several conditions on one field

A field node accepts **exactly one operator**. Two operators on the same field are rejected:

```qs
GET /articles
  ?filters[views][$gt]=10
  &filters[views][$lt]=500
```

<div class="snorql-err"><span class="badge-no">rejected</span> <code>"views" must have exactly one child, has 2</code></div>

Write a range with `$between`, or put each condition in its own `$and` entry:

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles
  ?filters[$and][0][views][$gt]=10
  &filters[$and][1][views][$lt]=500
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "filters": {
    "$and": [
      {
        "views": {
          "$gt": 10
        }
      },
      {
        "views": {
          "$lt": 500
        }
      }
    ]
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
        "field": "views",
        "op": "$gt",
        "type": "condition",
        "values": [
          10
        ]
      },
      {
        "field": "views",
        "op": "$lt",
        "type": "condition",
        "values": [
          500
        ]
      }
    ],
    "type": "and"
  },
  "pagination": {
    "limit": 25
  }
}
```

</Tab>
<Tab label="SQL">

```sql
SELECT * FROM "articles" WHERE ("views" > $1 AND "views" < $2) LIMIT 25

-- args: [10,500]
```

</Tab>
</Tabs>

## Deep filtering through relations

Reach a related schema's fields by naming the relation. The field must be `Filterable` on the **related** schema.

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles?filters[author][country][$eq]=ID
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "filters": {
    "author": {
      "country": {
        "$eq": "ID"
      }
    }
  }
}
```

</Tab>
<Tab label="Parsed query">

```json-tree depth=9 title="*snorql.Query"
{
  "filters": {
    "field": "author.country",
    "op": "$eq",
    "type": "condition",
    "values": [
      "ID"
    ]
  },
  "pagination": {
    "limit": 25
  }
}
```

</Tab>
</Tabs>

A relation node, like a field node, holds one condition. To test two fields of the same relation, put each under `$and`:

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles
  ?filters[$and][0][author][country][$eq]=ID
  &filters[$and][1][author][name][$startsWith]=A
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "filters": {
    "$and": [
      {
        "author": {
          "country": {
            "$eq": "ID"
          }
        }
      },
      {
        "author": {
          "name": {
            "$startsWith": "A"
          }
        }
      }
    ]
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
        "field": "author.country",
        "op": "$eq",
        "type": "condition",
        "values": [
          "ID"
        ]
      },
      {
        "field": "author.name",
        "op": "$startsWith",
        "type": "condition",
        "values": [
          "A"
        ]
      }
    ],
    "type": "and"
  },
  "pagination": {
    "limit": 25
  }
}
```

</Tab>
</Tabs>

::: info Not every adapter can join
Filtering through a relation needs a `JOIN`. The built-in SQL builder, `snorql-gorm` and `snorql-mongo` return an error rather than guess; filter inside [`populate[...][filters]`](/query/populate#filtering-and-sorting-a-relation) instead, or use `Parts` with your own join. See [Choosing an adapter](/integrations/).
:::

## When a filter is rejected

```qs
GET /articles?filters[password][$eq]=hunter2
```

<div class="snorql-err"><span class="badge-no">400 Bad Request</span> <code>snorql: unknown field: "password" is not filterable</code></div>

```qs
GET /articles?filters[title][$gt]=a
```

<div class="snorql-err"><span class="badge-no">400 Bad Request</span> <code>snorql: operator not allowed: operator "$gt" is not allowed on field "title"</code></div>

```qs
GET /articles?filters[views][$gt]=lots
```

<div class="snorql-err"><span class="badge-no">400 Bad Request</span> <code>snorql: invalid value: field "views": "lots" is not a valid integer</code></div>

```qs
GET /articles?filters[id][$in]=1,2
```

<div class="snorql-err"><span class="badge-no">400 Bad Request</span> <code>snorql: invalid filters: $in requires indexed values (e.g. [$in][0]=a), not a single value</code></div>

```qs
GET /articles?filters[views][$between][0]=1
```

<div class="snorql-err"><span class="badge-no">400 Bad Request</span> <code>snorql: invalid filters: $between requires exactly 2 values, got 1</code></div>

Every rejection names the problem, and the HTTP status comes from `snorql.HTTPStatus`. See [Errors & status codes](/reference/errors).

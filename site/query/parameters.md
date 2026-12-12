# Parameters overview

<p class="lead">Seven top-level parameters make up the whole query language. Each is optional, and each is checked against your <a href="/guide/schema">schema</a>.</p>

| Parameter | Type | Description | Declared with |
| --- | --- | --- | --- |
| [`filters`](/query/filters) | Object | Conditions to match, with `$and`, `$or`, `$not`. | `Filterable` |
| [`sort`](/query/sort) | String or array | Order of the results. | `Sortable` |
| [`pagination`](/query/pagination) | Object | `start`, `limit`. | `MaxLimit`, `DefaultLimit`, `MaxStart` |
| [`fields`](/query/fields) | String or array | Columns to return. | `Selectable` |
| [`populate`](/query/populate) | String, array or object | Related data to include. | `Relation` |
| [`groupBy`](/query/aggregations) | String or array | Fields to group by. | `Groupable` |
| [`agg`](/query/aggregations) | Object | `count`, `sum`, `avg` with an output alias. | `Aggregatable` |

Any other top-level name is ignored in a plain query string, and rejected with `ErrUnknownParameter` when you pass `snorql.Strict()` or send a request body.

::: tip Build one interactively
Pick fields, operators and relations from your schema and copy the result as a query string, a JSON body or `qs` code, validated by the real engine, in the [query builder](/query/builder).
:::

## Syntax

Snorql reads **bracket (LHS) notation**: the shape of the query is encoded in the key, the value is always a string.

```qs
filters[author][name][$eq]=Ada
```

| Pattern | Meaning |
| --- | --- |
| `a[b][c]=v` | Nested object: `{ a: { b: { c: "v" } } }` |
| `a[0]=x&a[1]=y` | List, in index order: `{ a: ["x", "y"] }` |
| `a=x` | Single value. Allowed for `fields`, `sort`, `groupBy` and `populate` as a shorthand. |

Indices are explicit, so order never depends on the order the parameters were sent. Repeating an index (`fields[0]=a&fields[0]=b`), negative indices and mixing a single value with indexed values are errors rather than "last one wins".

## Building queries in a client

You rarely write these by hand. With the [`qs`](https://github.com/ljharb/qs) library:

```js
import qs from 'qs'

const query = qs.stringify(
  {
    filters: { title: { $containsi: 'go' }, views: { $gt: 100 } },
    sort: ['views:desc'],
    pagination: { limit: 10 },
  },
  { encodeValuesOnly: true },
)

const res = await fetch(`/articles?${query}`)
```

Or send the same object as the body of an [HTTP `QUERY`](/query/http-query) request:

```js
const res = await fetch('/articles', {
  method: 'QUERY',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ filters: { title: { $containsi: 'go' } } }),
})
```

## Putting it together

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles
  ?filters[$or][0][status][$eq]=draft
  &filters[$or][1][views][$gte]=500
  &filters[featured][$eq]=true
  &fields[0]=id
  &fields[1]=title
  &sort[0]=views:desc
  &pagination[start]=20
  &pagination[limit]=10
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
    ],
    "featured": {
      "$eq": true
    }
  },
  "fields": [
    "id",
    "title"
  ],
  "sort": [
    "views:desc"
  ],
  "pagination": {
    "start": 20,
    "limit": 10
  }
}
```

</Tab>
<Tab label="Parsed query">

```json-tree depth=9 title="*snorql.Query"
{
  "fields": [
    "id",
    "title"
  ],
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
      {
        "field": "featured",
        "op": "$eq",
        "type": "condition",
        "values": [
          true
        ]
      }
    ],
    "type": "and"
  },
  "pagination": {
    "start": 20,
    "limit": 10
  },
  "sort": [
    {
      "path": [
        "views"
      ],
      "direction": "desc"
    }
  ]
}
```

</Tab>
<Tab label="SQL">

```sql
SELECT "id", "title" FROM "articles" WHERE (("status" = $1 OR "views" >= $2) AND "featured" = $3) ORDER BY "views" DESC LIMIT 10 OFFSET 20

-- args: ["draft",500,true]
```

</Tab>
</Tabs>

## Reading the parsed query

The trees on these pages are a readable view of the validated `*snorql.Query`, the same view the [playground](/playground) shows. Filters are nodes:

| `type` | Shape | Go type |
| --- | --- | --- |
| `condition` | `field`, `op`, `values` (already coerced to the field type) | `snorql.Condition` |
| `and` | `filters`: list of nodes | `snorql.And` |
| `or` | `filters`: list of nodes | `snorql.Or` |
| `not` | `filter`: one node | `snorql.Not` |

`field` is the path joined with dots (`author.name`). Everything else (`fields`, `sort`, `groupBy`, `agg`, `pagination`, `populate`) mirrors the Go struct.

## Limits that apply to every request

| Limit | Default |
| --- | --- |
| Parameters per request | 512 |
| Key length | 512 bytes |
| Value length | 1 KiB |
| Path segments per key | 32 |
| Values in one `$in` / `$notIn` | 100 |
| Request body | 256 KiB |
| Nesting of `$and`/`$or`/`$not` | 10 |

Override them with `snorql.WithLimits`. See [Security & limits](/reference/security).

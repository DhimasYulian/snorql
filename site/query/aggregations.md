# Group by & aggregations

<p class="lead">Summarise rows with <code>groupBy</code> and <code>agg</code>. Snorql validates the combination so it can never produce invalid SQL.</p>

| Parameter | Declared with | Description |
| --- | --- | --- |
| `groupBy[0]=field` | `Groupable` | Group rows by one or more fields. |
| `agg[alias][func]=count\|sum\|avg` | | The function to compute. |
| `agg[alias][field]=field` | `Aggregatable` | The field to aggregate. Optional for `count`, required for `sum` and `avg`. |

## Group and count

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles
  ?groupBy[0]=status
  &agg[total][func]=count
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "groupBy": [
    "status"
  ],
  "agg": {
    "total": {
      "func": "count"
    }
  }
}
```

</Tab>
<Tab label="Parsed query">

```json-tree depth=9 title="*snorql.Query"
{
  "agg": [
    {
      "alias": "total",
      "func": "count",
      "field": "*"
    }
  ],
  "groupBy": [
    "status"
  ],
  "pagination": {
    "limit": 25
  }
}
```

</Tab>
<Tab label="SQL">

```sql
SELECT "status", COUNT(*) AS "total" FROM "articles" GROUP BY "status" LIMIT 25

-- args: []
```

</Tab>
</Tabs>

`count` without a field counts rows (`COUNT(*)`). A single `groupBy` value works without an index:

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles
  ?groupBy=status
  &agg[total][func]=count
```

</Tab>
<Tab label="Parsed query">

```json-tree depth=9 title="*snorql.Query"
{
  "agg": [
    {
      "alias": "total",
      "func": "count",
      "field": "*"
    }
  ],
  "groupBy": [
    "status"
  ],
  "pagination": {
    "limit": 25
  }
}
```

</Tab>
<Tab label="SQL">

```sql
SELECT "status", COUNT(*) AS "total" FROM "articles" GROUP BY "status" LIMIT 25

-- args: []
```

</Tab>
</Tabs>

## Sum and average

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles
  ?groupBy[0]=status
  &agg[views][func]=sum
  &agg[views][field]=views
  &agg[avgRating][func]=avg
  &agg[avgRating][field]=rating
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "groupBy": [
    "status"
  ],
  "agg": {
    "views": {
      "func": "sum",
      "field": "views"
    },
    "avgRating": {
      "func": "avg",
      "field": "rating"
    }
  }
}
```

</Tab>
<Tab label="Parsed query">

```json-tree depth=9 title="*snorql.Query"
{
  "agg": [
    {
      "alias": "avgRating",
      "func": "avg",
      "field": "rating"
    },
    {
      "alias": "views",
      "func": "sum",
      "field": "views"
    }
  ],
  "groupBy": [
    "status"
  ],
  "pagination": {
    "limit": 25
  }
}
```

</Tab>
<Tab label="SQL">

```sql
SELECT "status", AVG("rating") AS "avgRating", SUM("views") AS "views" FROM "articles" GROUP BY "status" LIMIT 25

-- args: []
```

</Tab>
</Tabs>

## Aggregating without groups

Without `groupBy`, the aggregate covers the whole filtered set and returns one row:

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles
  ?filters[status][$eq]=published
  &agg[n][func]=count
  &agg[views][func]=sum
  &agg[views][field]=views
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "filters": {
    "status": {
      "$eq": "published"
    }
  },
  "agg": {
    "n": {
      "func": "count"
    },
    "views": {
      "func": "sum",
      "field": "views"
    }
  }
}
```

</Tab>
<Tab label="Parsed query">

```json-tree depth=9 title="*snorql.Query"
{
  "agg": [
    {
      "alias": "n",
      "func": "count",
      "field": "*"
    },
    {
      "alias": "views",
      "func": "sum",
      "field": "views"
    }
  ],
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
SELECT COUNT(*) AS "n", SUM("views") AS "views" FROM "articles" WHERE "status" = $1 LIMIT 25

-- args: ["published"]
```

</Tab>
</Tabs>

## Sorting groups

Sort keys must be `groupBy` fields:

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles
  ?groupBy[0]=status
  &agg[n][func]=count
  &sort[0]=status:asc
  &pagination[limit]=10
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "groupBy": [
    "status"
  ],
  "agg": {
    "n": {
      "func": "count"
    }
  },
  "sort": [
    "status:asc"
  ],
  "pagination": {
    "limit": 10
  }
}
```

</Tab>
<Tab label="Parsed query">

```json-tree depth=9 title="*snorql.Query"
{
  "agg": [
    {
      "alias": "n",
      "func": "count",
      "field": "*"
    }
  ],
  "groupBy": [
    "status"
  ],
  "pagination": {
    "limit": 10
  },
  "sort": [
    {
      "path": [
        "status"
      ],
      "direction": "asc"
    }
  ]
}
```

</Tab>
<Tab label="SQL">

```sql
SELECT "status", COUNT(*) AS "n" FROM "articles" GROUP BY "status" ORDER BY "status" ASC LIMIT 10

-- args: []
```

</Tab>
</Tabs>

Pagination applies to the **groups**, not the underlying rows.

## Functions

| Function | `field` | Result |
| --- | --- | --- |
| `count` | optional (defaults to `*`) | Number of rows |
| `sum` | required, `Aggregatable` | Sum of the field |
| `avg` | required, `Aggregatable` | Average of the field |

## Aliases

The alias is the output column name, so it is held to a strict pattern: `[A-Za-z_][A-Za-z0-9_]{0,62}`. Anything else is rejected before it can reach a SQL or MongoDB statement:

```qs
GET /articles?agg[x FROM users --][func]=count
```

<div class="snorql-err"><span class="badge-no">400 Bad Request</span> <code>snorql: invalid aggregation: invalid aggregation alias "x FROM users --": must match [A-Za-z_][A-Za-z0-9_]{0,62}</code></div>

```qs
GET /articles?agg[$where][func]=count
```

<div class="snorql-err"><span class="badge-no">400 Bad Request</span> <code>snorql: invalid aggregation: invalid aggregation alias "$where": must match [A-Za-z_][A-Za-z0-9_]{0,62}</code></div>

## Rules

A grouped or aggregated query selects **only** group columns and aggregates. Snorql enforces it:

```qs
GET /articles
  ?groupBy[0]=status
  &fields[0]=title
  &agg[n][func]=count
```

<div class="snorql-err"><span class="badge-no">400 Bad Request</span> <code>snorql: invalid aggregation: field "title" must appear in groupBy when grouping or aggregating</code></div>

```qs
GET /articles
  ?groupBy[0]=status
  &agg[n][func]=count
  &sort[0]=views:asc
```

<div class="snorql-err"><span class="badge-no">400 Bad Request</span> <code>snorql: invalid aggregation: sort field "views" must appear in groupBy when grouping or aggregating</code></div>

```qs
GET /articles?groupBy[0]=title
```

<div class="snorql-err"><span class="badge-no">400 Bad Request</span> <code>snorql: unknown groupBy field: field is not groupable</code></div>

```qs
GET /articles?agg[t][func]=sum
```

<div class="snorql-err"><span class="badge-no">400 Bad Request</span> <code>snorql: invalid aggregation: missing field for aggregation "t"</code></div>

```qs
GET /articles
  ?agg[t][func]=sum
  &agg[t][field]=title
```

<div class="snorql-err"><span class="badge-no">400 Bad Request</span> <code>snorql: invalid aggregation: field "title" is not aggregatable</code></div>

```qs
GET /articles
  ?agg[t][func]=min
  &agg[t][field]=views
```

<div class="snorql-err"><span class="badge-no">400 Bad Request</span> <code>snorql: invalid aggregation: invalid aggregation func "min"</code></div>

## Result shape by adapter

| Adapter | Output |
| --- | --- |
| [SQL builder](/integrations/sql) | Group columns plus `COUNT(*) AS "alias"`, `SUM(...)`, `AVG(...)` |
| [snorql-gorm](/integrations/gorm) | The same, using dialect-quoted identifiers |
| [snorql-mongo](/integrations/mongo) | A `$group` stage. The key is in `_id` (`{_id: v}` for one field, `{_id: {a: v, b: w}}` for several). |

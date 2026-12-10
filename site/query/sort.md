# Sort

<p class="lead">Order results with <code>sort</code>. Each entry is a field, optionally followed by <code>:asc</code> or <code>:desc</code>.</p>

```qs
GET /articles?sort[0]=field:direction
```

Only fields declared with `Sortable` are accepted. Direction defaults to `asc`.

## Single field

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles?sort[0]=views:desc
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "sort": [
    "views:desc"
  ]
}
```

</Tab>
<Tab label="Parsed query">

```json-tree depth=9 title="*snorql.Query"
{
  "pagination": {
    "limit": 25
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
SELECT * FROM "articles" ORDER BY "views" DESC LIMIT 25

-- args: []
```

</Tab>
</Tabs>

A single value works without an index:

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles?sort=title
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "sort": "title"
}
```

</Tab>
<Tab label="Parsed query">

```json-tree depth=9 title="*snorql.Query"
{
  "pagination": {
    "limit": 25
  },
  "sort": [
    {
      "path": [
        "title"
      ],
      "direction": "asc"
    }
  ]
}
```

</Tab>
<Tab label="SQL">

```sql
SELECT * FROM "articles" ORDER BY "title" ASC LIMIT 25

-- args: []
```

</Tab>
</Tabs>

## Several fields

Entries apply in index order: first by `status`, then by `views` within each status.

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles
  ?sort[0]=status:asc
  &sort[1]=views:desc
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "sort": [
    "status:asc",
    "views:desc"
  ]
}
```

</Tab>
<Tab label="Parsed query">

```json-tree depth=9 title="*snorql.Query"
{
  "pagination": {
    "limit": 25
  },
  "sort": [
    {
      "path": [
        "status"
      ],
      "direction": "asc"
    },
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
SELECT * FROM "articles" ORDER BY "status" ASC, "views" DESC LIMIT 25

-- args: []
```

</Tab>
</Tabs>

## Sorting by a related field

Use a dotted path. The field must be `Sortable` on the related schema.

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles?sort[0]=author.name:asc
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "sort": [
    "author.name:asc"
  ]
}
```

</Tab>
<Tab label="Parsed query">

```json-tree depth=9 title="*snorql.Query"
{
  "pagination": {
    "limit": 25
  },
  "sort": [
    {
      "path": [
        "author",
        "name"
      ],
      "direction": "asc"
    }
  ]
}
```

</Tab>
</Tabs>

::: info Adapter support
Sorting through a relation needs a join. The SQL builder, `snorql-gorm` and `snorql-mongo` return an error instead of ignoring it. See [Choosing an adapter](/integrations/).
:::

## With grouping

When a query uses `groupBy` or `agg`, every sort key must be one of the `groupBy` fields. See [Group by & aggregations](/query/aggregations).

## When a sort is rejected

```qs
GET /articles?sort[0]=body:asc
```

<div class="snorql-err"><span class="badge-no">400 Bad Request</span> <code>snorql: unknown field: field is not sortable</code></div>

```qs
GET /articles?sort[0]=views:up
```

<div class="snorql-err"><span class="badge-no">400 Bad Request</span> <code>snorql: invalid sort: invalid direction "up"</code></div>

```qs
GET /articles
  ?sort[0]=title
  &sort[0]=views
```

<div class="snorql-err"><span class="badge-no">400 Bad Request</span> <code>snorql: invalid sort: duplicate index 0</code></div>

Rules:

- The field must be `Sortable`.
- The direction must be `asc` or `desc`.
- Each index may appear once. Ambiguous input is rejected, never resolved by "last one wins".

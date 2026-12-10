# Fields

<p class="lead">Choose which columns come back with <code>fields</code>. Only fields declared with <code>Selectable</code> can be requested.</p>

```qs
GET /articles?fields[0]=title&fields[1]=views
```

## Selecting fields

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles
  ?fields[0]=id
  &fields[1]=title
  &fields[2]=views
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "fields": [
    "id",
    "title",
    "views"
  ]
}
```

</Tab>
<Tab label="Parsed query">

```json-tree depth=9 title="*snorql.Query"
{
  "fields": [
    "id",
    "title",
    "views"
  ],
  "pagination": {
    "limit": 25
  }
}
```

</Tab>
<Tab label="SQL">

```sql
SELECT "id", "title", "views" FROM "articles" LIMIT 25

-- args: []
```

</Tab>
</Tabs>

A single value works without an index:

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles?fields=title
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "fields": "title"
}
```

</Tab>
<Tab label="Parsed query">

```json-tree depth=9 title="*snorql.Query"
{
  "fields": [
    "title"
  ],
  "pagination": {
    "limit": 25
  }
}
```

</Tab>
<Tab label="SQL">

```sql
SELECT "title" FROM "articles" LIMIT 25

-- args: []
```

</Tab>
</Tabs>

## Without `fields`

When `fields` is absent the adapter returns its default projection (the SQL builder emits `SELECT *`). If a table has columns you must never expose, do not rely on the default: have your handler always apply a projection, or select explicitly in your own query.

::: tip
`Selectable` is the allow-list for what a client may *ask* for. It does not shrink the default projection. Treat the two as separate decisions.
:::

## Fields on populated relations

Each relation's `fields` is checked against **that relation's** schema. See [Populate](/query/populate).

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles?populate[author][fields][0]=name
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "populate": {
    "author": {
      "fields": [
        "name"
      ]
    }
  }
}
```

</Tab>
<Tab label="Parsed query">

```json-tree depth=9 title="*snorql.Query"
{
  "pagination": {
    "limit": 25
  },
  "populate": [
    {
      "fields": [
        "name"
      ],
      "relation": "author"
    }
  ]
}
```

</Tab>
</Tabs>

## With grouping

A grouped or aggregated query may only select its `groupBy` fields. See [Group by & aggregations](/query/aggregations).

## When a selection is rejected

```qs
GET /articles?fields[0]=password
```

<div class="snorql-err"><span class="badge-no">400 Bad Request</span> <code>snorql: unknown field: field is not selectable</code></div>

```qs
GET /articles
  ?fields[0]=title
  &fields[0]=body
```

<div class="snorql-err"><span class="badge-no">400 Bad Request</span> <code>snorql: invalid fields: duplicate index 0</code></div>

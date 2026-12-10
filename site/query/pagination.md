# Pagination

<p class="lead">Page through results with <code>start</code> and <code>limit</code>. Every request is bounded: if the client sends no limit, the schema's default applies.</p>

| Parameter | Type | Default | Description |
| --- | --- | --- | --- |
| `pagination[start]` | integer | `0` | Number of rows to skip (offset). |
| `pagination[limit]` | integer | schema `DefaultLimit` | Rows per page. `1` up to `MaxLimit`. |

## Offset and limit

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles
  ?pagination[start]=20
  &pagination[limit]=10
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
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
  "pagination": {
    "start": 20,
    "limit": 10
  }
}
```

</Tab>
<Tab label="SQL">

```sql
SELECT * FROM "articles" LIMIT 10 OFFSET 20

-- args: []
```

</Tab>
</Tabs>

With no `pagination` at all, the response is still bounded. Using the example schema (`DefaultLimit(25)`), the parsed query carries `limit: 25`:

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

## Knowing whether there is a next page

Snorql fetches exactly `limit` rows and does not return a total. Two simple options:

- **Ask for one more than you show.** Request `limit=11`, display 10, and treat an 11th row as "there is a next page". No extra query is needed.
- **Count explicitly.** When a client really needs a total, use `Builder.Count` in the [SQL builder](/integrations/sql#counting) or `PipelineFacet` in [snorql-mongo](/integrations/mongo#counting-with-a-facet).

## Limits

| Setting | Default | Effect |
| --- | --- | --- |
| `MaxLimit` | `100` | Larger `limit` values are rejected, never silently clamped. |
| `DefaultLimit` | `MaxLimit` | Used when the request has no `limit`. |
| `MaxStart` | `1,000,000` | Larger offsets are rejected. |

```qs
GET /articles?pagination[limit]=0
```

<div class="snorql-err"><span class="badge-no">400 Bad Request</span> <code>snorql: invalid pagination: limit 0 must be at least 1</code></div>

```qs
GET /articles?pagination[limit]=101
```

<div class="snorql-err"><span class="badge-no">400 Bad Request</span> <code>snorql: invalid pagination: limit 101 exceeds max 100</code></div>

```qs
GET /articles?pagination[start]=2000000
```

<div class="snorql-err"><span class="badge-no">400 Bad Request</span> <code>snorql: invalid pagination: start 2000000 exceeds max 1000000</code></div>

```qs
GET /articles?pagination[start]=-1
```

<div class="snorql-err"><span class="badge-no">400 Bad Request</span> <code>snorql: invalid pagination: start must be non-negative</code></div>

## Page numbers

Snorql has no `page` and `pageSize`. Convert in the client: `start = (page - 1) * pageSize`, `limit = pageSize`.

```qs
GET /articles?pagination[page]=2
```

<div class="snorql-err"><span class="badge-no">400 Bad Request</span> <code>snorql: invalid pagination: unknown pagination key "page"</code></div>

## Deep paging

Large offsets are slow in every database, because it must read and discard every skipped row. `MaxStart` is a guard rail, not a fix. For feeds that clients scroll deeply, prefer keyset pagination: sort by a unique, indexed field and filter past the last value you returned (here `$lt` on `views`; a unique column such as `id` is better).

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles
  ?filters[views][$lt]=1200
  &sort[0]=views:desc
  &pagination[limit]=25
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "filters": {
    "views": {
      "$lt": 1200
    }
  },
  "sort": [
    "views:desc"
  ],
  "pagination": {
    "limit": 25
  }
}
```

</Tab>
<Tab label="Parsed query">

```json-tree depth=9 title="*snorql.Query"
{
  "filters": {
    "field": "views",
    "op": "$lt",
    "type": "condition",
    "values": [
      1200
    ]
  },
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
SELECT * FROM "articles" WHERE "views" < $1 ORDER BY "views" DESC LIMIT 25

-- args: [1200]
```

</Tab>
</Tabs>

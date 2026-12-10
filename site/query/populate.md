# Populate

<p class="lead">Include related data with <code>populate</code>. Relations come from <code>Relation(...)</code> in your schema, and each populated relation is validated against its <b>own</b> schema.</p>

Relations are never included unless asked for. There are three forms.

## Wildcard

`populate=*` includes every relation of the schema **except** those declared with `snorql.Hidden()`. It must be used alone.

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles?populate=*
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "populate": "*"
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
      "relation": "author"
    },
    {
      "relation": "tags"
    }
  ]
}
```

</Tab>
</Tabs>

## List of relations

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles
  ?populate[0]=author
  &populate[1]=tags
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "populate": [
    "author",
    "tags"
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
  "populate": [
    {
      "relation": "author"
    },
    {
      "relation": "tags"
    }
  ]
}
```

</Tab>
</Tabs>

## Per-relation options

Key by relation name to shape each one. Each relation accepts `fields`, `sort`, `filters` and a nested `populate`:

```qs
populate[author][fields][0]=name
populate[author][sort][0]=name:asc
populate[author][filters][name][$containsi]=a
populate[author][populate][profile][fields][0]=bio
```

### Selecting fields of a relation

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles
  ?populate[author][fields][0]=name
  &populate[author][fields][1]=country
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "populate": {
    "author": {
      "fields": [
        "name",
        "country"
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
        "name",
        "country"
      ],
      "relation": "author"
    }
  ]
}
```

</Tab>
</Tabs>

### Filtering and sorting a relation

Inside a populate, `filters` and `sort` use the **related** schema's rules, and apply to the related rows:

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles
  ?populate[tags][filters][label][$in][0]=go
  &populate[tags][filters][label][$in][1]=sql
  &populate[tags][sort][0]=label:asc
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "populate": {
    "tags": {
      "filters": {
        "label": {
          "$in": [
            "go",
            "sql"
          ]
        }
      },
      "sort": [
        "label:asc"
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
      "filters": {
        "field": "label",
        "op": "$in",
        "type": "condition",
        "values": [
          "go",
          "sql"
        ]
      },
      "relation": "tags"
    }
  ]
}
```

</Tab>
</Tabs>

### Nested relations

Nest under `populate`, keyed by the inner relation's name:

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles
  ?populate[author][fields][0]=name
  &populate[author][populate][profile][fields][0]=bio
```

</Tab>
<Tab label="JSON body">

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "populate": {
    "author": {
      "fields": [
        "name"
      ],
      "populate": {
        "profile": {
          "fields": [
            "bio"
          ]
        }
      }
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
      "populate": [
        {
          "fields": [
            "bio"
          ],
          "relation": "profile"
        }
      ],
      "relation": "author"
    }
  ]
}
```

</Tab>
</Tabs>

::: warning Keyed, not indexed
Inside a relation use `populate[author][populate][profile]`, not `populate[author][populate][0]=profile`. The indexed form is only for the top level. If you build queries with `qs`, express nested populate as objects, not arrays.
:::

## Depth

A relation can only be reached up to its declared `maxDepth`. With `profile` declared at depth 3, the nested examples above are fine. A relation declared with depth `1` can only be populated directly on the root, never through another relation:

```go
Relation("revisions", revisionSchema, 1, snorql.Hidden())
```

Asking for more depth than a relation allows is rejected with `ErrNestingTooDeep`, for example `relation "profile" at depth 1 exceeds max depth 1`. Raise the **inner** relation's `maxDepth` to allow it.

## Rules

- You cannot mix the list form (`populate[0]=author`) and the keyed form (`populate[author][fields][0]=name`) in one request. Use the keyed form for everything.
- `populate=*` cannot be combined with other populate parameters.
- Dotted paths (`populate[0]=author.profile`) are not supported. Nest instead.
- In a request body, a nested relation needs at least one option (`fields`, `sort` or `filters`) to be recorded.

```qs
GET /articles
  ?populate[0]=author
  &populate[author][fields][0]=name
```

<div class="snorql-err"><span class="badge-no">400 Bad Request</span> <code>snorql: invalid populate: cannot mix shorthand/indexed and relation-keyed syntax</code></div>

```qs
GET /articles?populate[0]=author.profile
```

<div class="snorql-err"><span class="badge-no">400 Bad Request</span> <code>snorql: invalid populate: unknown relation</code></div>

```qs
GET /articles?populate[0]=comments
```

<div class="snorql-err"><span class="badge-no">400 Bad Request</span> <code>snorql: invalid populate: unknown relation</code></div>

## What your adapter does with it

Snorql validates populate and expands the wildcard. Loading the related rows is the adapter's job:

| Adapter | How populate runs |
| --- | --- |
| [snorql-gorm](/integrations/gorm) | `Preload`, with per-relation fields, filters, sort and depth |
| [snorql-mongo](/integrations/mongo) | `$lookup` stages in `Pipeline` (results are always arrays) |
| [SQL builder](/integrations/sql#populate) | Not one statement. `sql.Loader` runs one `SELECT ... WHERE key IN (...)` per relation and stitches the rows together. |

Writing your own loader? Two helpers do the bookkeeping:

```go
for _, p := range snorql.ResolvePopulates(schema, q) { // expands populate=*, skips Hidden
    rel, _ := schema.Relation(p.Relation)
    sub := snorql.PopulateQuery(p) // the relation's own fields, filters, sorts
    // run sub against rel.Target ...
}
```

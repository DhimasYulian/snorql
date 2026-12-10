# JSON bodies & HTTP QUERY

<p class="lead">Long filters do not fit comfortably in a URL, and URLs end up in access logs. <a href="https://www.rfc-editor.org/rfc/rfc10008">RFC 10008</a> defines the HTTP <code>QUERY</code> method: safe, idempotent and cacheable like <code>GET</code>, but the query travels in the body. Snorql supports it directly.</p>

## Entry points

| Function | Purpose |
| --- | --- |
| `ParseRequest(r, schema, opts...)` | `GET` and `HEAD` read the URL query string. `QUERY` and `POST` read the body. Other methods return `ErrUnsupportedMethod`. |
| `ParseBody(contentType, body, schema, opts...)` | Parse a body you already have. |
| `HTTPStatus(method, err)` | The suggested status code for an error. |
| `AcceptQuery` | The value for the `Accept-Query` response header. |
| `MethodQuery` | The string `"QUERY"`. |

For `QUERY` and `POST` the URL query string is ignored.

```go
func list(w http.ResponseWriter, r *http.Request) {
    q, err := snorql.ParseRequest(r, schema)
    if err != nil {
        http.Error(w, err.Error(), snorql.HTTPStatus(r.Method, err))
        return
    }
    if r.Method == snorql.MethodQuery {
        w.Header().Set("Accept-Query", snorql.AcceptQuery)
    }
    // ... run q ...
}
```

With Go's `http.ServeMux`, register the method in the pattern:

```go
mux.HandleFunc("GET /articles", list)
mux.HandleFunc("QUERY /articles", list)
```

## Media types

| `Content-Type` | Body |
| --- | --- |
| `application/json` | A JSON object that mirrors the bracket syntax (below). |
| `application/x-www-form-urlencoded` | The exact bracket syntax, in the body. Always strict. |

A missing or malformed `Content-Type` is `ErrInvalidBody` (400). Any other type, including `+json` variants and non-UTF-8 charsets, is `ErrUnsupportedMediaType` (415). Content is never sniffed, as the RFC requires.

## The JSON format

The JSON document is flattened to the **same path and value pairs** as the query string, then goes through identical build and validate stages:

- object members become path segments,
- array elements become numeric indices,
- strings, numbers and booleans become values (numbers keep their literal text, so integers beyond 2^53 stay exact),
- `null` is rejected.

So the two forms are interchangeable, and produce equal `Query` values:

<Tabs group="req">
<Tab label="Query string">

```qs
GET /articles
  ?filters[title][$containsi]=go
  &filters[views][$between][0]=10
  &filters[views][$between][1]=500
  &filters[$or][0][status][$eq]=draft
  &filters[$or][1][status][$in][0]=review
  &filters[$or][1][status][$in][1]=scheduled
  &filters[$not][deletedAt][$null]=true
  &fields[0]=title&fields[1]=status
  &sort[0]=publishedAt:desc&sort[1]=title
  &pagination[start]=20&pagination[limit]=25
```

</Tab>
<Tab label="JSON body">

```json-tree depth=3 title="QUERY /articles   Content-Type: application/json"
{
  "filters": {
    "title": { "$containsi": "go" },
    "views": { "$between": [10, 500] },
    "$or": [
      { "status": { "$eq": "draft" } },
      { "status": { "$in": ["review", "scheduled"] } }
    ],
    "$not": { "deletedAt": { "$null": true } }
  },
  "fields": ["title", "status"],
  "sort": ["publishedAt:desc", "title"],
  "pagination": { "start": 20, "limit": 25 }
}
```

</Tab>
</Tabs>

`groupBy`, `agg` and `populate` map the same way:

```json-tree depth=3 title="Grouping and populate in JSON"
{
  "groupBy": ["status"],
  "agg": {
    "total": { "func": "count" },
    "views": { "func": "sum", "field": "views" }
  },
  "populate": {
    "author": { "fields": ["name"], "filters": { "name": { "$eq": "Ada" } } }
  }
}
```

`populate` also accepts `"*"` and a list of names: `"populate": ["author"]`.

Parameters are put in a canonical order, so two documents that differ only in key order produce **equal** `Query` values. That makes the parsed query a good cache key: RFC 10008 makes `QUERY` responses cacheable on the request content.

## What is rejected

Unknown top-level keys (a typo such as `"filter"`), duplicate keys at any depth, `null`, empty keys, invalid UTF-8 and lone surrogates, data after the object, bodies over `MaxBodyBytes` (256 KiB), nesting beyond `MaxPathDepth`, and more than `MaxParams` values.

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "filter": {
    "title": {
      "$eq": "x"
    }
  }
}
```

<div class="snorql-err"><span class="badge-no">400 Bad Request</span> <code>snorql: unknown parameter: unknown parameter filter</code></div>

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "filters": {}
}
```

<div class="snorql-err"><span class="badge-no">400 Bad Request</span> <code>snorql: invalid request body: duplicate key "filters"</code></div>

```json-tree depth=6 title="QUERY /articles   Content-Type: application/json"
{
  "filters": {
    "title": null
  }
}
```

<div class="snorql-err"><span class="badge-no">400 Bad Request</span> <code>snorql: invalid request body: null is not allowed</code></div>

## Status codes

`HTTPStatus(method, err)` maps an error to a status:

| Situation | Status |
| --- | --- |
| Body over the limit | `413` |
| Unsupported media type | `415` |
| Unsupported method | `405` |
| Malformed JSON or form, missing `Content-Type`, limits exceeded, unknown parameter | `400` |
| Well-formed `QUERY` or `POST` body that fails schema validation | `422` (as RFC 10008 section 2 suggests) |
| The same failure on `GET` | `400` |
| An error that did not come from Snorql | `500` |

## Browsers and CORS

`QUERY` is not a CORS-safelisted method, so a cross-origin browser request triggers a preflight. Answer it with `Access-Control-Allow-Methods: QUERY` and allow the `Content-Type` header.

## A note on JSON versions

Snorql streams tokens with `encoding/json` (v1) and enforces duplicate-key rejection, depth and size limits, exact number text and UTF-8 validity itself. On Go 1.27 and later, `encoding/json` is implemented on top of v2, so you get its speed with no code change.

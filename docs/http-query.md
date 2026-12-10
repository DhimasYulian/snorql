# HTTP QUERY and JSON bodies

[RFC 10008](https://www.rfc-editor.org/rfc/rfc10008) (June 2026) defines the
`QUERY` method: like `GET` it is safe, idempotent and cacheable, but the query
travels in the request content. The RFC deliberately does not define a body
format; the media type does. Snorql defines two.

## Entry points

| Function | Purpose |
| -------- | ------- |
| `ParseRequest(r, schema, opts...)` | `GET`/`HEAD` → URL query string. `QUERY`/`POST` → body. Anything else → `ErrUnsupportedMethod`. |
| `ParseBody(contentType, body, schema, opts...)` | Parse a body you already have. |
| `HTTPStatus(method, err)` | Suggested status code for an error. |
| `AcceptQuery` | Value for the `Accept-Query` response header. |

For `QUERY` and `POST` the URL query string is ignored.

## Media types

| Content-Type | Format |
| ------------ | ------ |
| `application/x-www-form-urlencoded` | The bracket syntax, in the body. Always strict. |
| `application/json` | A JSON object mirroring the bracket syntax (below). |

A missing or malformed `Content-Type` is `ErrInvalidBody` (400). Other media
types (including `+json` variants) and non-UTF-8 charsets are
`ErrUnsupportedMediaType` (415). Content is never sniffed, as RFC 10008
requires.

## JSON format

The JSON document is flattened to the same path/value pairs as the query
string and then goes through the identical build and validate stages:

- object members become path segments,
- array elements become numeric indices,
- strings, numbers and booleans become values (numbers keep their literal text,
  so integers beyond 2^53 are exact),
- `null` is rejected.

```json
{
  "filters": {
    "title": {"$containsi": "go"},
    "views": {"$between": [10, 500]},
    "$or": [
      {"status": {"$eq": "draft"}},
      {"status": {"$in": ["a", "b"]}}
    ],
    "$not": {"deletedAt": {"$null": true}}
  },
  "fields": ["title", "status"],
  "sort": ["createdAt:desc", "title"],
  "groupBy": ["status"],
  "agg": {"total": {"func": "sum", "field": "views"}},
  "pagination": {"start": 20, "limit": 25},
  "populate": {"author": {"fields": ["name"], "filters": {"name": {"$eq": "Alice"}}}}
}
```

is exactly

```
filters[title][$containsi]=go&filters[views][$between][0]=10&filters[views][$between][1]=500
&filters[$or][0][status][$eq]=draft&filters[$or][1][status][$in][0]=a&filters[$or][1][status][$in][1]=b
&filters[$not][deletedAt][$null]=true&fields[0]=title&fields[1]=status&sort[0]=createdAt:desc&sort[1]=title
&pagination[start]=20&pagination[limit]=25
&populate[author][fields][0]=name&populate[author][filters][name][$eq]=Alice
```

Parameters are canonically ordered, so two documents that differ only in
object-key order produce equal `Query` values (useful for cache keys: RFC 10008
makes QUERY responses cacheable on the request content).

Populate accepts `"populate": "*"`, `["author"]`, or an object keyed by
relation, as in the query string.

## What is rejected

Unknown top-level keys (typos such as `"filter"`), duplicate object keys at
any depth, `null`, empty keys, invalid UTF-8 and lone surrogates, trailing data
after the object, bodies over `Limits.MaxBodyBytes` (256 KiB default), nesting
beyond `Limits.MaxPathDepth`, more than `Limits.MaxParams` values.

## Status codes

`HTTPStatus(method, err)`:

| Error | Status |
| ----- | ------ |
| body over the limit | 413 |
| unsupported media type | 415 |
| unsupported method | 405 |
| malformed JSON/form, missing Content-Type, limits, unknown parameter | 400 |
| well-formed body failing schema validation, `QUERY`/`POST` | 422 (RFC 10008 §2) |
| same, `GET` | 400 |
| not a Snorql error | 500 |

## Implementation note: JSON v1 vs v2

Snorql uses `encoding/json` (v1) token streaming rather than `encoding/json/v2`,
because v2 is stable only from Go 1.27 and Snorql supports Go 1.26. The tokenizer
is wrapped so Snorql itself enforces duplicate-key rejection, depth and size
limits, exact number text and UTF-8 validity. On Go 1.27+ `encoding/json` is
implemented on top of v2, so you get its speed without any code change.

## Example server

```go
func handler(schema *snorql.Schema) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        q, err := snorql.ParseRequest(r, schema)
        if err != nil {
            http.Error(w, err.Error(), snorql.HTTPStatus(r.Method, err))
            return
        }
        if r.Method == snorql.MethodQuery {
            w.Header().Set("Accept-Query", snorql.AcceptQuery)
        }
        // run q through snorql/sql, snorql-gorm or snorql-mongo
    }
}
```

Go 1.26's `net/http` server passes unknown methods such as `QUERY` through to
your handler; with `http.ServeMux` register the pattern as `"QUERY /articles"`.

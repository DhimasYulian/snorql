# Errors & status codes

<p class="lead">Every rejection is a structured error you can inspect, and <code>snorql.HTTPStatus</code> maps it to the right HTTP status.</p>

## Inspecting an error

```go
q, err := snorql.ParseRequest(r, schema)
if err != nil {
    var qerr *snorql.Error
    if errors.As(err, &qerr) {
        fmt.Println(qerr.Kind)     // sentinel, e.g. snorql.ErrOperatorNotAllowed
        fmt.Println(qerr.Path)     // e.g. ["author", "name"]
        fmt.Println(qerr.Field)    // e.g. "title"
        fmt.Println(qerr.Operator) // e.g. "$containsi"
        fmt.Println(qerr.Message)
    }
    if errors.Is(err, snorql.ErrUnknownField) {
        // ...
    }
}
```

`snorql.Error` implements `Unwrap`, so `errors.Is` matches its `Kind`. Parse and build errors stop at the **first** problem. Validation errors are **collected** across filters, fields, sort, populate and pagination, and joined with `errors.Join`.

## Status codes

`snorql.HTTPStatus(method, err)`:

| Error class | `GET` | `QUERY` / `POST` |
| --- | --- | --- |
| Syntax, limits, unknown parameter, malformed body | `400` | `400` |
| Well-formed but fails the schema | `400` | `422` |
| Body too large (`ErrBodyTooLarge`) | `413` | `413` |
| Unsupported media type | `415` | `415` |
| Unsupported method | `405` | `405` |
| Missing schema, or an error that did not come from Snorql | `500` | `500` |

## Error reference

### Syntax and limits (400)

| Error | Meaning | Example |
| --- | --- | --- |
| `ErrEmptyKey`, `ErrEmptySegment` | A key or a bracket segment is empty. | `filters[][$eq]=1` |
| `ErrInvalidSyntax`, `ErrUnexpectedCharacter` | Unbalanced or misplaced brackets. | `filters[title=go` |
| `ErrLimitExceeded` | A parameter, key, value, depth or list limit was exceeded. | 101 values in `$in` |
| `ErrUnknownParameter` | Unknown top-level parameter (strict mode and bodies). | `filter[title]=x` |
| `ErrInvalidBody` | Malformed or missing body or `Content-Type`; duplicate keys; `null`. | |
| `ErrInvalidFilters` | Malformed filter tree. | `$in` without indices, `$between` without two values |
| `ErrInvalidFields` | Malformed `fields`. | duplicate index |
| `ErrInvalidSort` | Malformed `sort`. | direction `up` |
| `ErrInvalidGroupBy` | Malformed `groupBy`. | |

### Schema validation (400, or 422 for QUERY and POST)

| Error | Meaning | Example |
| --- | --- | --- |
| `ErrUnknownField` | Field not declared for that capability, or unknown relation. | `filters[password][$eq]=x` |
| `ErrOperatorNotAllowed` | Operator not declared on the field. | `$gt` on a string-only field |
| `ErrInvalidValue` | Value does not match the field type. | `filters[views][$gt]=lots` |
| `ErrInvalidPath` | Empty or malformed field path. | |
| `ErrNestingTooDeep` | `$and`/`$or`/`$not` nesting, path length or populate depth exceeded. | |
| `ErrUnknownFilterNode` | A filter node of an unknown kind (hand-built queries). | |
| `ErrUnknownGroupBy` | `groupBy` field is not `Groupable`. | `groupBy[0]=title` |
| `ErrInvalidPopulate` | Unknown relation, mixed syntaxes, bad wildcard. | |
| `ErrInvalidPagination` | `limit` or `start` out of range or not a number. | `pagination[limit]=0` |
| `ErrInvalidAggregation` | Bad function, alias or field; grouping rules broken. | `agg[x y][func]=count` |

### Request errors

| Error | Status | Meaning |
| --- | --- | --- |
| `ErrUnsupportedMethod` | `405` | `ParseRequest` handles `GET`, `HEAD`, `QUERY` and `POST`. |
| `ErrUnsupportedMediaType` | `415` | Body type other than JSON or form. |
| `ErrBodyTooLarge` | `413` | Body over `Limits.MaxBodyBytes`. |
| `ErrMissingSchema` | `500` | You passed a `nil` schema. |

## Known rough edge

A field node can hold only one operator. A request that puts two operators on one field (`filters[views][$gt]=1&filters[views][$lt]=9`) is rejected with a plain error that is not a `*snorql.Error`, so `HTTPStatus` currently reports it as `500`. If you want it to be a `400`, check for it in your handler, or write the range with `$between` or `$and` ([Filters](/query/filters#several-conditions-on-one-field)).

## Returning errors to clients

Snorql messages name the offending field and operator, which is helpful to API consumers, and they never include your schema's internals beyond the names a client sent. A typical JSON error response:

```json-tree title="400 Bad Request"
{
  "error": "snorql: unknown field: \"password\" is not filterable",
  "status": 400
}
```

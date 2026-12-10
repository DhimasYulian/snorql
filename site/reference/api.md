# Go API

<p class="lead">A guide to the exported API of <code>github.com/DhimasYulian/snorql</code>. Full signatures live on <a href="https://pkg.go.dev/github.com/DhimasYulian/snorql">pkg.go.dev</a>.</p>

## Parsing

| Function | Description |
| --- | --- |
| `Parse(values url.Values, schema *Schema, opts ...Option) (*Query, error)` | Parse, build and validate query values. |
| `ParseRequest(r *http.Request, schema *Schema, opts ...Option) (*Query, error)` | `GET`/`HEAD` read the URL; `QUERY`/`POST` read the body. |
| `ParseBody(contentType string, body io.Reader, schema *Schema, opts ...Option) (*Query, error)` | Parse a body you already have. |
| `HTTPStatus(method string, err error) int` | Suggested status code for an error. |

| Option | Description |
| --- | --- |
| `Strict()` | Reject unknown top-level parameters. |
| `WithLimits(Limits)` | Override resource limits. See [Security & limits](/reference/security#resource-limits). |

`DefaultLimits()` returns the default `Limits`. Constants: `MethodQuery`, `MediaTypeJSON`, `MediaTypeForm`, `AcceptQuery`.

## Schema

| | |
| --- | --- |
| `NewSchema(name) *SchemaBuilder` | Start a schema. |
| `SchemaBuilder` | `Filterable`, `Sortable`, `Selectable`, `Groupable`, `Aggregatable`, `Relation`, `MaxLimit`, `DefaultLimit`, `MaxStart`, `Build`. See [Defining a schema](/guide/schema). |
| `Hidden() RelationOption` | Keep a relation out of `populate=*`. |

A built `*Schema` is immutable and exposes read-only accessors:

| Method | Returns |
| --- | --- |
| `Name()` | The resource name. |
| `Filterable(name)` | `(FieldDef, bool)`. |
| `FilterableFields()`, `SortableFields()`, `SelectableFields()` | Sorted field names. |
| `Sortable(name)`, `Selectable(name)`, `Groupable(name)`, `Aggregatable(name)` | `bool`. |
| `Relation(name)` | `(RelationDef, bool)`. |
| `Relations()`, `RelationNames()` | A copy of the relations, or sorted names. |
| `MaxLimit()`, `DefaultLimit()`, `MaxStart()` | The paging limits. |

`FieldDef` has `Name`, `Type`, `Allows(op)` and `Operators()`. `RelationDef` has `Name`, `Target`, `MaxDepth` and `HiddenFromWildcard`.

Constants: `DefaultMaxLimit` (100), `AbsoluteMaxLimit` (1000), `DefaultMaxStart` (1,000,000). Field types: `TypeString`, `TypeInt`, `TypeNumber`, `TypeBool`, `TypeDate`.

## The query

```go
type Query struct {
    Filters      Filter        // nil when no filters
    Fields       []Field
    Sort         []Sort
    GroupBy      []Field
    Aggregations []Aggregation
    Pagination   Pagination
    Populates    []Populate
    PopulateAll  bool          // populate=* was requested
}
```

| Type | Fields |
| --- | --- |
| `Filter` | Interface, implemented by `Condition`, `And`, `Or`, `Not`. |
| `Condition` | `Path`, `Operator`, `Value` (raw strings), `FieldType`, `Values` (coerced; `nil` for `$null` and `$notNull`). |
| `And`, `Or` | `Filters []Filter`. |
| `Not` | `Filter Filter`. |
| `Sort` | `Path`, `Direction` (`SortAsc` or `SortDesc`). |
| `Pagination` | `Start *int`, `Limit *int`. |
| `Populate` | `Relation`, `Fields`, `Filters`, `Sorts`, `Populates`. |
| `Aggregation` | The `agg` parameter. `Alias`, `Func` (`count`, `sum`, `avg`), `Field` (`*` for `count`). |

After `Parse`, `Pagination.Limit` is always set (the schema default when the request had none).

## Helpers for adapters and handlers

| Function | Description |
| --- | --- |
| `ResolvePopulates(schema, q)` | The populate directives to apply, expanding `populate=*` and skipping hidden relations. |
| `PopulateQuery(p)` | A populate's own fields, filters and sorts as a standalone `*Query`. |
| `EscapeLike(s)` | Escape `\`, `%`, `_` for a `LIKE` pattern. |
| `EscapeLikeWith(s, esc)` | The same with a custom escape byte (use with `ESCAPE '<esc>'`). |
| `IsNullOperator(op)`, `IsNotNullOperator(op)` | Detect the value-less operators. |
| `ValidAlias(s)` | Is `s` a safe aggregation alias. |
| `Coerce(type, raw)` | Convert raw text to the field type's Go value. |

## Errors

`Error` (alias of the structured error) with `Kind`, `Path`, `Field`, `Operator`, `Message`. Sentinels are listed in [Errors & status codes](/reference/errors).

## SQL builder

`github.com/DhimasYulian/snorql/sql`: `Builder{Dialect, Table, Column, IgnorePopulate}` with `Select`, `Count` and `Parts`; dialects `Postgres`, `MySQL`, `SQLite`; `SnakeCase`; errors `ErrInvalid`, `ErrUnsupported`, `ErrConfig`. See [SQL builder](/integrations/sql).

# Security & limits

<p class="lead">Snorql is designed to sit directly behind untrusted input. These are the guarantees it makes, the limits it enforces, and the things it deliberately leaves to you.</p>

## Guarantees

| Threat | Defence |
| --- | --- |
| Reading or filtering by an unintended column | **Allow-list schema.** Only declared fields, operators, relations and aggregations are reachable. |
| SQL injection through values | Values are **bound** as arguments, never concatenated, and coerced to the declared type. |
| SQL injection through identifiers | Column and alias names are quoted, validated against the schema, and aliases must match `[A-Za-z_][A-Za-z0-9_]{0,62}`. |
| `LIKE` wildcard abuse | `%`, `_` and the escape character in user text are escaped, so text matches literally. |
| Wrong operator for a type | Checked **when the schema is built** (pattern operators are string-only). |
| Precision loss | `TypeInt` keeps full 64-bit precision. `TypeNumber` rejects `NaN` and `Inf`. |
| Oversized or adversarial input | Resource limits on every parse (below). |
| Unbounded result sets | A request without `limit` gets the schema's `DefaultLimit`. `limit` must be `1..MaxLimit`; `start` is capped by `MaxStart`. |
| Silent misreads | Duplicate scalars, negative or repeated indices and mixed scalar and indexed values are errors, not "last one wins". |
| Typos | `snorql.Strict()` rejects unknown top-level parameters. Bodies are always strict. |
| Schema tampering at runtime | A built `Schema` is immutable, and its getters return copies. |
| Adapters dropping what they cannot translate | Adapters **fail closed** and re-validate fields and operators. |

## Resource limits

Applied to every parse, before schema validation. Override with `snorql.WithLimits`; zero fields keep the default.

| Limit | Field | Default |
| --- | --- | --- |
| Parameters per request | `MaxParams` | 512 |
| Key length | `MaxKeyLength` | 512 bytes |
| Value length | `MaxValueLength` | 1 KiB |
| Path segments per key | `MaxPathDepth` | 32 |
| Values per `$in` / `$notIn` | `MaxListValues` | 100 |
| Body size (`QUERY` and `POST`) | `MaxBodyBytes` | 256 KiB |

```go
q, err := snorql.ParseRequest(r, schema, snorql.WithLimits(snorql.Limits{
    MaxParams:    64,
    MaxBodyBytes: 32 << 10,
}))
```

Further fixed caps: logical nesting of `$and`/`$or`/`$not` is 10 levels, and a field path through relations is at most 10 hops.

## Authorization is yours

Snorql answers "is this query shaped acceptably?". It does **not** answer "may this user see these rows?". Apply row-level rules yourself, next to the Snorql query, so a client can never widen them:

```go
stmt, _ := b.Select(schema, q)
// wrong: trusting a client-supplied filter such as filters[tenantId][$eq]=...
// right: parts := b.Parts(...) and add  AND tenant_id = $n  from the session
```

Do not make tenant or ownership columns `Filterable` unless clients are meant to choose them.

## Recommendations

1. **Use `snorql.Strict()`** for query strings, unless the same string carries unrelated parameters.
2. **Keep schemas small.** Every `Filterable`, `Selectable` and relation is attack surface and a performance promise.
3. **Never make secrets `Selectable`.** Also apply a projection yourself when `fields` is absent.
4. **Rate-limit and time-out** your endpoints. `$containsi` over a large table is expensive whatever the validation says.
5. **Index what you expose.** Offer pattern operators only where a scan is acceptable.
6. **Keep `MaxLimit` modest** and consider keyset pagination for deep paging.
7. **Log the error `Kind`**, not just the message, to spot probing (a burst of `ErrUnknownField` is worth noticing).

## Testing

The parsers are fuzz-tested, and the repository has mutation-style regression tests for each past vulnerability (alias injection, key overwrite, silent filter drops, unbounded limits). Run the fuzzers locally:

```bash
make fuzz
```

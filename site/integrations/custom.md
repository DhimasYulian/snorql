# Write your own adapter

<p class="lead">Elasticsearch, a query builder, a remote service: if Snorql has no adapter for it, you need one short function. The repository's <code>_example</code> directory is the official porting contract.</p>

## The walker

A filter is a tree of four node types. Walk it with a type switch:

```go
func walk(f snorql.Filter) (string, error) {
    switch n := f.(type) {
    case snorql.Condition:
        return condition(n)
    case snorql.And:
        return join(n.Filters, " AND ")
    case snorql.Or:
        return join(n.Filters, " OR ")
    case snorql.Not:
        inner, err := walk(n.Filter)
        return "NOT (" + inner + ")", err
    case nil:
        return "", nil
    default:
        return "", fmt.Errorf("unknown filter node %T", f) // fail closed
    }
}
```

## Translating a condition

```go
func condition(c snorql.Condition) (string, error) {
    field := strings.Join(c.Path, ".")

    // $null and $notNull carry no values.
    if snorql.IsNullOperator(c.Operator)    { return field + " IS NULL", nil }
    if snorql.IsNotNullOperator(c.Operator) { return field + " IS NOT NULL", nil }

    switch c.Operator {
    case snorql.OpEq:       return field + " = " + bind(valueAt(c, 0)), nil
    case snorql.OpGt:       return field + " > " + bind(valueAt(c, 0)), nil
    case snorql.OpBetween:  return field + " BETWEEN " + bind(valueAt(c, 0)) + " AND " + bind(valueAt(c, 1)), nil
    case snorql.OpContains: return field + " LIKE " + bind("%"+snorql.EscapeLike(c.Value[0])+"%"), nil
    // ... $ne $gte $lt $lte $in $notIn $containsi $startsWith $endsWith
    default:
        return "", fmt.Errorf("unsupported operator %s", c.Operator)
    }
}

// valueAt prefers the type-coerced values snorql.Parse already produced.
func valueAt(c snorql.Condition, i int) any {
    if i < len(c.Values) {
        return c.Values[i]
    }
    if v, err := snorql.Coerce(c.FieldType, c.Value[i]); err == nil {
        return v
    }
    return ""
}
```

## Checklist

1. **Fail closed.** Return an error for any node, operator or path you cannot translate. Never skip it.
2. **Bind values.** Use `Condition.Values` (typed). For hand-built queries fall back to `snorql.Coerce(c.FieldType, raw)`.
3. **Escape patterns.** Wrap user text with `snorql.EscapeLike`, or `snorql.EscapeLikeWith(s, '!')` to avoid backslash-in-`ESCAPE` differences between dialects.
4. **Quote identifiers.** Field names are schema-validated, but still quote them in your target language.
5. **Re-check the schema** if you accept hand-built queries: use `schema.Filterable(name)` and `FieldDef.Allows(op)`.
6. **Handle the rest separately.** `Sort`, `Fields`, `GroupBy`, `Aggregations` (the `agg` parameter) and `Pagination` are plain field and value mappings. Use `Pagination.Limit` and `Pagination.Start` directly.
7. **Populate.** `snorql.ResolvePopulates(schema, q)` expands the wildcard and skips hidden relations; `snorql.PopulateQuery(p)` gives a relation's own fields, filters and sorts as a standalone query.
8. **Validate aliases** with `snorql.ValidAlias` before using an aggregation alias as a column name.

Run the reference implementation:

```bash
go run ./_example
```

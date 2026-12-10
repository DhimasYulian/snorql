# Snorql Example

This directory contains the official porting contract for integrating Snorql with
a database or query builder that does not yet have a first-class adapter.

## Running

```bash
go run ./_example
```

## Filter Walker Pattern (porting contract)

**This is the official reference contract for integrating Snorql with any
database or query builder.** It teaches the core pattern every adapter must
support:

- Type-switching on `snorql.Filter` to handle `Condition`, `And`, `Or`, `Not`
- Recursive walking with depth tracking
- Translating `snorql.Condition` operators to target expressions
- Reading values through `valueAt`, which uses the type-coerced
  [snorql.Condition.Values] populated by `snorql.Parse` and falls back to
  [snorql.Coerce] for hand-built queries
- Escaping LIKE wildcards in user input with [snorql.EscapeLike]
- Detecting the value-less `$null` / `$notNull` operators via
  [snorql.IsNullOperator] / [snorql.IsNotNullOperator]

To integrate Snorql with a new database, copy this example and replace the string
output with your target query builder calls.

> Ready-made adapters exist so you rarely need to write this yourself:
> [`snorql-gorm`](https://github.com/DhimasYulian/snorql-gorm) for GORM,
> [`snorql-mongo`](https://github.com/DhimasYulian/snorql-mongo) for MongoDB, and
> the dependency-free [`snorql/sql`](../sql) package for plain SQL
> (PostgreSQL, MySQL, SQLite).

## Adding Your Own Integration

The `_example/main.go` example is the official porting contract. To integrate
Snorql with a new database:

1. Copy the `walkFilterVerbose` / `walkCondition` type-switch skeleton
2. Replace the string output with your target query builder calls
3. Read condition values through the `valueAt` pattern so you bind coerced
   `Condition.Values` (falling back to `snorql.Coerce`)
4. Escape user input for pattern operators with `snorql.EscapeLike` (or `snorql.EscapeLikeWith` to avoid backslash-in-ESCAPE dialect issues)
5. Handle `Sort`, `Fields`, and `Pagination` separately (they're straightforward field/value mappings)

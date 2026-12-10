# Choosing an adapter

<p class="lead">Snorql validates the query. An adapter turns the validated <code>*snorql.Query</code> into something your data layer can run. The core has no ORM or driver dependency, so you only add what you use.</p>

| | [SQL builder](/integrations/sql) | [snorql-gorm](/integrations/gorm) | [snorql-mongo](/integrations/mongo) |
| --- | --- | --- | --- |
| Module | `snorql/sql` (in the core) | `github.com/DhimasYulian/snorql-gorm` | `github.com/DhimasYulian/snorql-mongo` |
| Targets | PostgreSQL, MySQL, SQLite via `database/sql` | GORM `db.Scopes` | MongoDB driver v2 |
| Filters | yes | yes | yes |
| Sort, fields, pagination | yes | yes | yes |
| Group and aggregate | yes | yes | yes, via `Pipeline` |
| Populate | yes, `Loader` (one statement per relation) | yes, `Preload` | yes, `$lookup` |
| Filter or sort through a relation | no | no, filter inside `populate` | no |
| Fails on anything it cannot translate | yes | yes | yes |

## Which one?

- **Plain `database/sql`, pgx or sqlx:** the SQL builder. Zero extra dependencies.
- **GORM models and associations:** snorql-gorm.
- **MongoDB:** snorql-mongo.
- **Anything else** (Elasticsearch, a query builder such as squirrel or Bun, an internal service): [write your own adapter](/integrations/custom). It is a short type switch over the filter tree.

## Behaviour all adapters share

- **Fail closed.** A filter, sort or populate that cannot be translated safely is an error, never silently dropped. A query that quietly returns wider results than the client asked for is worse than an error.
- **Re-validation.** Adapters re-check fields and operators against the schema, so a `Query` you built by hand, bypassing `snorql.Parse`, still cannot reach an undeclared column.
- **Typed values.** Values come from `Condition.Values`, already coerced to `int64`, `float64`, `bool`, `time.Time` or `string`.
- **Exact pages.** They apply `limit` and `start` as given. There is no hidden extra row.

## Version pairing

Adapters depend on a released version of the core. Upgrade the core first, then each adapter, and run `go mod tidy`.

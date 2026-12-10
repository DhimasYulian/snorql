// Package sql turns a validated [snorql.Query] into a ready-to-run SQL
// statement with bound arguments. It depends only on the standard library and
// the Snorql core, so it works with database/sql, sqlx, pgx or any driver
// without pulling in an ORM.
//
//	b := sql.Builder{Dialect: sql.Postgres, Table: "articles"}
//	stmt, err := b.Select(schema, q)
//	rows, err := db.QueryContext(ctx, stmt.SQL, stmt.Args...)
//
// # Safety
//
// Every value is bound as an argument ($1 or ?), never concatenated. Every
// identifier (table, column, alias) is quoted for the dialect with embedded
// quotes doubled. Every field name is re-checked against the schema (filterable
// with the operator allowed, selectable, sortable, groupable, aggregatable), so
// even a hand-built [snorql.Query] that skipped [snorql.Parse] cannot reach a column
// the schema does not declare.
//
// # Column naming
//
// Snorql field names are mapped to column names by [Builder.Column]; the default
// is [SnakeCase] ("createdAt" becomes created_at). Supply your own function
// when your columns differ.
//
// # Dialects
//
//   - [Postgres]: $1 placeholders, "quoted" identifiers, ILIKE for $containsi.
//   - [MySQL]: ? placeholders, `quoted` identifiers, LOWER() LIKE LOWER().
//   - [SQLite]: ? placeholders, "quoted" identifiers, LOWER() LIKE LOWER().
//
// Pattern operators use LIKE ... ESCAPE '!' with wildcards escaped by
// [snorql.EscapeLikeWith], which is portable across all three dialects.
//
// # Semantics worth knowing
//
//   - $ne and $notIn follow SQL three-valued logic: rows where the column is
//     NULL do not match. Add an explicit $null filter if you need them.
//   - $contains/$startsWith/$endsWith are case-sensitive on PostgreSQL and
//     follow the column collation on MySQL and SQLite. Their "i" variants
//     ($containsi, $startsWithi, $endsWithi) are always case-insensitive.
//
// # Not supported
//
// Filters or sorts across a relation path (author.name) need a JOIN and
// return [ErrUnsupported].
//
// Populate cannot be expressed as one statement, so [Builder] returns
// [ErrUnsupported] for it (or skips it with [Builder.IgnorePopulate]); use
// [Loader] to run it.
//
// # Populate
//
// A [Loader] runs the extra statements populate needs: one per relation per
// level, never one per row. The application registers a [Link] per relation
// (which columns join it), because a [snorql.Schema] knows a relation exists
// but not how it is stored:
//
//	l := sql.Loader{
//		Builder: sql.Builder{Dialect: sql.Postgres, Table: "articles"},
//		Links: map[sql.RelationRef]sql.Link{
//			{Schema: "article", Relation: "author"}: {
//				Kind: sql.BelongsTo, Table: "authors", LocalKey: "author_id", RelatedKey: "id",
//			},
//		},
//	}
//	rows, err := l.Find(ctx, db, schema, q) // maps keyed by column name
//
// Each related statement is built by [Builder.Parts] against the related
// schema, so its fields, filters and sorts are validated there, and its keys are
// bound like any other value. A relation without a [Link] fails with
// [ErrConfig].
package sql

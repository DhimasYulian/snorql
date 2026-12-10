package sql

import (
	"context"
	stdsql "database/sql"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/DhimasYulian/snorql"
)

// ErrLimit marks a populate that matched more rows than [Loader.MaxRows].
var ErrLimit = errors.New("snorql/sql: populate row limit exceeded")

// Default [Loader] limits.
const (
	// DefaultBatchSize is the number of keys bound into one IN (...) list.
	DefaultBatchSize = 500
	// DefaultMaxRows is the most rows one relation may load at one level.
	DefaultMaxRows = 1000
)

// Querier is the part of *sql.DB, *sql.Tx and *sql.Conn the loader needs.
type Querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*stdsql.Rows, error)
}

// RelationKind is how two tables are related.
type RelationKind int

// Supported relation kinds.
const (
	// BelongsTo: the owner row holds the key (articles.author_id -> authors.id).
	// Loaded as a single object, or nil.
	BelongsTo RelationKind = iota + 1
	// HasOne: the related row holds the key (profiles.author_id -> authors.id).
	// Loaded as a single object, or nil.
	HasOne
	// HasMany: the related rows hold the key (comments.article_id -> articles.id).
	// Loaded as an array, empty when there are none.
	HasMany
	// ManyToMany: a join table links both sides (article_tags). Loaded as an
	// array, empty when there are none.
	ManyToMany
)

func (k RelationKind) valid() bool { return k >= BelongsTo && k <= ManyToMany }

func (k RelationKind) many() bool { return k == HasMany || k == ManyToMany }

// RelationRef names a relation on a schema: the schema's name
// ([snorql.Schema.Name]) and the relation's name on it.
type RelationRef struct {
	Schema   string
	Relation string
}

// Link says how one declared relation is stored. A [snorql.Schema] knows that a
// relation exists, not which columns join it, so the application supplies this
// once, next to the schema. All names are column names (not Snorql field
// names); they are quoted, never interpolated raw.
//
//	BelongsTo:  LocalKey = "author_id" (on the owner),   RelatedKey = "id"
//	HasOne:     LocalKey = "id"        (on the owner),   RelatedKey = "author_id"
//	HasMany:    LocalKey = "id"        (on the owner),   RelatedKey = "article_id"
//	ManyToMany: LocalKey = "id", RelatedKey = "id",
//	            JoinTable = "article_tags",
//	            JoinLocalKey = "article_id", JoinRelatedKey = "tag_id"
type Link struct {
	Kind RelationKind
	// Table is the related table, optionally schema-qualified.
	Table string
	// LocalKey is the column on the owning (parent) row.
	LocalKey string
	// RelatedKey is the column on the related table it is matched against.
	RelatedKey string

	// JoinTable, JoinLocalKey and JoinRelatedKey describe the join table of a
	// [ManyToMany]: JoinLocalKey points at the owner, JoinRelatedKey at the
	// related row. They must be empty for every other kind.
	JoinTable      string
	JoinLocalKey   string
	JoinRelatedKey string
}

func (l Link) validate(ref RelationRef) error {
	bad := func(msg string) error {
		return fmt.Errorf("%w: link for %s.%s: %s", ErrConfig, ref.Schema, ref.Relation, msg)
	}
	if !l.Kind.valid() {
		return bad("unknown relation kind")
	}
	for _, f := range []struct{ name, v string }{{"Table", l.Table}, {"LocalKey", l.LocalKey}, {"RelatedKey", l.RelatedKey}} {
		if f.v == "" || strings.ContainsRune(f.v, 0) {
			return bad(f.name + " is required")
		}
	}
	join := []string{l.JoinTable, l.JoinLocalKey, l.JoinRelatedKey}
	if l.Kind == ManyToMany {
		if slices.Contains(join, "") {
			return bad("ManyToMany needs JoinTable, JoinLocalKey and JoinRelatedKey")
		}
		if slices.ContainsFunc(join, func(s string) bool { return strings.ContainsRune(s, 0) }) {
			return bad("join names must not contain NUL")
		}
	} else if slices.ContainsFunc(join, func(s string) bool { return s != "" }) {
		return bad("Join* fields are only for ManyToMany")
	}
	return nil
}

// Loader runs the extra statements populate needs and attaches the results to
// parent rows. It keeps the guarantees of [Builder]: every value is bound,
// every identifier quoted, and every field, filter and sort of a populated
// relation is checked against that relation's own schema. A relation without
// a registered [Link] fails with [ErrConfig] rather than being guessed.
//
// Populate costs one statement per relation per level (two for ManyToMany),
// however many parent rows there are, never one per row.
type Loader struct {
	// Builder supplies Dialect and Column. Its Table is only used by Find.
	Builder Builder

	// Links says how each relation is stored.
	Links map[RelationRef]Link

	// BatchSize is the most keys bound into one IN (...) list. Default
	// [DefaultBatchSize].
	BatchSize int

	// MaxRows is the most rows one relation may load at one level (and the most
	// join-table rows for a ManyToMany); more fails with [ErrLimit] instead of
	// filling memory. Default [DefaultMaxRows]. The root query of Find is
	// bounded by the query's own pagination, not by MaxRows.
	MaxRows int
}

func (l Loader) batchSize() int {
	if l.BatchSize > 0 {
		return l.BatchSize
	}
	return DefaultBatchSize
}

func (l Loader) maxRows() int {
	if l.MaxRows > 0 {
		return l.MaxRows
	}
	return DefaultMaxRows
}

// Find runs q against root on Builder.Table, then populates every relation q
// asks for. Rows are maps keyed by column name; each populated relation is
// stored under its relation name: an object (or nil) for BelongsTo and HasOne,
// an array (empty when there are none) for HasMany and ManyToMany.
//
// Key columns needed to join are fetched even when q's fields leave them out,
// and removed again before Find returns. Grouped queries cannot be populated.
func (l Loader) Find(ctx context.Context, db Querier, root *snorql.Schema, q *snorql.Query) ([]map[string]any, error) {
	b := l.Builder
	if err := b.check(); err != nil {
		return nil, err
	}
	if err := b.checkTable(); err != nil {
		return nil, err
	}
	b.IgnorePopulate = true

	p, err := b.Parts(root, q)
	if err != nil {
		return nil, err
	}

	pops := snorql.ResolvePopulates(root, q)
	if len(pops) > 0 {
		if len(p.GroupBy) > 0 {
			return nil, fmt.Errorf("%w: a grouped query cannot be populated", ErrInvalid)
		}
		if err := l.validate(root, pops, nil); err != nil {
			return nil, err
		}
	}

	var added []string
	if len(pops) > 0 {
		required := make([]string, 0, len(pops))
		for _, pop := range pops {
			required = append(required, l.Links[RelationRef{root.Name(), pop.Relation}].LocalKey)
		}
		p.Columns, added = b.withColumns(p.Columns, required)
	}

	rows, err := l.query(ctx, db, b.render(b.Table, p), p.Args, -1)
	if err != nil {
		return nil, err
	}

	if err := l.load(ctx, db, root, pops, rows); err != nil {
		return nil, err
	}
	strip(rows, added)

	return rows, nil
}

// Populate attaches the relations q asks for (populate=* expanded, hidden
// relations skipped) to rows, which were loaded from root's table. Use it
// when you run the root statement yourself, for example from [Builder.Select]
// with IgnorePopulate set.
//
// Every relation's LocalKey must be a column of rows: if q selects fields,
// include them, or use [Loader.Find], which adds them for you.
func (l Loader) Populate(ctx context.Context, db Querier, root *snorql.Schema, q *snorql.Query, rows []map[string]any) error {
	if err := l.Builder.check(); err != nil {
		return err
	}
	if root == nil {
		return fmt.Errorf("%w: schema must not be nil", ErrInvalid)
	}

	pops := snorql.ResolvePopulates(root, q)
	if len(pops) == 0 {
		return nil
	}
	if err := l.validate(root, pops, nil); err != nil {
		return err
	}

	return l.load(ctx, db, root, pops, rows)
}

// validate walks the whole populate tree before any statement runs, so unknown
// relations, depth violations and missing links fail even on empty tables.
func (l Loader) validate(target *snorql.Schema, pops []snorql.Populate, prefix []string) error {
	seen := make(map[string]bool, len(pops))
	for _, p := range pops {
		if seen[p.Relation] {
			return fmt.Errorf("%w: relation %q populated twice", ErrInvalid, p.Relation)
		}
		seen[p.Relation] = true

		rel, ok := target.Relation(p.Relation)
		if !ok {
			return fmt.Errorf("%w: unknown relation %q on %q", ErrInvalid, p.Relation, target.Name())
		}

		path := append(slices.Clone(prefix), p.Relation)
		if len(path) > rel.MaxDepth {
			return fmt.Errorf("%w: relation %q exceeds max depth %d", ErrInvalid, strings.Join(path, "."), rel.MaxDepth)
		}

		ref := RelationRef{target.Name(), p.Relation}
		link, ok := l.Links[ref]
		if !ok {
			return fmt.Errorf("%w: no Link registered for %s.%s", ErrConfig, ref.Schema, ref.Relation)
		}
		if err := link.validate(ref); err != nil {
			return err
		}

		if err := l.validate(rel.Target, p.Populates, path); err != nil {
			return err
		}
	}
	return nil
}

// load populates one level, then recurses into the loaded rows.
func (l Loader) load(ctx context.Context, db Querier, parent *snorql.Schema, pops []snorql.Populate, rows []map[string]any) error {
	if len(rows) == 0 {
		return nil
	}
	for i, r := range rows {
		if r == nil {
			return fmt.Errorf("%w: parent row %d is nil", ErrInvalid, i)
		}
	}

	for _, p := range pops {
		if err := l.loadOne(ctx, db, parent, p, rows); err != nil {
			return fmt.Errorf("populate %q: %w", p.Relation, err)
		}
	}
	return nil
}

func (l Loader) loadOne(ctx context.Context, db Querier, parent *snorql.Schema, p snorql.Populate, rows []map[string]any) error {
	rel, _ := parent.Relation(p.Relation)
	link := l.Links[RelationRef{parent.Name(), p.Relation}]

	// Index parent rows by their (normalised) local key.
	byKey := make(map[any][]int, len(rows))
	var keys []any
	for i, r := range rows {
		if _, clash := r[p.Relation]; clash {
			return fmt.Errorf("%w: parent row already has a column named %q", ErrConfig, p.Relation)
		}
		raw, ok := r[link.LocalKey]
		if !ok {
			return fmt.Errorf("%w: parent row has no column %q; select it or use Loader.Find", ErrInvalid, link.LocalKey)
		}
		k, err := normKey(raw)
		if err != nil {
			return err
		}
		if k == nil {
			continue
		}
		if _, seen := byKey[k]; !seen {
			keys = append(keys, raw)
		}
		byKey[k] = append(byKey[k], i)
	}

	ones := make([]map[string]any, len(rows))
	lists := make([][]map[string]any, len(rows))

	if len(keys) > 0 {
		children, joined, added, err := l.fetch(ctx, db, rel, link, p, keys)
		if err != nil {
			return err
		}
		// Join columns the client did not select are only needed until the rows
		// are stitched and their own nested relations are loaded.
		defer strip(children, added)

		// Nested populates run once on the loaded rows, before they are shared.
		if err := l.load(ctx, db, rel.Target, p.Populates, children); err != nil {
			return err
		}

		for _, c := range children {
			raw, ok := c[link.RelatedKey]
			if !ok {
				return fmt.Errorf("%w: related row has no column %q", ErrInvalid, link.RelatedKey)
			}
			ck, err := normKey(raw)
			if err != nil {
				return err
			}
			if ck == nil {
				continue
			}

			owners := []any{ck}
			if link.Kind == ManyToMany {
				owners = joined[ck]
			}
			for _, o := range owners {
				for _, i := range byKey[o] {
					if link.Kind.many() {
						lists[i] = append(lists[i], c)
					} else if ones[i] == nil {
						ones[i] = c
					}
				}
			}
		}
	}

	for i, r := range rows {
		switch {
		case link.Kind.many() && lists[i] == nil:
			r[p.Relation] = []map[string]any{}
		case link.Kind.many():
			r[p.Relation] = lists[i]
		case ones[i] == nil:
			r[p.Relation] = nil
		default:
			r[p.Relation] = ones[i]
		}
	}

	return nil
}

// fetch loads the related rows for keys. For a ManyToMany it also returns, for
// each related key, the owner keys it belongs to. added lists join columns that
// were fetched only for stitching and must be stripped afterwards.
func (l Loader) fetch(ctx context.Context, db Querier, rel snorql.RelationDef, link Link, p snorql.Populate, keys []any) (children []map[string]any, joined map[any][]any, added []string, err error) {
	b := l.Builder

	// The related schema validates fields, filters and sorts.
	parts, err := b.Parts(rel.Target, snorql.PopulateQuery(p))
	if err != nil {
		return nil, nil, nil, err
	}

	// Join columns the statement needs even if the client did not select them.
	required := []string{link.RelatedKey}
	for _, np := range p.Populates {
		required = append(required, l.Links[RelationRef{rel.Target.Name(), np.Relation}].LocalKey)
	}
	parts.Columns, added = b.withColumns(parts.Columns, required)

	target := keys
	if link.Kind == ManyToMany {
		pairs, err := l.selectIn(ctx, db, link.JoinTable,
			&Parts{Columns: []string{b.Dialect.Quote(link.JoinLocalKey), b.Dialect.Quote(link.JoinRelatedKey)}},
			b.Dialect.Quote(link.JoinLocalKey), keys, false)
		if err != nil {
			return nil, nil, nil, err
		}

		joined = make(map[any][]any)
		target = target[:0:0]
		seenTarget := make(map[any]bool)
		seenPair := make(map[[2]any]bool)
		for _, pr := range pairs {
			owner, err := normKey(pr[link.JoinLocalKey])
			if err != nil {
				return nil, nil, nil, err
			}
			rk, err := normKey(pr[link.JoinRelatedKey])
			if err != nil {
				return nil, nil, nil, err
			}
			if owner == nil || rk == nil || seenPair[[2]any{owner, rk}] {
				continue
			}
			seenPair[[2]any{owner, rk}] = true
			joined[rk] = append(joined[rk], owner)
			if !seenTarget[rk] {
				seenTarget[rk] = true
				target = append(target, pr[link.JoinRelatedKey])
			}
		}
		if len(target) == 0 {
			return nil, joined, added, nil
		}

		// Batches are queried one after another, so a global ORDER BY would only
		// hold inside each batch. Refuse rather than return a wrong order.
		if len(parts.OrderBy) > 0 && len(target) > l.batchSize() {
			return nil, nil, nil, fmt.Errorf("%w: a sorted ManyToMany needs %d keys but BatchSize is %d; raise Loader.BatchSize",
				ErrUnsupported, len(target), l.batchSize())
		}
	}

	children, err = l.selectIn(ctx, db, link.Table, parts, b.Dialect.Quote(link.RelatedKey), target, true)
	if err != nil {
		return nil, nil, nil, err
	}

	return children, joined, added, nil
}

// selectIn runs "SELECT p.Columns FROM table WHERE (p.Where) AND key IN (...)"
// in batches of keys, within the MaxRows budget.
func (l Loader) selectIn(ctx context.Context, db Querier, table string, p *Parts, key string, keys []any, ordered bool) ([]map[string]any, error) {
	b := l.Builder
	if table == "" || strings.ContainsRune(table, 0) {
		return nil, fmt.Errorf("%w: related table is required", ErrConfig)
	}

	var out []map[string]any
	size, maxRows := l.batchSize(), l.maxRows()

	for start := 0; start < len(keys); start += size {
		batch := keys[start:min(start+size, len(keys))]

		marks := make([]string, len(batch))
		for i := range batch {
			marks[i] = b.Dialect.placeholder(len(p.Args) + i + 1)
		}
		where := key + " IN (" + strings.Join(marks, ", ") + ")"
		if p.Where != "" {
			where = "(" + p.Where + ") AND " + where
		}

		sp := &Parts{Columns: p.Columns, Where: where}
		if ordered {
			sp.OrderBy = p.OrderBy
		}
		limit := maxRows - len(out) + 1
		sp.Limit = &limit

		args := append(slices.Clone(p.Args), batch...)
		got, err := l.query(ctx, db, b.render(table, sp), args, maxRows-len(out))
		if err != nil {
			return nil, err
		}
		out = append(out, got...)
	}

	return out, nil
}

// query runs one statement and scans every row into a map keyed by column
// name. limit < 0 means unbounded; more than limit rows fails with ErrLimit.
func (l Loader) query(ctx context.Context, db Querier, stmt string, args []any, limit int) ([]map[string]any, error) {
	rs, err := db.QueryContext(ctx, stmt, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rs.Close() }()

	cols, err := rs.Columns()
	if err != nil {
		return nil, err
	}

	var out []map[string]any
	for rs.Next() {
		if limit >= 0 && len(out) >= limit {
			return nil, fmt.Errorf("%w: more than %d rows", ErrLimit, limit)
		}

		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rs.Scan(ptrs...); err != nil {
			return nil, err
		}

		row := make(map[string]any, len(cols)+1)
		for i, c := range cols {
			if bs, ok := vals[i].([]byte); ok {
				row[c] = string(bs) // text columns arrive as []byte on some drivers
			} else {
				row[c] = vals[i]
			}
		}
		out = append(out, row)
	}

	return out, rs.Err()
}

// withColumns appends the required column names that cols does not already
// select and reports which were added. "*" already holds everything.
func (b Builder) withColumns(cols, required []string) (out, added []string) {
	if len(cols) == 1 && cols[0] == "*" {
		return cols, nil
	}

	out = slices.Clone(cols)
	for _, r := range required {
		if q := b.Dialect.Quote(r); !slices.Contains(out, q) {
			out = append(out, q)
			added = append(added, r)
		}
	}
	return out, added
}

func strip(rows []map[string]any, cols []string) {
	for _, r := range rows {
		for _, c := range cols {
			delete(r, c)
		}
	}
}

// normKey makes key values from different sources comparable: integers become
// int64 (uint64 only when too large), []byte becomes string, floats float64.
// A nil key (SQL NULL) matches nothing.
func normKey(v any) (any, error) {
	switch x := v.(type) {
	case nil:
		return nil, nil
	case []byte:
		return string(x), nil
	case int:
		return int64(x), nil
	case int8:
		return int64(x), nil
	case int16:
		return int64(x), nil
	case int32:
		return int64(x), nil
	case uint:
		return normUint(uint64(x)), nil
	case uint8:
		return int64(x), nil
	case uint16:
		return int64(x), nil
	case uint32:
		return int64(x), nil
	case uint64:
		return normUint(x), nil
	case float32:
		return float64(x), nil
	}
	if !reflect.TypeOf(v).Comparable() {
		return nil, fmt.Errorf("%w: key of type %T is not comparable", ErrInvalid, v)
	}
	return v, nil
}

func normUint(u uint64) any {
	if u <= 1<<63-1 {
		return int64(u)
	}
	return u
}

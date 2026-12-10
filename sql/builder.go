package sql

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/DhimasYulian/snorql"
)

// Errors returned by the builder.
var (
	// ErrUnsupported marks a query feature this package cannot express as a
	// single SQL statement (relation-path filters/sorts, populate).
	ErrUnsupported = errors.New("snorql/sql: unsupported")
	// ErrInvalid marks a query that does not match the schema or is
	// internally inconsistent (only possible for hand-built queries).
	ErrInvalid = errors.New("snorql/sql: invalid query")
	// ErrConfig marks a misconfigured Builder.
	ErrConfig = errors.New("snorql/sql: invalid builder configuration")
)

// escapeChar is the LIKE escape character; see snorql.EscapeLikeWith.
const escapeChar = '!'

// Builder translates validated Snorql queries to SQL. The zero value is not
// usable: set Dialect (and Table for Select and Count).
type Builder struct {
	// Dialect selects placeholders, quoting and case-insensitive matching.
	Dialect Dialect

	// Table is the (optionally schema-qualified) table to select from.
	Table string

	// Column maps a Snorql field name to a column name. Default: [SnakeCase].
	// The result is quoted, never interpolated raw.
	Column func(field string) string

	// IgnorePopulate skips populate/populate=* instead of failing with
	// [ErrUnsupported], for callers that load relations themselves, typically
	// with a [Loader].
	IgnorePopulate bool
}

// Parts are the individual clauses of a translated query, for callers that
// want to assemble their own statement (extra joins, CTEs, tenant filters).
type Parts struct {
	// Columns is the quoted select list; ["*"] when no fields were requested.
	Columns []string
	// Where is a boolean expression without the WHERE keyword; empty when the
	// query has no filters. It references Args.
	Where string
	// Args are the values bound by Where, in placeholder order.
	Args []any
	// GroupBy is the quoted GROUP BY list.
	GroupBy []string
	// OrderBy is the ORDER BY list, each entry like `"title" DESC`.
	OrderBy []string
	// Limit is the row limit to apply.
	Limit *int
	// Offset is the row offset to apply.
	Offset *int
}

// Statement is SQL text and its bound arguments.
type Statement struct {
	SQL  string
	Args []any
}

func (b Builder) column(field string) string {
	if b.Column != nil {
		return b.Column(field)
	}
	return SnakeCase(field)
}

func (b Builder) quoteColumn(field string) (string, error) {
	col := b.column(field)
	if col == "" || strings.ContainsRune(col, 0) {
		return "", fmt.Errorf("%w: column mapping for %q returned an unusable name", ErrConfig, field)
	}
	return b.Dialect.Quote(col), nil
}

func (b Builder) check() error {
	if !b.Dialect.valid() {
		return fmt.Errorf("%w: unknown dialect %d", ErrConfig, b.Dialect)
	}
	return nil
}

func (b Builder) checkTable() error {
	if b.Table == "" || strings.ContainsRune(b.Table, 0) {
		return fmt.Errorf("%w: Table is required", ErrConfig)
	}
	return nil
}

// Parts translates q against root into SQL clauses.
func (b Builder) Parts(root *snorql.Schema, q *snorql.Query) (*Parts, error) {
	if err := b.check(); err != nil {
		return nil, err
	}
	if root == nil {
		return nil, fmt.Errorf("%w: schema must not be nil", ErrInvalid)
	}
	if q == nil {
		q = &snorql.Query{}
	}

	if (len(q.Populates) > 0 || q.PopulateAll) && !b.IgnorePopulate {
		return nil, fmt.Errorf("%w: populate needs one statement per relation; use sql.Loader, or set IgnorePopulate and load relations yourself", ErrUnsupported)
	}

	w := &writer{b: b, root: root}
	p := &Parts{}

	var err error

	if q.Filters != nil {
		if p.Where, err = w.filter(q.Filters); err != nil {
			return nil, err
		}
		p.Args = w.args
	}

	if p.Columns, p.GroupBy, err = b.selectList(root, q); err != nil {
		return nil, err
	}

	if p.OrderBy, err = b.orderBy(root, q.Sort); err != nil {
		return nil, err
	}

	if q.Pagination.Limit != nil {
		limit := *q.Pagination.Limit
		p.Limit = &limit
	}
	if q.Pagination.Start != nil && *q.Pagination.Start > 0 {
		if p.Limit == nil {
			return nil, fmt.Errorf("%w: pagination start requires a limit", ErrInvalid)
		}
		start := *q.Pagination.Start
		p.Offset = &start
	}

	return p, nil
}

// Select builds a complete SELECT statement for q against Table.
func (b Builder) Select(root *snorql.Schema, q *snorql.Query) (*Statement, error) {
	if err := b.checkTable(); err != nil {
		return nil, err
	}
	p, err := b.Parts(root, q)
	if err != nil {
		return nil, err
	}

	return &Statement{SQL: b.render(b.Table, p), Args: p.Args}, nil
}

// render assembles a SELECT statement from already-translated clauses. Every
// identifier in p is already quoted; table is quoted here.
func (b Builder) render(table string, p *Parts) string {
	var sb strings.Builder
	sb.WriteString("SELECT ")
	sb.WriteString(strings.Join(p.Columns, ", "))
	sb.WriteString(" FROM ")
	sb.WriteString(b.Dialect.QuoteTable(table))

	if p.Where != "" {
		sb.WriteString(" WHERE ")
		sb.WriteString(p.Where)
	}
	if len(p.GroupBy) > 0 {
		sb.WriteString(" GROUP BY ")
		sb.WriteString(strings.Join(p.GroupBy, ", "))
	}
	if len(p.OrderBy) > 0 {
		sb.WriteString(" ORDER BY ")
		sb.WriteString(strings.Join(p.OrderBy, ", "))
	}
	if p.Limit != nil {
		sb.WriteString(" LIMIT ")
		sb.WriteString(strconv.Itoa(*p.Limit))
	}
	if p.Offset != nil {
		sb.WriteString(" OFFSET ")
		sb.WriteString(strconv.Itoa(*p.Offset))
	}

	return sb.String()
}

// Count builds a statement returning the exact number of rows (or groups,
// when the query groups) matching q's filters, ignoring pagination and
// ordering. Use it when you need a real total instead of the look-ahead row.
func (b Builder) Count(root *snorql.Schema, q *snorql.Query) (*Statement, error) {
	if err := b.checkTable(); err != nil {
		return nil, err
	}
	if q == nil {
		q = &snorql.Query{}
	}

	counting := *q
	counting.Sort = nil
	counting.Pagination = snorql.Pagination{}
	counting.Fields = nil
	counting.Aggregations = nil

	p, err := b.Parts(root, &counting)
	if err != nil {
		return nil, err
	}

	table := b.Dialect.QuoteTable(b.Table)
	where := ""
	if p.Where != "" {
		where = " WHERE " + p.Where
	}

	if len(p.GroupBy) > 0 {
		return &Statement{
			SQL:  "SELECT COUNT(*) FROM (SELECT 1 FROM " + table + where + " GROUP BY " + strings.Join(p.GroupBy, ", ") + ") AS " + b.Dialect.Quote("snorql_groups"),
			Args: p.Args,
		}, nil
	}

	return &Statement{SQL: "SELECT COUNT(*) FROM " + table + where, Args: p.Args}, nil
}

// selectList builds the SELECT and GROUP BY lists.
func (b Builder) selectList(root *snorql.Schema, q *snorql.Query) (cols, groupBy []string, err error) {
	grouping := len(q.GroupBy) > 0 || len(q.Aggregations) > 0

	for _, f := range q.Fields {
		if !root.Selectable(f) {
			return nil, nil, fmt.Errorf("%w: field %q is not selectable", ErrInvalid, f)
		}
	}

	if !grouping {
		if len(q.Fields) == 0 {
			return []string{"*"}, nil, nil
		}
		cols, err = b.quoteAll(q.Fields)
		return cols, nil, err
	}

	for _, g := range q.GroupBy {
		if !root.Groupable(g) {
			return nil, nil, fmt.Errorf("%w: field %q is not groupable", ErrInvalid, g)
		}
	}

	groupBy, err = b.quoteAll(q.GroupBy)
	if err != nil {
		return nil, nil, err
	}
	cols = append(cols, groupBy...)

	for _, a := range q.Aggregations {
		expr, err := b.aggregate(root, a)
		if err != nil {
			return nil, nil, err
		}
		cols = append(cols, expr)
	}

	return cols, groupBy, nil
}

func (b Builder) quoteAll(fields []string) ([]string, error) {
	out := make([]string, 0, len(fields))
	seen := make(map[string]bool, len(fields))
	for _, f := range fields {
		if seen[f] {
			continue
		}
		seen[f] = true
		c, err := b.quoteColumn(f)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}

func (b Builder) aggregate(root *snorql.Schema, a snorql.Aggregation) (string, error) {
	if a.Alias == "" {
		return "", fmt.Errorf("%w: aggregation alias is empty", ErrInvalid)
	}
	alias := b.Dialect.Quote(a.Alias)

	var fn string
	switch strings.ToLower(a.Func) {
	case "count":
		fn = "COUNT"
	case "sum":
		fn = "SUM"
	case "avg":
		fn = "AVG"
	default:
		return "", fmt.Errorf("%w: unknown aggregation function %q", ErrInvalid, a.Func)
	}

	target := "*"
	if a.Field != "" && a.Field != "*" {
		if !root.Aggregatable(a.Field) {
			return "", fmt.Errorf("%w: field %q is not aggregatable", ErrInvalid, a.Field)
		}
		var err error
		if target, err = b.quoteColumn(a.Field); err != nil {
			return "", err
		}
	} else if fn != "COUNT" {
		return "", fmt.Errorf("%w: %s requires a field", ErrInvalid, fn)
	}

	return fn + "(" + target + ") AS " + alias, nil
}

func (b Builder) orderBy(root *snorql.Schema, sorts []snorql.Sort) ([]string, error) {
	out := make([]string, 0, len(sorts))
	for _, s := range sorts {
		if len(s.Path) != 1 {
			return nil, fmt.Errorf("%w: sorting by relation path %q needs a JOIN", ErrUnsupported, strings.Join(s.Path, "."))
		}
		if !root.Sortable(s.Path[0]) {
			return nil, fmt.Errorf("%w: field %q is not sortable", ErrInvalid, s.Path[0])
		}
		col, err := b.quoteColumn(s.Path[0])
		if err != nil {
			return nil, err
		}
		dir := "ASC"
		if s.Direction == snorql.SortDesc {
			dir = "DESC"
		}
		out = append(out, col+" "+dir)
	}
	return out, nil
}

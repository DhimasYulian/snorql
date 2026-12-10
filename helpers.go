package snorql

import (
	"strings"

	"github.com/DhimasYulian/snorql/internal/build"
)

// EscapeLike escapes LIKE wildcard characters in a literal value so that user
// input is matched literally rather than interpreted as a pattern. It escapes
// the backslash, percent, and underscore characters using a backslash escape.
//
// Adapters must wrap the escaped value with the appropriate '%' placeholders
// for the pattern operators:
//
//	$contains:   "%" + EscapeLike(v) + "%"
//	$startsWith: EscapeLike(v) + "%"
//	$endsWith:   "%" + EscapeLike(v)
func EscapeLike(s string) string {
	var sb strings.Builder
	sb.Grow(len(s))
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\', '%', '_':
			sb.WriteByte('\\')
		}
		sb.WriteByte(s[i])
	}
	return sb.String()
}

// IsNullOperator reports whether the operator is $null, which maps to SQL's IS
// NULL. NULL operators carry no coerced values (Condition.Values is nil).
func IsNullOperator(op Operator) bool {
	return op == OpNull
}

// IsNotNullOperator reports whether the operator is $notNull, which maps to
// SQL's IS NOT NULL. NULL operators carry no coerced values
// (Condition.Values is nil).
func IsNotNullOperator(op Operator) bool {
	return op == OpNotNull
}

// EscapeLikeWith is like [EscapeLike] but uses esc as the escape character
// instead of a backslash, which sidesteps dialect differences in how a
// backslash inside an ESCAPE '...' literal is interpreted (MySQL treats it as
// an escape inside string literals). Pair it with `ESCAPE '<esc>'`.
func EscapeLikeWith(s string, esc byte) string {
	var sb strings.Builder
	sb.Grow(len(s))
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case esc, '%', '_':
			sb.WriteByte(esc)
		}
		sb.WriteByte(s[i])
	}
	return sb.String()
}

// ResolvePopulates returns the populate directives an adapter should apply.
// For an explicit populate it is q.Populates. For the wildcard populate=* it
// expands to one directive per relation of the schema, in name order,
// skipping relations declared with [Hidden].
func ResolvePopulates(root *Schema, q *Query) []Populate {
	if q == nil {
		return nil
	}
	if !q.PopulateAll {
		return q.Populates
	}
	if root == nil {
		return nil
	}

	var out []Populate
	for _, name := range root.RelationNames() {
		if rel, _ := root.Relation(name); !rel.HiddenFromWildcard {
			out = append(out, Populate{Relation: name})
		}
	}
	return out
}

// PopulateQuery returns the populate's own fields, filters and sorts as a standalone
// [Query] (without nested populates), so it can be handed to an adapter
// together with the related schema, for example to build a second SQL
// statement for a one-to-many relation.
func PopulateQuery(p Populate) *Query {
	return &Query{Filters: p.Filters, Fields: p.Fields, Sort: p.Sorts}
}

// ValidAlias reports whether s is a safe aggregation alias:
// [A-Za-z_][A-Za-z0-9_]{0,62}. [Parse] already rejects anything else; adapters
// call this to defend against hand-built queries that skipped it.
func ValidAlias(s string) bool { return build.ValidAlias(s) }

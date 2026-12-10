package sql

import (
	"fmt"
	"strings"

	"github.com/DhimasYulian/snorql"
)

// writer accumulates bound arguments while rendering the filter tree.
type writer struct {
	b    Builder
	root *snorql.Schema
	args []any
}

func (w *writer) bind(v any) string {
	w.args = append(w.args, v)
	return w.b.Dialect.placeholder(len(w.args))
}

func (w *writer) filter(f snorql.Filter) (string, error) {
	switch n := f.(type) {
	case snorql.Condition:
		return w.condition(n)

	case snorql.And:
		return w.group(" AND ", n.Filters)

	case snorql.Or:
		return w.group(" OR ", n.Filters)

	case snorql.Not:
		inner, err := w.filter(n.Filter)
		if err != nil {
			return "", err
		}
		return "NOT (" + inner + ")", nil

	default:
		return "", fmt.Errorf("%w: unsupported filter node %T", ErrInvalid, f)
	}
}

func (w *writer) group(sep string, filters []snorql.Filter) (string, error) {
	if len(filters) == 0 {
		return "", fmt.Errorf("%w: empty %s group", ErrInvalid, strings.TrimSpace(sep))
	}

	parts := make([]string, 0, len(filters))
	for _, f := range filters {
		s, err := w.filter(f)
		if err != nil {
			return "", err
		}
		parts = append(parts, s)
	}

	if len(parts) == 1 {
		return parts[0], nil
	}
	return "(" + strings.Join(parts, sep) + ")", nil
}

func (w *writer) condition(c snorql.Condition) (string, error) {
	if len(c.Path) != 1 {
		return "", fmt.Errorf("%w: filtering by relation path %q needs a JOIN", ErrUnsupported, strings.Join(c.Path, "."))
	}

	// Re-check against the schema: hand-built queries never went through Parse.
	def, ok := w.root.Filterable(c.Path[0])
	if !ok {
		return "", fmt.Errorf("%w: field %q is not filterable", ErrInvalid, c.Path[0])
	}
	if !def.Allows(c.Operator) {
		return "", fmt.Errorf("%w: operator %s is not allowed on %q", ErrInvalid, c.Operator, c.Path[0])
	}

	col, err := w.b.quoteColumn(c.Path[0])
	if err != nil {
		return "", err
	}

	switch c.Operator {
	case snorql.OpNull:
		return col + " IS NULL", nil
	case snorql.OpNotNull:
		return col + " IS NOT NULL", nil
	}

	vals, err := values(c, def.Type)
	if err != nil {
		return "", err
	}

	d := w.b.Dialect

	switch c.Operator {
	case snorql.OpEq:
		return col + " = " + w.bind(vals[0]), nil
	case snorql.OpNe:
		return col + " <> " + w.bind(vals[0]), nil
	case snorql.OpGt:
		return col + " > " + w.bind(vals[0]), nil
	case snorql.OpGte:
		return col + " >= " + w.bind(vals[0]), nil
	case snorql.OpLt:
		return col + " < " + w.bind(vals[0]), nil
	case snorql.OpLte:
		return col + " <= " + w.bind(vals[0]), nil

	case snorql.OpIn, snorql.OpNotIn:
		if len(vals) == 0 {
			return "", fmt.Errorf("%w: %s requires at least one value", ErrInvalid, c.Operator)
		}
		marks := make([]string, len(vals))
		for i, v := range vals {
			marks[i] = w.bind(v)
		}
		kw := " IN ("
		if c.Operator == snorql.OpNotIn {
			kw = " NOT IN ("
		}
		return col + kw + strings.Join(marks, ", ") + ")", nil

	case snorql.OpBetween:
		if len(vals) != 2 {
			return "", fmt.Errorf("%w: $between requires exactly 2 values", ErrInvalid)
		}
		lo := w.bind(vals[0])
		hi := w.bind(vals[1])
		return col + " BETWEEN " + lo + " AND " + hi, nil

	case snorql.OpContains, snorql.OpContainsi, snorql.OpStartsWith, snorql.OpStartsWithi, snorql.OpEndsWith, snorql.OpEndsWithi:
		s, ok := vals[0].(string)
		if !ok {
			return "", fmt.Errorf("%w: %s requires a string field", ErrInvalid, c.Operator)
		}
		esc := snorql.EscapeLikeWith(s, escapeChar)

		var pattern string
		switch c.Operator {
		case snorql.OpStartsWith, snorql.OpStartsWithi:
			pattern = esc + "%"
		case snorql.OpEndsWith, snorql.OpEndsWithi:
			pattern = "%" + esc
		default:
			pattern = "%" + esc + "%"
		}

		ph := w.bind(pattern)
		if isCaseInsensitive(c.Operator) {
			if d == Postgres {
				return col + " ILIKE " + ph + " ESCAPE '!'", nil
			}
			return "LOWER(" + col + ") LIKE LOWER(" + ph + ") ESCAPE '!'", nil
		}
		return col + " LIKE " + ph + " ESCAPE '!'", nil
	}

	return "", fmt.Errorf("%w: unsupported operator %q", ErrUnsupported, c.Operator)
}

// values returns the typed values of a condition: the coerced Values from
// snorql.Parse, or the raw strings coerced against the schema's field type for
// hand-built queries. Always at least one value for value operators.
func values(c snorql.Condition, t snorql.FieldType) ([]any, error) {
	if len(c.Values) > 0 {
		return c.Values, nil
	}

	if len(c.Value) == 0 {
		return nil, fmt.Errorf("%w: %s on %q has no value", ErrInvalid, c.Operator, strings.Join(c.Path, "."))
	}

	out := make([]any, len(c.Value))
	for i, raw := range c.Value {
		v, err := snorql.Coerce(t, raw)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
		}
		out[i] = v
	}
	return out, nil
}

// isCaseInsensitive reports whether a pattern operator ignores case.
func isCaseInsensitive(op snorql.Operator) bool {
	return op == snorql.OpContainsi || op == snorql.OpStartsWithi || op == snorql.OpEndsWithi
}

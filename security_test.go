package snorql

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func secSchema(t *testing.T) *Schema {
	t.Helper()
	s, err := NewSchema("a").
		Filterable("n", TypeNumber, OpEq, OpNull, OpNotNull).
		Filterable("id", TypeInt, OpEq, OpIn).
		Filterable("t", TypeString, OpEq, OpIn, OpContains).
		Filterable("flag", TypeBool, OpEq).
		Sortable("t").Selectable("t").Groupable("t").Aggregatable("n").
		MaxLimit(50).
		Build()
	require.NoError(t, err)
	return s
}

// Regression: aggregation aliases were passed unvalidated into raw SQL
// (`COUNT(*) AS <alias>`) by the GORM adapter and into $group keys by the
// Mongo adapter.
func TestAggregationAliasInjectionRejected(t *testing.T) {
	s := secSchema(t)

	for _, alias := range []string{
		"x FROM users --",
		"x; DROP TABLE users",
		`a"b`,
		"a'b",
		"a.b",
		"$where",
		"1abc",
		"a b",
		"a)--",
		strings.Repeat("a", 64),
		"é",
	} {
		_, err := Parse(url.Values{"agg[" + alias + "][func]": {"count"}}, s)
		require.ErrorIs(t, err, ErrInvalidAggregation, "alias %q", alias)
	}

	for _, alias := range []string{"total", "_x", "avgAge2", "A", strings.Repeat("a", 63)} {
		q, err := Parse(url.Values{"agg[" + alias + "][func]": {"count"}}, s)
		require.NoError(t, err, alias)
		require.Equal(t, alias, q.Aggregations[0].Alias)
	}
}

func TestNullFlagSemantics(t *testing.T) {
	s := secSchema(t)

	for _, tc := range []struct {
		key, val string
		want     Operator
	}{
		{"filters[n][$null]", "true", OpNull},
		{"filters[n][$null]", "false", OpNotNull},
		{"filters[n][$notNull]", "true", OpNotNull},
		{"filters[n][$notNull]", "false", OpNull},
	} {
		q, err := Parse(url.Values{tc.key: {tc.val}}, s)
		require.NoError(t, err)
		c := q.Filters.(Condition)
		require.Equal(t, tc.want, c.Operator, "%s=%s", tc.key, tc.val)
		require.Nil(t, c.Values)
	}

	_, err := Parse(url.Values{"filters[n][$null]": {"maybe"}}, s)
	require.ErrorIs(t, err, ErrInvalidValue)
}

func TestNonFiniteNumbersRejected(t *testing.T) {
	s := secSchema(t)
	for _, v := range []string{"NaN", "Inf", "-Inf", "+Inf", "Infinity", "1e999"} {
		_, err := Parse(url.Values{"filters[n][$eq]": {v}}, s)
		require.ErrorIs(t, err, ErrInvalidValue, v)
	}
}

func TestIntKeepsFullPrecision(t *testing.T) {
	s := secSchema(t)
	q, err := Parse(url.Values{"filters[id][$eq]": {"9007199254740993"}}, s)
	require.NoError(t, err)
	require.Equal(t, int64(9007199254740993), q.Filters.(Condition).Values[0])

	_, err = Parse(url.Values{"filters[id][$eq]": {"1.5"}}, s)
	require.ErrorIs(t, err, ErrInvalidValue)
}

func TestSchemaOperatorTypeMatrix(t *testing.T) {
	for _, tc := range []struct {
		name string
		typ  FieldType
		op   Operator
		ok   bool
	}{
		{"contains on string", TypeString, OpContains, true},
		{"contains on number", TypeNumber, OpContains, false},
		{"startsWith on int", TypeInt, OpStartsWith, false},
		{"containsi on date", TypeDate, OpContainsi, false},
		{"gt on bool", TypeBool, OpGt, false},
		{"in on bool", TypeBool, OpIn, false},
		{"eq on bool", TypeBool, OpEq, true},
		{"between on date", TypeDate, OpBetween, true},
		{"gt on string", TypeString, OpGt, true},
	} {
		_, err := NewSchema("x").Filterable("f", tc.typ, tc.op).Build()
		if tc.ok {
			require.NoError(t, err, tc.name)
		} else {
			require.ErrorIs(t, err, ErrOperatorTypeMismatch, tc.name)
		}
	}
}

// Regression: Filterable() returned a FieldDef sharing the schema's operator map.
func TestSchemaIsImmutable(t *testing.T) {
	b := NewSchema("x").Filterable("f", TypeString, OpEq)
	s, err := b.Build()
	require.NoError(t, err)

	d, _ := s.Filterable("f")
	ops := d.Operators()
	ops[0] = OpContains // mutate the returned slice

	d2, _ := s.Filterable("f")
	require.True(t, d2.Allows(OpEq))
	require.False(t, d2.Allows(OpContains))

	// Builder reuse after Build must not leak into the built schema.
	b.Filterable("g", TypeString, OpEq).Sortable("late")
	require.False(t, s.Sortable("late"))
	_, ok := s.Filterable("g")
	require.False(t, ok)

	rels := s.Relations()
	rels["evil"] = RelationDef{Name: "evil"}
	_, ok = s.Relation("evil")
	require.False(t, ok)
}

func TestParseNilSchemaDoesNotPanic(t *testing.T) {
	_, err := Parse(url.Values{}, nil)
	require.ErrorIs(t, err, ErrMissingSchema)
}

func TestDefaultLimitAndBounds(t *testing.T) {
	s := secSchema(t)

	q, err := Parse(url.Values{}, s)
	require.NoError(t, err)
	require.Equal(t, 50, *q.Pagination.Limit, "no limit requested => default (== MaxLimit)")

	custom, err := NewSchema("c").MaxLimit(50).DefaultLimit(10).Build()
	require.NoError(t, err)
	q, err = Parse(url.Values{}, custom)
	require.NoError(t, err)
	require.Equal(t, 10, *q.Pagination.Limit)
	require.Equal(t, 10, custom.DefaultLimit())

	_, err = NewSchema("c").MaxLimit(50).DefaultLimit(51).Build()
	require.ErrorIs(t, err, ErrInvalidDefaultLimit)
	_, err = NewSchema("c").DefaultLimit(-1).Build()
	require.ErrorIs(t, err, ErrInvalidDefaultLimit)

	for _, limit := range []string{"0", "51", "-1"} {
		_, err = Parse(url.Values{"pagination[limit]": {limit}}, s)
		require.Error(t, err, limit)
	}

	_, err = Parse(url.Values{"pagination[start]": {"1000001"}}, s)
	require.ErrorIs(t, err, ErrInvalidPagination)
	_, err = Parse(url.Values{"pagination[start]": {"1000000"}}, s)
	require.NoError(t, err)

	small, err := NewSchema("c").MaxStart(100).Build()
	require.NoError(t, err)
	_, err = Parse(url.Values{"pagination[start]": {"101"}}, small)
	require.ErrorIs(t, err, ErrInvalidPagination)
}

func TestGroupedQueriesMustBeConsistent(t *testing.T) {
	s, err := NewSchema("a").
		Sortable("t", "u").Selectable("t", "u").Groupable("t").Aggregatable("n").Build()
	require.NoError(t, err)

	_, err = Parse(url.Values{"groupBy[0]": {"t"}, "fields[0]": {"u"}}, s)
	require.ErrorIs(t, err, ErrInvalidAggregation)

	_, err = Parse(url.Values{"groupBy[0]": {"t"}, "sort[0]": {"u:asc"}}, s)
	require.ErrorIs(t, err, ErrInvalidAggregation)

	_, err = Parse(url.Values{"groupBy[0]": {"t"}, "sort[0]": {"t:asc"}, "fields[0]": {"t"}}, s)
	require.NoError(t, err)
}

func TestLimits(t *testing.T) {
	s := secSchema(t)

	t.Run("too many params", func(t *testing.T) {
		v := url.Values{}
		for i := 0; i < 600; i++ {
			v.Set(fmt.Sprintf("fields[%d]", i), "t")
		}
		_, err := Parse(v, s)
		require.ErrorIs(t, err, ErrLimitExceeded)
	})

	t.Run("key too long", func(t *testing.T) {
		_, err := Parse(url.Values{"filters[" + strings.Repeat("a", 600) + "][$eq]": {"x"}}, s)
		require.ErrorIs(t, err, ErrLimitExceeded)
	})

	t.Run("value too long", func(t *testing.T) {
		_, err := Parse(url.Values{"filters[t][$eq]": {strings.Repeat("a", 2000)}}, s)
		require.ErrorIs(t, err, ErrLimitExceeded)
	})

	t.Run("path too deep is rejected before recursion", func(t *testing.T) {
		key := "filters" + strings.Repeat("[$not]", 100) + "[t][$eq]"
		_, err := Parse(url.Values{key: {"x"}}, s)
		require.ErrorIs(t, err, ErrLimitExceeded)
	})

	t.Run("huge $in list", func(t *testing.T) {
		v := url.Values{}
		for i := 0; i < 101; i++ {
			v.Set(fmt.Sprintf("filters[t][$in][%d]", i), "x")
		}
		_, err := Parse(v, s)
		require.ErrorIs(t, err, ErrLimitExceeded)

		delete(v, "filters[t][$in][100]")
		_, err = Parse(v, s)
		require.NoError(t, err)
	})

	t.Run("custom limits", func(t *testing.T) {
		_, err := Parse(url.Values{"fields[0]": {"t"}, "fields[1]": {"t"}}, s, WithLimits(Limits{MaxParams: 1}))
		require.ErrorIs(t, err, ErrLimitExceeded)
	})
}

func TestStrictRejectsUnknownTopLevel(t *testing.T) {
	s := secSchema(t)

	_, err := Parse(url.Values{"filter[t][$eq]": {"x"}}, s)
	require.NoError(t, err, "lenient by default: other params may share the query string")

	_, err = Parse(url.Values{"filter[t][$eq]": {"x"}}, s, Strict())
	require.ErrorIs(t, err, ErrUnknownParameter)

	_, err = Parse(url.Values{"filters[t][$eq]": {"x"}}, s, Strict())
	require.NoError(t, err)
}

func TestAmbiguousInputRejected(t *testing.T) {
	s := secSchema(t)

	for name, v := range map[string]url.Values{
		"repeated scalar":         {"filters[t][$eq]": {"a", "b"}},
		"scalar + indexed":        {"filters[t][$eq]": {"a"}, "filters[t][$eq][0]": {"b"}},
		"$in without index":       {"filters[t][$in]": {"a"}},
		"$in mixed":               {"filters[t][$in]": {"a"}, "filters[t][$in][0]": {"b"}},
		"duplicate sort index":    {"sort[0]": {"t:asc", "t:desc"}},
		"negative index":          {"fields[-1]": {"t"}},
		"plus-signed index":       {"fields[+1]": {"t"}},
		"duplicate field index":   {"fields[0]": {"t", "t"}},
		"nested $in value":        {"filters[t][$in][0][x]": {"a"}},
		"missing scalar value":    {"filters[t][$eq][x]": {"a"}},
		"$in huge numeric index":  {"filters[t][$in][99999999999]": {"a"}},
		"empty $eq path (no val)": {"filters[t]": {"a"}},
	} {
		_, err := Parse(v, s)
		require.Error(t, err, name)
	}
}

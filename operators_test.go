package snorql

import (
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func caseInsensitiveSchema(t *testing.T) *Schema {
	t.Helper()
	s, err := NewSchema("article").
		Filterable("title", TypeString, OpStartsWithi, OpEndsWithi, OpStartsWith, OpEndsWith).
		Filterable("views", TypeInt, OpGt).
		Aggregatable("views").
		Groupable("title").
		Build()
	require.NoError(t, err)
	return s
}

func TestCaseInsensitivePrefixSuffixOperators(t *testing.T) {
	s := caseInsensitiveSchema(t)

	for _, tc := range []struct {
		key string
		op  Operator
	}{
		{"filters[title][$startsWithi]", OpStartsWithi},
		{"filters[title][$endsWithi]", OpEndsWithi},
	} {
		q, err := Parse(url.Values{tc.key: {"Go"}}, s)
		require.NoError(t, err, tc.key)
		c, ok := q.Filters.(Condition)
		require.True(t, ok)
		require.Equal(t, tc.op, c.Operator)
		require.Equal(t, []any{"Go"}, c.Values)
	}

	// Same operators are reachable from a JSON body.
	q, err := ParseBody(MediaTypeJSON, strings.NewReader(`{"filters":{"title":{"$startsWithi":"go"}}}`), s)
	require.NoError(t, err)
	require.Equal(t, OpStartsWithi, q.Filters.(Condition).Operator)
}

func TestCaseInsensitiveOperatorsMustBeDeclared(t *testing.T) {
	s, err := NewSchema("a").Filterable("title", TypeString, OpEq).Build()
	require.NoError(t, err)

	_, err = Parse(url.Values{"filters[title][$startsWithi]": {"x"}}, s)
	require.ErrorIs(t, err, ErrOperatorNotAllowed)
	_, err = Parse(url.Values{"filters[title][$endsWithi]": {"x"}}, s)
	require.ErrorIs(t, err, ErrOperatorNotAllowed)
}

func TestCaseInsensitiveOperatorsAreStringOnly(t *testing.T) {
	for _, ft := range []FieldType{TypeInt, TypeNumber, TypeBool, TypeDate} {
		for _, op := range []Operator{OpStartsWithi, OpEndsWithi} {
			_, err := NewSchema("a").Filterable("f", ft, op).Build()
			require.ErrorIs(t, err, ErrOperatorTypeMismatch, "%s on %s", op, ft)
		}
	}
}

func TestAggParameterReplacesAggregations(t *testing.T) {
	s := caseInsensitiveSchema(t)

	q, err := Parse(url.Values{
		"groupBy[0]":       {"title"},
		"agg[n][func]":     {"count"},
		"agg[total][func]": {"sum"}, "agg[total][field]": {"views"},
	}, s)
	require.NoError(t, err)
	require.Len(t, q.Aggregations, 2)

	// The old long name is gone: unknown in strict mode and in bodies.
	_, err = Parse(url.Values{"aggregations[n][func]": {"count"}}, s, Strict())
	require.ErrorIs(t, err, ErrUnknownParameter)
	_, err = ParseBody(MediaTypeJSON, strings.NewReader(`{"aggregations":{"n":{"func":"count"}}}`), s)
	require.ErrorIs(t, err, ErrUnknownParameter)

	q, err = ParseBody(MediaTypeJSON, strings.NewReader(`{"agg":{"n":{"func":"count"}}}`), s)
	require.NoError(t, err)
	require.Len(t, q.Aggregations, 1)
}

func TestWithCountIsGone(t *testing.T) {
	s := caseInsensitiveSchema(t)
	_, err := Parse(url.Values{"pagination[limit]": {"5"}, "pagination[withCount]": {"true"}}, s)
	require.ErrorIs(t, err, ErrInvalidPagination)

	q, err := Parse(url.Values{"pagination[limit]": {"5"}}, s)
	require.NoError(t, err)
	require.Equal(t, 5, *q.Pagination.Limit)
}

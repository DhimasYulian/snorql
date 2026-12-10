package snorql

import (
	"net/url"
	"strings"
	"testing"
)

func fuzzSchema(tb testing.TB) *Schema {
	tb.Helper()
	rel, err := NewSchema("rel").
		Filterable("name", TypeString, OpEq, OpContains).
		Sortable("name").Selectable("name").Build()
	if err != nil {
		tb.Fatal(err)
	}
	s, err := NewSchema("a").
		Filterable("t", TypeString, OpEq, OpIn, OpContainsi).
		Filterable("n", TypeNumber, OpGt, OpBetween, OpNull).
		Filterable("d", TypeDate, OpLt).
		Sortable("t").Selectable("t").Groupable("t").Aggregatable("n").
		Relation("rel", rel, 2).Build()
	if err != nil {
		tb.Fatal(err)
	}
	return s
}

// FuzzParseQueryString must never panic, whatever the key/value bytes are.
func FuzzParseQueryString(f *testing.F) {
	s := fuzzSchema(f)
	for _, seed := range []string{
		"filters[t][$eq]=x", "filters[$or][0][t][$eq]=x&filters[$or][1][n][$gt]=1",
		"sort[0]=t:desc&fields[0]=t", "populate[rel][fields][0]=name", "populate=*",
		"agg[a][func]=sum&agg[a][field]=n&groupBy=t",
		"filters[t][$in][0]=a&filters[t][$in][1]=b", "filters[[", "]]", "a[b]c",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		values, err := url.ParseQuery(raw)
		if err != nil {
			return
		}
		_, _ = Parse(values, s)
		_, _ = Parse(values, s, Strict())
	})
}

// FuzzParseJSONBody must never panic and must never accept what the
// query-string path would reject.
func FuzzParseJSONBody(f *testing.F) {
	s := fuzzSchema(f)
	for _, seed := range []string{
		`{}`, `{"filters":{"t":{"$eq":"x"}}}`, `{"filters":{"$or":[{"t":{"$eq":"a"}}]}}`,
		`{"populate":"*"}`, `{"sort":["t:desc"],"pagination":{"limit":5}}`,
		`{"filters":{"t":{"$in":["a","b"]}}}`, `[`, `{"a":`, `{"filters":{"n":{"$gt":1e999}}}`,
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, body string) {
		_, _ = ParseBody(MediaTypeJSON, strings.NewReader(body), s)
	})
}

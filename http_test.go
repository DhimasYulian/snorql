package snorql

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func httpSchema(t *testing.T) *Schema {
	t.Helper()
	author, err := NewSchema("author").
		Filterable("name", TypeString, OpEq, OpContainsi).
		Sortable("name").Selectable("name", "email").Build()
	require.NoError(t, err)

	s, err := NewSchema("article").
		Filterable("title", TypeString, OpEq, OpContainsi, OpIn).
		Filterable("views", TypeInt, OpGt, OpBetween).
		Filterable("status", TypeString, OpEq, OpIn).
		Filterable("deletedAt", TypeDate, OpNull, OpNotNull).
		Sortable("title", "createdAt", "status").
		Selectable("title", "status", "body").
		Groupable("status").Aggregatable("views").
		Relation("author", author, 3).
		MaxLimit(100).Build()
	require.NoError(t, err)
	return s
}

func newQueryReq(method, ct, body string) *http.Request {
	r := httptest.NewRequest(method, "/articles", strings.NewReader(body))
	if ct != "" {
		r.Header.Set("Content-Type", ct)
	}
	return r
}

const fullJSON = `{
  "filters": {
    "title": {"$containsi": "go"},
    "views": {"$between": [10, 500]},
    "$or": [
      {"status": {"$eq": "draft"}},
      {"status": {"$in": ["a", "b"]}}
    ],
    "$not": {"deletedAt": {"$null": true}}
  },
  "fields": ["title", "status"],
  "sort": ["createdAt:desc", "title"],
  "pagination": {"start": 20, "limit": 25},
  "populate": {"author": {"fields": ["name"], "sort": ["name:asc"], "filters": {"name": {"$eq": "Alice"}}}}
}`

var fullForm = url.Values{
	"filters[title][$containsi]":           {"go"},
	"filters[views][$between][0]":          {"10"},
	"filters[views][$between][1]":          {"500"},
	"filters[$or][0][status][$eq]":         {"draft"},
	"filters[$or][1][status][$in][0]":      {"a"},
	"filters[$or][1][status][$in][1]":      {"b"},
	"filters[$not][deletedAt][$null]":      {"true"},
	"fields[0]":                            {"title"},
	"fields[1]":                            {"status"},
	"sort[0]":                              {"createdAt:desc"},
	"sort[1]":                              {"title"},
	"pagination[start]":                    {"20"},
	"pagination[limit]":                    {"25"},
	"populate[author][fields][0]":          {"name"},
	"populate[author][sort][0]":            {"name:asc"},
	"populate[author][filters][name][$eq]": {"Alice"},
}

// The JSON body is just another spelling of the bracket syntax: it must
// produce exactly the same Query.
func TestJSONBodyEqualsQueryString(t *testing.T) {
	s := httpSchema(t)

	want, err := Parse(fullForm, s)
	require.NoError(t, err)

	got, err := ParseBody(MediaTypeJSON, strings.NewReader(fullJSON), s)
	require.NoError(t, err)
	require.Equal(t, want, got)

	viaForm, err := ParseBody(MediaTypeForm, strings.NewReader(fullForm.Encode()), s)
	require.NoError(t, err)
	require.Equal(t, want, viaForm)
}

func TestParseRequestMethods(t *testing.T) {
	s := httpSchema(t)

	t.Run("GET reads the URL", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodGet, "/articles?filters[title][$eq]=x&utm_source=a", http.NoBody)
		q, err := ParseRequest(r, s)
		require.NoError(t, err)
		require.Equal(t, "title", q.Filters.(Condition).Path[0])
	})

	t.Run("QUERY reads the body and ignores the URL", func(t *testing.T) {
		r := httptest.NewRequest(MethodQuery, "/articles?filters[title][$eq]=ignored", strings.NewReader(`{"filters":{"status":{"$eq":"x"}}}`))
		r.Header.Set("Content-Type", "application/json; charset=utf-8")
		q, err := ParseRequest(r, s)
		require.NoError(t, err)
		require.Equal(t, "status", q.Filters.(Condition).Path[0])
	})

	t.Run("POST reads the body", func(t *testing.T) {
		_, err := ParseRequest(newQueryReq(http.MethodPost, MediaTypeJSON, `{}`), s)
		require.NoError(t, err)
	})

	t.Run("other methods", func(t *testing.T) {
		_, err := ParseRequest(newQueryReq(http.MethodDelete, MediaTypeJSON, `{}`), s)
		require.ErrorIs(t, err, ErrUnsupportedMethod)
		require.Equal(t, http.StatusMethodNotAllowed, HTTPStatus(http.MethodDelete, err))
	})

	t.Run("empty QUERY body", func(t *testing.T) {
		r := httptest.NewRequest(MethodQuery, "/articles", http.NoBody)
		r.Header.Set("Content-Type", MediaTypeJSON)
		_, err := ParseRequest(r, s)
		require.ErrorIs(t, err, ErrInvalidBody)
	})
}

func TestParseBodyMediaTypes(t *testing.T) {
	s := httpSchema(t)

	for name, tc := range map[string]struct {
		ct   string
		want error
	}{
		"missing":        {"", ErrInvalidBody},
		"malformed":      {"application/", ErrInvalidBody},
		"unsupported":    {"text/plain", ErrUnsupportedMediaType},
		"xml":            {"application/xml", ErrUnsupportedMediaType},
		"+json variants": {"application/vnd.api+json", ErrUnsupportedMediaType},
		"bad charset":    {"application/json; charset=latin1", ErrUnsupportedMediaType},
	} {
		_, err := ParseBody(tc.ct, strings.NewReader(`{}`), s)
		require.ErrorIs(t, err, tc.want, name)
	}

	// Case-insensitive media type, utf-8 charset accepted.
	_, err := ParseBody("Application/JSON; Charset=UTF-8", strings.NewReader(`{}`), s)
	require.NoError(t, err)
}

func TestParseBodyJSONRejections(t *testing.T) {
	s := httpSchema(t)

	for name, body := range map[string]string{
		"empty":                ``,
		"not an object":        `[]`,
		"scalar":               `"x"`,
		"truncated":            `{"filters":`,
		"trailing data":        `{} {}`,
		"trailing garbage":     `{}x`,
		"duplicate key":        `{"fields":["title"],"fields":["status"]}`,
		"nested duplicate":     `{"filters":{"title":{"$eq":"a","$eq":"b"}}}`,
		"unknown top-level":    `{"filter":{}}`,
		"null value":           `{"filters":{"title":{"$eq":null}}}`,
		"empty key":            `{"filters":{"":{"$eq":"a"}}}`,
		"invalid utf-8":        "{\"filters\":{\"title\":{\"$eq\":\"\xff\"}}}",
		"lone surrogate":       `{"filters":{"title":{"$eq":"\ud800"}}}`,
		"unknown field":        `{"filters":{"nope":{"$eq":"a"}}}`,
		"operator not allowed": `{"filters":{"title":{"$gt":"a"}}}`,
		"bad value type":       `{"filters":{"views":{"$gt":"abc"}}}`,
		"float for int":        `{"filters":{"views":{"$gt":1.5}}}`,
		"object as scalar":     `{"filters":{"title":{"$eq":{"x":1}}}}`,
	} {
		_, err := ParseBody(MediaTypeJSON, strings.NewReader(body), s)
		require.Error(t, err, name)
	}
}

func TestParseBodyJSONLimits(t *testing.T) {
	s := httpSchema(t)

	t.Run("body size", func(t *testing.T) {
		big := `{"fields":["` + strings.Repeat("a", 300<<10) + `"]}`
		_, err := ParseBody(MediaTypeJSON, strings.NewReader(big), s)
		require.ErrorIs(t, err, ErrBodyTooLarge)
		require.Equal(t, http.StatusRequestEntityTooLarge, HTTPStatus(MethodQuery, err))

		_, err = ParseBody(MediaTypeJSON, strings.NewReader(big), s, WithLimits(Limits{MaxBodyBytes: 1 << 20, MaxValueLength: 1 << 20}))
		require.Error(t, err) // size ok now; "aaaa…" is not a selectable field
		require.NotErrorIs(t, err, ErrBodyTooLarge)
	})

	t.Run("nesting depth", func(t *testing.T) {
		deep := `{"filters":` + strings.Repeat(`{"$not":`, 200) + `{"title":{"$eq":"x"}}` + strings.Repeat(`}`, 200) + `}`
		_, err := ParseBody(MediaTypeJSON, strings.NewReader(deep), s)
		require.ErrorIs(t, err, ErrLimitExceeded)
	})

	t.Run("array nesting depth", func(t *testing.T) {
		deep := `{"fields":` + strings.Repeat(`[`, 200) + strings.Repeat(`]`, 200) + `}`
		_, err := ParseBody(MediaTypeJSON, strings.NewReader(deep), s)
		require.ErrorIs(t, err, ErrLimitExceeded)
	})

	t.Run("many values", func(t *testing.T) {
		var sb strings.Builder
		sb.WriteString(`{"fields":[`)
		for i := 0; i < 600; i++ {
			if i > 0 {
				sb.WriteByte(',')
			}
			sb.WriteString(`"title"`)
		}
		sb.WriteString(`]}`)
		_, err := ParseBody(MediaTypeJSON, strings.NewReader(sb.String()), s)
		require.ErrorIs(t, err, ErrLimitExceeded)
	})

	t.Run("huge $in", func(t *testing.T) {
		var sb strings.Builder
		sb.WriteString(`{"filters":{"status":{"$in":[`)
		for i := 0; i < 150; i++ {
			if i > 0 {
				sb.WriteByte(',')
			}
			sb.WriteString(`"x"`)
		}
		sb.WriteString(`]}}}`)
		_, err := ParseBody(MediaTypeJSON, strings.NewReader(sb.String()), s)
		require.ErrorIs(t, err, ErrLimitExceeded)
	})
}

func TestParseBodyJSONValuesKeepExactText(t *testing.T) {
	s := httpSchema(t)

	// Integers beyond 2^53 survive because numbers are kept as literal text.
	q, err := ParseBody(MediaTypeJSON, strings.NewReader(`{"filters":{"views":{"$gt":9007199254740993}}}`), s)
	require.NoError(t, err)
	require.Equal(t, int64(9007199254740993), q.Filters.(Condition).Values[0])

	// Booleans and wildcard populate.
	q, err = ParseBody(MediaTypeJSON, strings.NewReader(`{"populate":"*","pagination":{"limit":5}}`), s)
	require.NoError(t, err)
	require.True(t, q.PopulateAll)
}

func TestParseBodyFormIsStrict(t *testing.T) {
	s := httpSchema(t)
	_, err := ParseBody(MediaTypeForm, strings.NewReader("filter[title][$eq]=x"), s)
	require.ErrorIs(t, err, ErrUnknownParameter)

	_, err = ParseBody(MediaTypeForm, strings.NewReader(""), s)
	require.NoError(t, err, "an empty form body is an empty query")

	_, err = ParseBody(MediaTypeForm, strings.NewReader("a=%zz"), s)
	require.ErrorIs(t, err, ErrInvalidBody)
}

func TestHTTPStatus(t *testing.T) {
	s := httpSchema(t)

	_, validation := ParseBody(MediaTypeJSON, strings.NewReader(`{"filters":{"nope":{"$eq":"a"}}}`), s)
	require.Equal(t, http.StatusUnprocessableEntity, HTTPStatus(MethodQuery, validation))
	require.Equal(t, http.StatusBadRequest, HTTPStatus(http.MethodGet, validation))

	_, syntax := ParseBody(MediaTypeJSON, strings.NewReader(`{`), s)
	require.Equal(t, http.StatusBadRequest, HTTPStatus(MethodQuery, syntax))

	_, media := ParseBody("text/csv", strings.NewReader(`{}`), s)
	require.Equal(t, http.StatusUnsupportedMediaType, HTTPStatus(MethodQuery, media))

	_, noCT := ParseBody("", strings.NewReader(`{}`), s)
	require.Equal(t, http.StatusBadRequest, HTTPStatus(MethodQuery, noCT))

	require.Equal(t, http.StatusOK, HTTPStatus(http.MethodGet, nil))
	require.Equal(t, http.StatusInternalServerError, HTTPStatus(http.MethodGet, errors.New("db down")))
	require.Equal(t, "application/json, application/x-www-form-urlencoded", AcceptQuery)
}

func TestResolvePopulatesAndEscape(t *testing.T) {
	hiddenT, err := NewSchema("t").Build()
	require.NoError(t, err)
	s, err := NewSchema("a").
		Relation("zeta", hiddenT, 1).
		Relation("alpha", hiddenT, 1).
		Relation("secret", hiddenT, 1, Hidden()).
		Build()
	require.NoError(t, err)

	q, err := Parse(url.Values{"populate": {"*"}}, s)
	require.NoError(t, err)
	got := ResolvePopulates(s, q)
	require.Len(t, got, 2)
	require.Equal(t, "alpha", got[0].Relation)
	require.Equal(t, "zeta", got[1].Relation)

	require.Equal(t, "50!%!_!!", EscapeLikeWith("50%_!", '!'))
	require.Equal(t, `50\%\_\\`, EscapeLike(`50%_\`))
}

func TestJSONKeyOrderDoesNotMatter(t *testing.T) {
	s := httpSchema(t)

	a := `{"sort":["title"],"filters":{"views":{"$gt":1},"title":{"$eq":"x"}},"fields":["title"]}`
	b := `{"fields":["title"],"filters":{"title":{"$eq":"x"},"views":{"$gt":1}},"sort":["title"]}`

	qa, err := ParseBody(MediaTypeJSON, strings.NewReader(a), s)
	require.NoError(t, err)
	qb, err := ParseBody(MediaTypeJSON, strings.NewReader(b), s)
	require.NoError(t, err)
	require.Equal(t, qa, qb, "equivalent bodies must yield equal queries (stable cache keys)")
}

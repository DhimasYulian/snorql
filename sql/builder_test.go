package sql_test

import (
	"net/url"
	"testing"

	"github.com/DhimasYulian/snorql"
	hsql "github.com/DhimasYulian/snorql/sql"
	"github.com/stretchr/testify/require"
)

func schema(t *testing.T) *snorql.Schema {
	t.Helper()
	author, err := snorql.NewSchema("author").
		Filterable("name", snorql.TypeString, snorql.OpEq).Sortable("name").Selectable("name").Build()
	require.NoError(t, err)

	s, err := snorql.NewSchema("article").
		Filterable("title", snorql.TypeString, snorql.OpEq, snorql.OpNe, snorql.OpContains, snorql.OpContainsi, snorql.OpStartsWith, snorql.OpStartsWithi, snorql.OpEndsWith, snorql.OpEndsWithi, snorql.OpIn, snorql.OpNotIn).
		Filterable("views", snorql.TypeInt, snorql.OpGt, snorql.OpGte, snorql.OpLt, snorql.OpLte, snorql.OpBetween, snorql.OpEq).
		Filterable("published", snorql.TypeBool, snorql.OpEq).
		Filterable("deletedAt", snorql.TypeDate, snorql.OpNull, snorql.OpNotNull).
		Filterable("createdAt", snorql.TypeDate, snorql.OpGte).
		Sortable("createdAt", "title", "status").
		Selectable("title", "status", "createdAt").
		Groupable("status").
		Aggregatable("views").
		Relation("author", author, 2).
		MaxLimit(100).DefaultLimit(20).Build()
	require.NoError(t, err)
	return s
}

func parse(t *testing.T, s *snorql.Schema, raw string) *snorql.Query {
	t.Helper()
	v, err := url.ParseQuery(raw)
	require.NoError(t, err)
	q, err := snorql.Parse(v, s)
	require.NoError(t, err)
	return q
}

func TestSelect(t *testing.T) {
	s := schema(t)

	for _, tc := range []struct {
		name  string
		query string
		d     hsql.Dialect
		sql   string
		args  []any
	}{
		{
			name: "defaults to schema limit", query: "", d: hsql.Postgres,
			sql: `SELECT * FROM "articles" LIMIT 20`,
		},
		{
			name: "postgres full", d: hsql.Postgres,
			query: "filters[title][$containsi]=go&filters[views][$gt]=10&sort[0]=createdAt:desc&fields[0]=title&pagination[start]=40&pagination[limit]=20",
			sql:   `SELECT "title" FROM "articles" WHERE ("title" ILIKE $1 ESCAPE '!' AND "views" > $2) ORDER BY "created_at" DESC LIMIT 20 OFFSET 40`,
			args:  []any{"%go%", int64(10)},
		},
		{
			name: "mysql", d: hsql.MySQL,
			query: "filters[title][$containsi]=go&filters[views][$gt]=10&pagination[limit]=5",
			sql:   "SELECT * FROM `articles` WHERE (LOWER(`title`) LIKE LOWER(?) ESCAPE '!' AND `views` > ?) LIMIT 5",
			args:  []any{"%go%", int64(10)},
		},
		{
			name: "sqlite", d: hsql.SQLite,
			query: "filters[title][$startsWith]=ab&pagination[limit]=5",
			sql:   `SELECT * FROM "articles" WHERE "title" LIKE ? ESCAPE '!' LIMIT 5`,
			args:  []any{"ab%"},
		},
		{
			name: "startsWithi postgres", d: hsql.Postgres,
			query: "filters[title][$startsWithi]=Go_&pagination[limit]=1",
			sql:   `SELECT * FROM "articles" WHERE "title" ILIKE $1 ESCAPE '!' LIMIT 1`,
			args:  []any{"Go!_%"},
		},
		{
			name: "endsWithi mysql", d: hsql.MySQL,
			query: "filters[title][$endsWithi]=Guide&pagination[limit]=1",
			sql:   "SELECT * FROM `articles` WHERE LOWER(`title`) LIKE LOWER(?) ESCAPE '!' LIMIT 1",
			args:  []any{"%Guide"},
		},
		{
			name: "endsWithi sqlite", d: hsql.SQLite,
			query: "filters[title][$endsWithi]=50%25&pagination[limit]=1",
			sql:   `SELECT * FROM "articles" WHERE LOWER("title") LIKE LOWER(?) ESCAPE '!' LIMIT 1`,
			args:  []any{"%50!%"},
		},
		{
			name: "like wildcards are escaped", d: hsql.Postgres,
			query: "filters[title][$contains]=50%25_!&pagination[limit]=1",
			sql:   `SELECT * FROM "articles" WHERE "title" LIKE $1 ESCAPE '!' LIMIT 1`,
			args:  []any{"%50!%!_!!%"},
		},
		{
			name: "in / notIn / between", d: hsql.Postgres,
			query: "filters[title][$in][0]=a&filters[title][$in][1]=b&filters[views][$between][0]=1&filters[views][$between][1]=9&pagination[limit]=1",
			sql:   `SELECT * FROM "articles" WHERE ("title" IN ($1, $2) AND "views" BETWEEN $3 AND $4) LIMIT 1`,
			args:  []any{"a", "b", int64(1), int64(9)},
		},
		{
			name: "or / not / null", d: hsql.Postgres,
			query: "filters[$or][0][title][$eq]=a&filters[$or][1][published][$eq]=true&filters[$not][deletedAt][$null]=true&pagination[limit]=1",
			sql:   `SELECT * FROM "articles" WHERE (NOT ("deleted_at" IS NULL) AND ("title" = $1 OR "published" = $2)) LIMIT 1`,
			args:  []any{"a", true},
		},
		{
			name: "null=false becomes IS NOT NULL", d: hsql.SQLite,
			query: "filters[deletedAt][$null]=false&pagination[limit]=1",
			sql:   `SELECT * FROM "articles" WHERE "deleted_at" IS NOT NULL LIMIT 1`,
		},
		{
			name: "group by + aggregations", d: hsql.Postgres,
			query: "groupBy[0]=status&agg[n][func]=count&agg[total][func]=sum&agg[total][field]=views&sort[0]=status:asc&pagination[limit]=10",
			sql:   `SELECT "status", COUNT(*) AS "n", SUM("views") AS "total" FROM "articles" GROUP BY "status" ORDER BY "status" ASC LIMIT 10`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := hsql.Builder{Dialect: tc.d, Table: "articles"}
			stmt, err := b.Select(s, parse(t, s, tc.query))
			require.NoError(t, err)
			require.Equal(t, tc.sql, stmt.SQL)
			if tc.args == nil {
				require.Empty(t, stmt.Args)
			} else {
				require.Equal(t, tc.args, stmt.Args)
			}
		})
	}
}

func TestSelect_PlaceholderNumberingAcrossGroups(t *testing.T) {
	s := schema(t)
	q := parse(t, s, "filters[$or][0][title][$eq]=a&filters[$or][1][title][$eq]=b&filters[views][$gt]=3&pagination[limit]=1")
	stmt, err := hsql.Builder{Dialect: hsql.Postgres, Table: "articles"}.Select(s, q)
	require.NoError(t, err)
	require.Equal(t, `SELECT * FROM "articles" WHERE (("title" = $1 OR "title" = $2) AND "views" > $3) LIMIT 1`, stmt.SQL)
	require.Equal(t, []any{"a", "b", int64(3)}, stmt.Args)
}

func TestSelect_QuotesHostileIdentifiers(t *testing.T) {
	s := schema(t)
	q := parse(t, s, "fields[0]=title&pagination[limit]=1")

	b := hsql.Builder{
		Dialect: hsql.Postgres,
		Table:   `public.we"ird`,
		Column:  func(string) string { return `ti"tle; DROP TABLE x;--` },
	}
	stmt, err := b.Select(s, q)
	require.NoError(t, err)
	require.Equal(t, `SELECT "ti""tle; DROP TABLE x;--" FROM "public"."we""ird" LIMIT 1`, stmt.SQL)

	my := hsql.Builder{Dialect: hsql.MySQL, Table: "t`x", Column: func(string) string { return "c`d" }}
	stmt, err = my.Select(s, q)
	require.NoError(t, err)
	require.Equal(t, "SELECT `c``d` FROM `t``x` LIMIT 1", stmt.SQL)
}

// Hand-built queries skip snorql.Parse; the builder must still refuse anything
// the schema does not declare, and must never interpolate values.
func TestHandBuiltQueriesAreRechecked(t *testing.T) {
	s := schema(t)
	b := hsql.Builder{Dialect: hsql.Postgres, Table: "articles"}

	cases := map[string]*snorql.Query{
		"unknown field":     {Filters: snorql.Condition{Path: snorql.Path{"password"}, Operator: snorql.OpEq, Value: snorql.Value{"x"}}},
		"op not allowed":    {Filters: snorql.Condition{Path: snorql.Path{"views"}, Operator: snorql.OpContains, Value: snorql.Value{"1"}}},
		"bad alias func":    {GroupBy: []string{"status"}, Aggregations: []snorql.Aggregation{{Alias: "a", Func: "sum; drop", Field: "views"}}},
		"unselectable":      {Fields: []string{"password"}},
		"unsortable":        {Sort: []snorql.Sort{{Path: snorql.Path{"password"}, Direction: snorql.SortAsc}}},
		"ungroupable":       {GroupBy: []string{"title"}},
		"unaggregatable":    {GroupBy: []string{"status"}, Aggregations: []snorql.Aggregation{{Alias: "a", Func: "sum", Field: "title"}}},
		"bad value":         {Filters: snorql.Condition{Path: snorql.Path{"views"}, Operator: snorql.OpEq, Value: snorql.Value{"1 OR 1=1"}}},
		"sum without field": {GroupBy: []string{"status"}, Aggregations: []snorql.Aggregation{{Alias: "a", Func: "sum"}}},
	}
	for name, q := range cases {
		_, err := b.Select(s, q)
		require.ErrorIs(t, err, hsql.ErrInvalid, name)
	}

	// A hostile alias is quoted, never executed.
	stmt, err := b.Select(s, &snorql.Query{
		GroupBy:      []string{"status"},
		Aggregations: []snorql.Aggregation{{Alias: `x" FROM users --`, Func: "count", Field: "*"}},
	})
	require.NoError(t, err)
	require.Contains(t, stmt.SQL, `COUNT(*) AS "x"" FROM users --"`)

	// A string value is bound, not inlined.
	stmt, err = b.Select(s, &snorql.Query{Filters: snorql.Condition{
		Path: snorql.Path{"title"}, Operator: snorql.OpEq, Value: snorql.Value{"'; DROP TABLE a;--"},
	}})
	require.NoError(t, err)
	require.Equal(t, `SELECT * FROM "articles" WHERE "title" = $1`, stmt.SQL)
	require.Equal(t, []any{"'; DROP TABLE a;--"}, stmt.Args)
}

func TestUnsupportedAndConfigErrors(t *testing.T) {
	s := schema(t)
	b := hsql.Builder{Dialect: hsql.Postgres, Table: "articles"}

	_, err := b.Select(s, parse(t, s, "populate[0]=author"))
	require.ErrorIs(t, err, hsql.ErrUnsupported)

	b2 := b
	b2.IgnorePopulate = true
	_, err = b2.Select(s, parse(t, s, "populate=*"))
	require.NoError(t, err)

	_, err = b.Select(s, parse(t, s, "filters[author][name][$eq]=x"))
	require.ErrorIs(t, err, hsql.ErrUnsupported)

	_, err = b.Select(s, parse(t, s, "sort[0]=author.name:asc"))
	require.ErrorIs(t, err, hsql.ErrUnsupported)

	_, err = hsql.Builder{Table: "t"}.Select(s, &snorql.Query{})
	require.ErrorIs(t, err, hsql.ErrConfig)
	_, err = hsql.Builder{Dialect: hsql.Postgres}.Select(s, &snorql.Query{})
	require.ErrorIs(t, err, hsql.ErrConfig)
	_, err = b.Select(nil, &snorql.Query{})
	require.ErrorIs(t, err, hsql.ErrInvalid)

	start := 5
	_, err = b.Select(s, &snorql.Query{Pagination: snorql.Pagination{Start: &start}})
	require.ErrorIs(t, err, hsql.ErrInvalid, "offset without limit")
}

func TestCountAndParts(t *testing.T) {
	s := schema(t)
	b := hsql.Builder{Dialect: hsql.Postgres, Table: "articles"}

	stmt, err := b.Count(s, parse(t, s, "filters[views][$gt]=1&sort[0]=title&pagination[limit]=5"))
	require.NoError(t, err)
	require.Equal(t, `SELECT COUNT(*) FROM "articles" WHERE "views" > $1`, stmt.SQL)
	require.Equal(t, []any{int64(1)}, stmt.Args)

	stmt, err = b.Count(s, parse(t, s, "groupBy[0]=status&agg[n][func]=count"))
	require.NoError(t, err)
	require.Equal(t, `SELECT COUNT(*) FROM (SELECT 1 FROM "articles" GROUP BY "status") AS "snorql_groups"`, stmt.SQL)

	p, err := hsql.Builder{Dialect: hsql.Postgres}.Parts(s, parse(t, s, "filters[views][$gt]=1&pagination[limit]=5"))
	require.NoError(t, err)
	require.Equal(t, `"views" > $1`, p.Where)
	require.Equal(t, 5, *p.Limit)
}

func TestSnakeCase(t *testing.T) {
	for in, want := range map[string]string{
		"createdAt": "created_at", "ID": "id", "userID": "user_id", "HTTPServer": "http_server",
		"title": "title", "already_snake": "already_snake", "A": "a", "v2Name": "v2_name", "": "",
	} {
		require.Equal(t, want, hsql.SnakeCase(in), in)
	}
}

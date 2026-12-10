package sql_test

import (
	"context"
	stdsql "database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/DhimasYulian/snorql"
	sq "github.com/DhimasYulian/snorql/sql"
	"github.com/stretchr/testify/require"
)

// ---- a scripted database/sql driver --------------------------------------

type call struct {
	SQL  string
	Args []any
}

type result struct {
	cols []string
	rows [][]driver.Value
}

type script struct {
	calls []call
	reply func(c call) result
}

type fakeDriver struct{ s *script }

func (d fakeDriver) Open(string) (driver.Conn, error) { return &fakeConn{d.s}, nil }

type fakeConn struct{ s *script }

func (c *fakeConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("unused") }
func (c *fakeConn) Close() error                        { return nil }
func (c *fakeConn) Begin() (driver.Tx, error)           { return nil, errors.New("unused") }

func (c *fakeConn) QueryContext(_ context.Context, q string, args []driver.NamedValue) (driver.Rows, error) {
	cl := call{SQL: q}
	for _, a := range args {
		cl.Args = append(cl.Args, a.Value)
	}
	c.s.calls = append(c.s.calls, cl)
	r := c.s.reply(cl)
	return &fakeRows{r: r}, nil
}

type fakeRows struct {
	r result
	i int
}

func (f *fakeRows) Columns() []string { return f.r.cols }
func (f *fakeRows) Close() error      { return nil }
func (f *fakeRows) Next(dest []driver.Value) error {
	if f.i >= len(f.r.rows) {
		return io.EOF
	}
	copy(dest, f.r.rows[f.i])
	f.i++
	return nil
}

var driverSeq atomic.Int64

func newDB(t *testing.T, reply func(call) result) (*stdsql.DB, *script) {
	t.Helper()
	s := &script{reply: reply}
	name := fmt.Sprintf("fake%d", driverSeq.Add(1))
	stdsql.Register(name, fakeDriver{s})
	db, err := stdsql.Open(name, "")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	return db, s
}

// ---- schemas and links -----------------------------------------------------

func loaderSchema(t *testing.T) *snorql.Schema {
	t.Helper()
	profile, err := snorql.NewSchema("profile").Selectable("bio").Build()
	require.NoError(t, err)

	author, err := snorql.NewSchema("author").
		Filterable("name", snorql.TypeString, snorql.OpEq, snorql.OpContainsi).
		Sortable("name").Selectable("name", "country").
		Relation("profile", profile, 3).Build()
	require.NoError(t, err)

	comment, err := snorql.NewSchema("comment").
		Filterable("approved", snorql.TypeBool, snorql.OpEq).
		Sortable("createdAt").Selectable("body", "createdAt").Build()
	require.NoError(t, err)

	tag, err := snorql.NewSchema("tag").
		Filterable("label", snorql.TypeString, snorql.OpEq, snorql.OpIn).
		Sortable("label").Selectable("label").Build()
	require.NoError(t, err)

	audit, err := snorql.NewSchema("audit").Selectable("note").Build()
	require.NoError(t, err)

	s, err := snorql.NewSchema("article").
		Selectable("title").Sortable("title").Groupable("title").
		Filterable("title", snorql.TypeString, snorql.OpEq).
		Relation("author", author, 2).
		Relation("comments", comment, 2).
		Relation("tags", tag, 2).
		Relation("audit", audit, 1, snorql.Hidden()).
		MaxLimit(100).DefaultLimit(20).Build()
	require.NoError(t, err)
	return s
}

func links() map[sq.RelationRef]sq.Link {
	return map[sq.RelationRef]sq.Link{
		{Schema: "article", Relation: "author"}:   {Kind: sq.BelongsTo, Table: "authors", LocalKey: "author_id", RelatedKey: "id"},
		{Schema: "article", Relation: "comments"}: {Kind: sq.HasMany, Table: "comments", LocalKey: "id", RelatedKey: "article_id"},
		{Schema: "article", Relation: "tags"}: {
			Kind: sq.ManyToMany, Table: "tags", LocalKey: "id", RelatedKey: "id",
			JoinTable: "article_tags", JoinLocalKey: "article_id", JoinRelatedKey: "tag_id",
		},
		{Schema: "article", Relation: "audit"}:  {Kind: sq.HasMany, Table: "audits", LocalKey: "id", RelatedKey: "article_id"},
		{Schema: "author", Relation: "profile"}: {Kind: sq.HasOne, Table: "profiles", LocalKey: "id", RelatedKey: "author_id"},
	}
}

func loader(d sq.Dialect) sq.Loader {
	return sq.Loader{Builder: sq.Builder{Dialect: d, Table: "articles"}, Links: links()}
}

func v(vals ...driver.Value) []driver.Value { return vals }

func articles() []map[string]any {
	return []map[string]any{
		{"id": int64(1), "author_id": int64(10)},
		{"id": int64(2), "author_id": int64(10)},
		{"id": int64(3), "author_id": nil},
	}
}

// ---- tests -----------------------------------------------------------------

func TestPopulate_BelongsToAndHasMany(t *testing.T) {
	s := loaderSchema(t)
	db, sc := newDB(t, func(c call) result {
		switch {
		case strings.Contains(c.SQL, `FROM "authors"`):
			return result{[]string{"id", "name"}, [][]driver.Value{v(int64(10), "Alice")}}
		case strings.Contains(c.SQL, `FROM "comments"`):
			return result{[]string{"id", "article_id", "body"}, [][]driver.Value{
				v(int64(100), int64(1), "first"), v(int64(101), int64(1), "second"), v(int64(102), int64(2), []byte("third")),
			}}
		}
		t.Fatalf("unexpected statement %s", c.SQL)
		return result{}
	})

	rows := articles()
	q := parse(t, s, "populate[0]=author&populate[1]=comments")
	require.NoError(t, loader(sq.Postgres).Populate(context.Background(), db, s, q, rows))

	// One statement per relation, however many parents: the distinct, non-NULL keys are bound.
	require.Equal(t, []call{
		{`SELECT * FROM "authors" WHERE "id" IN ($1) LIMIT 1001`, []any{int64(10)}},
		{`SELECT * FROM "comments" WHERE "article_id" IN ($1, $2, $3) LIMIT 1001`, []any{int64(1), int64(2), int64(3)}},
	}, sc.calls)

	require.Equal(t, "Alice", rows[0]["author"].(map[string]any)["name"])
	require.Equal(t, rows[0]["author"], rows[1]["author"])
	require.Nil(t, rows[2]["author"])
	require.Contains(t, rows[2], "author", "an absent to-one is present and nil")

	c0 := rows[0]["comments"].([]map[string]any)
	require.Len(t, c0, 2)
	require.Equal(t, "first", c0[0]["body"])
	require.Equal(t, "second", c0[1]["body"])
	require.Equal(t, "third", rows[1]["comments"].([]map[string]any)[0]["body"], "[]byte text becomes string")
	require.Equal(t, []map[string]any{}, rows[2]["comments"], "an empty to-many is an empty array, not nil")
}

func TestPopulate_RelationFieldsFilterSortAndStrip(t *testing.T) {
	s := loaderSchema(t)
	db, sc := newDB(t, func(c call) result {
		return result{[]string{"body", "article_id"}, [][]driver.Value{v("b", int64(1))}}
	})

	rows := articles()
	q := parse(t, s, "populate[comments][fields][0]=body&populate[comments][filters][approved][$eq]=true&populate[comments][sort][0]=createdAt:desc")
	require.NoError(t, loader(sq.Postgres).Populate(context.Background(), db, s, q, rows))

	// The related schema validates fields, filter and sort; the join column is
	// fetched although the client did not select it, and its value is bound after the filter's.
	require.Equal(t, []call{{
		`SELECT "body", "article_id" FROM "comments" WHERE ("approved" = $1) AND "article_id" IN ($2, $3, $4) ORDER BY "created_at" DESC LIMIT 1001`,
		[]any{true, int64(1), int64(2), int64(3)},
	}}, sc.calls)

	// ...and removed again.
	require.Equal(t, []map[string]any{{"body": "b"}}, rows[0]["comments"])
}

func TestPopulate_ManyToMany(t *testing.T) {
	s := loaderSchema(t)
	db, sc := newDB(t, func(c call) result {
		if strings.Contains(c.SQL, "article_tags") {
			return result{[]string{"article_id", "tag_id"}, [][]driver.Value{
				v(int64(1), int64(100)), v(int64(1), int64(101)), v(int64(2), int64(100)), v(int64(1), int64(100)), // duplicate pair
			}}
		}
		return result{[]string{"id", "label"}, [][]driver.Value{v(int64(100), "go"), v(int64(101), "sql")}}
	})

	rows := articles()[:2]
	q := parse(t, s, "populate[tags][sort][0]=label:asc")
	require.NoError(t, loader(sq.MySQL).Populate(context.Background(), db, s, q, rows))

	require.Equal(t, []call{
		{"SELECT `article_id`, `tag_id` FROM `article_tags` WHERE `article_id` IN (?, ?) LIMIT 1001", []any{int64(1), int64(2)}},
		{"SELECT * FROM `tags` WHERE `id` IN (?, ?) ORDER BY `label` ASC LIMIT 1001", []any{int64(100), int64(101)}},
	}, sc.calls)

	labels := func(r map[string]any) (out []string) {
		for _, t := range r["tags"].([]map[string]any) {
			out = append(out, t["label"].(string))
		}
		return
	}
	require.Equal(t, []string{"go", "sql"}, labels(rows[0]), "result order is kept, duplicate join rows collapse")
	require.Equal(t, []string{"go"}, labels(rows[1]))
}

func TestPopulate_NestedAndFieldRestrictedParents(t *testing.T) {
	s := loaderSchema(t)
	db, sc := newDB(t, func(c call) result {
		if strings.Contains(c.SQL, `FROM "profiles"`) {
			return result{[]string{"bio", "author_id"}, [][]driver.Value{v("hi", int64(10))}}
		}
		return result{[]string{"name", "id"}, [][]driver.Value{v("Alice", int64(10))}}
	})

	rows := articles()
	q := parse(t, s, "populate[author][fields][0]=name&populate[author][populate][profile][fields][0]=bio")
	require.NoError(t, loader(sq.Postgres).Populate(context.Background(), db, s, q, rows))

	require.Equal(t, []call{
		{`SELECT "name", "id" FROM "authors" WHERE "id" IN ($1) LIMIT 1001`, []any{int64(10)}},
		{`SELECT "bio", "author_id" FROM "profiles" WHERE "author_id" IN ($1) LIMIT 1001`, []any{int64(10)}},
	}, sc.calls, "the author is fetched with the key its own nested relation needs")

	// Join columns fetched only for stitching are gone, nested relation is attached.
	require.Equal(t, map[string]any{"name": "Alice", "profile": map[string]any{"bio": "hi"}}, rows[0]["author"])
}

func TestPopulate_WildcardSkipsHidden(t *testing.T) {
	s := loaderSchema(t)
	db, sc := newDB(t, func(call) result { return result{} })

	q := parse(t, s, "populate=*")
	require.NoError(t, loader(sq.SQLite).Populate(context.Background(), db, s, q, articles()))

	var tables []string
	for _, c := range sc.calls {
		tables = append(tables, c.SQL[strings.Index(c.SQL, "FROM"):strings.Index(c.SQL, " WHERE")])
	}
	require.NotContains(t, strings.Join(tables, " "), "audits")
	require.Contains(t, strings.Join(tables, " "), `"authors"`)
}

func TestPopulate_BatchesAndLimits(t *testing.T) {
	s := loaderSchema(t)
	// Fresh rows per subtest: Populate writes the relation into them.
	many := func() []map[string]any {
		rows := make([]map[string]any, 5)
		for i := range rows {
			rows[i] = map[string]any{"id": int64(i + 1), "author_id": int64(1)}
		}
		return rows
	}
	q := parse(t, s, "populate[0]=comments")

	t.Run("keys are batched", func(t *testing.T) {
		db, sc := newDB(t, func(call) result { return result{} })
		l := loader(sq.Postgres)
		l.BatchSize = 2
		require.NoError(t, l.Populate(context.Background(), db, s, q, many()))
		require.Len(t, sc.calls, 3)
		require.Equal(t, `SELECT * FROM "comments" WHERE "article_id" IN ($1, $2) LIMIT 1001`, sc.calls[0].SQL)
		require.Equal(t, `SELECT * FROM "comments" WHERE "article_id" IN ($1) LIMIT 1001`, sc.calls[2].SQL)
	})

	t.Run("MaxRows fails instead of filling memory", func(t *testing.T) {
		db, sc := newDB(t, func(call) result {
			return result{[]string{"article_id"}, [][]driver.Value{v(int64(1)), v(int64(1)), v(int64(2))}}
		})
		l := loader(sq.Postgres)
		l.MaxRows = 2
		err := l.Populate(context.Background(), db, s, q, many())
		require.ErrorIs(t, err, sq.ErrLimit)
		require.Contains(t, sc.calls[0].SQL, "LIMIT 3", "the database is asked for one row past the limit")
	})

	t.Run("sorted many-to-many across batches is refused, not misordered", func(t *testing.T) {
		db, _ := newDB(t, func(c call) result {
			if strings.Contains(c.SQL, "article_tags") {
				return result{[]string{"article_id", "tag_id"}, [][]driver.Value{
					v(int64(1), int64(1)), v(int64(1), int64(2)), v(int64(1), int64(3)),
				}}
			}
			return result{}
		})
		l := loader(sq.Postgres)
		l.BatchSize = 2
		err := l.Populate(context.Background(), db, s, parse(t, s, "populate[tags][sort][0]=label:asc"), many())
		require.ErrorIs(t, err, sq.ErrUnsupported)
	})
}

func TestPopulate_FailsClosed(t *testing.T) {
	s := loaderSchema(t)
	db, sc := newDB(t, func(call) result { return result{} })
	ctx := context.Background()

	t.Run("relation without a link", func(t *testing.T) {
		l := loader(sq.Postgres)
		delete(l.Links, sq.RelationRef{Schema: "article", Relation: "author"})
		err := l.Populate(ctx, db, s, parse(t, s, "populate[0]=author"), articles())
		require.ErrorIs(t, err, sq.ErrConfig)
	})

	t.Run("invalid link", func(t *testing.T) {
		for name, link := range map[string]sq.Link{
			"no kind":          {Table: "t", LocalKey: "a", RelatedKey: "b"},
			"no table":         {Kind: sq.HasMany, LocalKey: "a", RelatedKey: "b"},
			"m2m no join":      {Kind: sq.ManyToMany, Table: "t", LocalKey: "a", RelatedKey: "b"},
			"join on has-many": {Kind: sq.HasMany, Table: "t", LocalKey: "a", RelatedKey: "b", JoinTable: "j"},
		} {
			l := loader(sq.Postgres)
			l.Links[sq.RelationRef{Schema: "article", Relation: "comments"}] = link
			err := l.Populate(ctx, db, s, parse(t, s, "populate[0]=comments"), articles())
			require.ErrorIs(t, err, sq.ErrConfig, name)
		}
	})

	t.Run("hand-built queries are re-checked against the related schema", func(t *testing.T) {
		for name, p := range map[string]snorql.Populate{
			"unknown relation":   {Relation: "password"},
			"unselectable field": {Relation: "comments", Fields: []string{"secret"}},
			"unfilterable field": {Relation: "comments", Filters: snorql.Condition{Path: snorql.Path{"body"}, Operator: snorql.OpEq, Value: snorql.Value{"x"}}},
			"unsortable field":   {Relation: "comments", Sorts: []snorql.Sort{{Path: snorql.Path{"body"}, Direction: snorql.SortAsc}}},
			"too deep":           {Relation: "comments", Populates: []snorql.Populate{{Relation: "x"}}},
			"duplicate":          {Relation: "author"},
		} {
			pops := []snorql.Populate{p}
			if name == "duplicate" {
				pops = append(pops, p)
			}
			err := loader(sq.Postgres).Populate(ctx, db, s, &snorql.Query{Populates: pops}, articles())
			require.ErrorIs(t, err, sq.ErrInvalid, name)
		}
	})

	t.Run("nothing runs when the tree is invalid", func(t *testing.T) {
		before := len(sc.calls)
		_ = loader(sq.Postgres).Populate(ctx, db, s, &snorql.Query{Populates: []snorql.Populate{{Relation: "author"}, {Relation: "nope"}}}, articles())
		require.Len(t, sc.calls, before)
	})

	t.Run("parent rows must carry the key", func(t *testing.T) {
		err := loader(sq.Postgres).Populate(ctx, db, s, parse(t, s, "populate[0]=comments"), []map[string]any{{"title": "x"}})
		require.ErrorIs(t, err, sq.ErrInvalid)
	})

	t.Run("a column named like the relation is not overwritten", func(t *testing.T) {
		err := loader(sq.Postgres).Populate(ctx, db, s, parse(t, s, "populate[0]=comments"), []map[string]any{{"id": int64(1), "comments": "text"}})
		require.ErrorIs(t, err, sq.ErrConfig)
	})

	t.Run("incomparable keys are rejected", func(t *testing.T) {
		err := loader(sq.Postgres).Populate(ctx, db, s, parse(t, s, "populate[0]=comments"), []map[string]any{{"id": []int{1}}})
		require.ErrorIs(t, err, sq.ErrInvalid)
	})
}

func TestPopulate_QuotesLinkIdentifiers(t *testing.T) {
	s := loaderSchema(t)
	db, sc := newDB(t, func(call) result { return result{} })

	l := loader(sq.Postgres)
	l.Links[sq.RelationRef{Schema: "article", Relation: "comments"}] = sq.Link{
		Kind: sq.HasMany, Table: `pub.c"x`, LocalKey: "id", RelatedKey: `a"; DROP TABLE x;--`,
	}
	require.NoError(t, l.Populate(context.Background(), db, s, parse(t, s, "populate[0]=comments"), articles()))
	require.Equal(t, `SELECT * FROM "pub"."c""x" WHERE "a""; DROP TABLE x;--" IN ($1, $2, $3) LIMIT 1001`, sc.calls[0].SQL)
}

func TestFind(t *testing.T) {
	s := loaderSchema(t)
	db, sc := newDB(t, func(c call) result {
		if strings.Contains(c.SQL, `FROM "articles"`) {
			return result{[]string{"title", "author_id"}, [][]driver.Value{v("A", int64(10)), v("B", int64(10))}}
		}
		return result{[]string{"id", "name"}, [][]driver.Value{v(int64(10), "Alice")}}
	})

	q := parse(t, s, "fields[0]=title&populate[0]=author")
	rows, err := loader(sq.Postgres).Find(context.Background(), db, s, q)
	require.NoError(t, err)

	require.Equal(t, []call{
		{`SELECT "title", "author_id" FROM "articles" LIMIT 20`, nil},
		{`SELECT * FROM "authors" WHERE "id" IN ($1) LIMIT 1001`, []any{int64(10)}},
	}, sc.calls, "the key is selected although fields left it out")

	require.Len(t, rows, 2)
	require.NotContains(t, rows[0], "author_id", "and it is not leaked")
	require.Equal(t, "Alice", rows[1]["author"].(map[string]any)["name"])
}

func TestFind_Refusals(t *testing.T) {
	s := loaderSchema(t)
	db, sc := newDB(t, func(call) result { return result{} })

	// Grouped queries have no rows to attach to.
	_, err := loader(sq.Postgres).Find(context.Background(), db, s, &snorql.Query{
		GroupBy: []string{"title"}, Populates: []snorql.Populate{{Relation: "author"}},
	})
	require.ErrorIs(t, err, sq.ErrInvalid)

	// Config errors surface before the root statement runs.
	l := loader(sq.Postgres)
	l.Links = nil
	_, err = l.Find(context.Background(), db, s, &snorql.Query{Populates: []snorql.Populate{{Relation: "author"}}})
	require.ErrorIs(t, err, sq.ErrConfig)
	require.Empty(t, sc.calls)

	// Table is required for Find.
	l = loader(sq.Postgres)
	l.Builder.Table = ""
	_, err = l.Find(context.Background(), db, s, &snorql.Query{})
	require.ErrorIs(t, err, sq.ErrConfig)
}

// *sql.DB, *sql.Tx and *sql.Conn all satisfy Querier.
var (
	_ sq.Querier = (*stdsql.DB)(nil)
	_ sq.Querier = (*stdsql.Tx)(nil)
	_ sq.Querier = (*stdsql.Conn)(nil)
)

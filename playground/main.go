//go:build js && wasm

// Command playground exposes the real Snorql engine to the docs website via
// WebAssembly: window.snorqlRun(mode, input, schemaJSON) -> JSON string.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"syscall/js"

	"github.com/DhimasYulian/snorql"
	hsql "github.com/DhimasYulian/snorql/sql"
)

const (
	maxSchemaBytes = 20 << 10
	maxRelDepth    = 4
)

// schemaSpec is the JSON shape visitors edit. It maps 1:1 onto the Go builder.
type schemaSpec struct {
	Name         string               `json:"name"`
	MaxLimit     int                  `json:"maxLimit"`
	DefaultLimit int                  `json:"defaultLimit"`
	Fields       map[string]fieldSpec `json:"fields"`
	Relations    map[string]relSpec   `json:"relations"`
}

type fieldSpec struct {
	Type      string   `json:"type"`
	Filter    []string `json:"filter"`
	Sort      bool     `json:"sort"`
	Select    bool     `json:"select"`
	Group     bool     `json:"group"`
	Aggregate bool     `json:"aggregate"`
}

type relSpec struct {
	Depth  int  `json:"depth"`
	Hidden bool `json:"hidden"`
	schemaSpec
}

func keys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func parseSpec(text string) (*schemaSpec, error) {
	if len(text) > maxSchemaBytes {
		return nil, fmt.Errorf("schema is larger than %d bytes", maxSchemaBytes)
	}
	dec := json.NewDecoder(strings.NewReader(text))
	dec.DisallowUnknownFields()
	var s schemaSpec
	if err := dec.Decode(&s); err != nil {
		var se *json.SyntaxError
		if errors.As(err, &se) {
			return nil, fmt.Errorf("invalid JSON near character %d: %v", se.Offset, err)
		}
		return nil, fmt.Errorf("invalid schema: %v", err)
	}
	if dec.More() {
		return nil, errors.New("invalid schema: unexpected data after the object")
	}
	return &s, nil
}

func buildSchema(name string, s *schemaSpec, depth int) (*snorql.Schema, error) {
	if depth > maxRelDepth {
		return nil, fmt.Errorf("relations are nested more than %d levels", maxRelDepth)
	}
	b := snorql.NewSchema(name)
	var sortable, selectable, groupable, aggregatable []string
	for _, f := range keys(s.Fields) {
		d := s.Fields[f]
		if len(d.Filter) > 0 {
			ops := make([]snorql.Operator, len(d.Filter))
			for i, o := range d.Filter {
				ops[i] = snorql.Operator(o)
			}
			b.Filterable(f, snorql.FieldType(d.Type), ops...)
		}
		if d.Sort {
			sortable = append(sortable, f)
		}
		if d.Select {
			selectable = append(selectable, f)
		}
		if d.Group {
			groupable = append(groupable, f)
		}
		if d.Aggregate {
			aggregatable = append(aggregatable, f)
		}
	}
	b.Sortable(sortable...).Selectable(selectable...).Groupable(groupable...).Aggregatable(aggregatable...)
	for _, r := range keys(s.Relations) {
		rel := s.Relations[r]
		target, err := buildSchema(r, &rel.schemaSpec, depth+1)
		if err != nil {
			return nil, fmt.Errorf("relation %q: %w", r, err)
		}
		var opts []snorql.RelationOption
		if rel.Hidden {
			opts = append(opts, snorql.Hidden())
		}
		b.Relation(r, target, max(rel.Depth, 1), opts...)
	}
	if s.MaxLimit > 0 {
		b.MaxLimit(s.MaxLimit)
	}
	if s.DefaultLimit > 0 {
		b.DefaultLimit(s.DefaultLimit)
	}
	return b.Build()
}

// goCode renders the Go builder calls equivalent to the JSON schema.
func goCode(name string, s *schemaSpec, sb *strings.Builder) {
	for _, r := range keys(s.Relations) {
		rel := s.Relations[r]
		goCode(r, &rel.schemaSpec, sb)
	}
	ident := func(n string) string { return n + "Schema" }
	fmt.Fprintf(sb, "%s, err := snorql.NewSchema(%q).\n", ident(name), name)
	list := func(pick func(fieldSpec) bool) string {
		var q []string
		for _, f := range keys(s.Fields) {
			if pick(s.Fields[f]) {
				q = append(q, fmt.Sprintf("%q", f))
			}
		}
		return strings.Join(q, ", ")
	}
	for _, f := range keys(s.Fields) {
		d := s.Fields[f]
		if len(d.Filter) == 0 {
			continue
		}
		ops := make([]string, len(d.Filter))
		for i, o := range d.Filter {
			ops[i] = "snorql.Op" + strings.ToUpper(strings.TrimPrefix(o, "$")[:1]) + strings.TrimPrefix(o, "$")[1:]
		}
		fmt.Fprintf(sb, "    Filterable(%q, snorql.Type%s%s, %s).\n", f, strings.ToUpper(d.Type[:1]), d.Type[1:], strings.Join(ops, ", "))
	}
	for _, c := range []struct {
		method string
		pick   func(fieldSpec) bool
	}{
		{"Sortable", func(f fieldSpec) bool { return f.Sort }},
		{"Selectable", func(f fieldSpec) bool { return f.Select }},
		{"Groupable", func(f fieldSpec) bool { return f.Group }},
		{"Aggregatable", func(f fieldSpec) bool { return f.Aggregate }},
	} {
		if l := list(c.pick); l != "" {
			fmt.Fprintf(sb, "    %s(%s).\n", c.method, l)
		}
	}
	for _, r := range keys(s.Relations) {
		rel := s.Relations[r]
		extra := ""
		if rel.Hidden {
			extra = ", snorql.Hidden()"
		}
		fmt.Fprintf(sb, "    Relation(%q, %s, %d%s).\n", r, ident(r), max(rel.Depth, 1), extra)
	}
	if s.MaxLimit > 0 {
		fmt.Fprintf(sb, "    MaxLimit(%d).\n", s.MaxLimit)
	}
	if s.DefaultLimit > 0 {
		fmt.Fprintf(sb, "    DefaultLimit(%d).\n", s.DefaultLimit)
	}
	sb.WriteString("    Build()\n\n")
}

func node(f snorql.Filter) any {
	switch n := f.(type) {
	case snorql.Condition:
		return map[string]any{"type": "condition", "field": strings.Join(n.Path, "."), "op": n.Operator, "values": n.Values}
	case snorql.And:
		return map[string]any{"type": "and", "filters": list(n.Filters)}
	case snorql.Or:
		return map[string]any{"type": "or", "filters": list(n.Filters)}
	case snorql.Not:
		return map[string]any{"type": "not", "filter": node(n.Filter)}
	}
	return nil
}

func list(fs []snorql.Filter) []any {
	out := make([]any, len(fs))
	for i, f := range fs {
		out[i] = node(f)
	}
	return out
}

func pops(ps []snorql.Populate) []any {
	out := make([]any, len(ps))
	for i, p := range ps {
		m := map[string]any{"relation": p.Relation, "fields": p.Fields, "populate": pops(p.Populates)}
		if p.Filters != nil {
			m["filters"] = node(p.Filters)
		}
		out[i] = m
	}
	return out
}

func run(mode, input, schemaText string) map[string]any {
	spec, err := parseSpec(schemaText)
	var s *snorql.Schema
	if err == nil {
		name := spec.Name
		if name == "" {
			name = "item"
		}
		spec.Name = name
		s, err = buildSchema(name, spec, 0)
	}
	if err != nil {
		return map[string]any{"schemaError": err.Error()}
	}

	var gc bytes.Buffer
	var sb strings.Builder
	goCode(spec.Name, spec, &sb)
	gc.WriteString(sb.String())

	var q *snorql.Query
	method := http.MethodGet
	if mode == "json" {
		method = snorql.MethodQuery
		q, err = snorql.ParseBody(snorql.MediaTypeJSON, strings.NewReader(input), s)
	} else {
		var v url.Values
		if v, err = url.ParseQuery(strings.TrimPrefix(strings.TrimSpace(input), "?")); err == nil {
			q, err = snorql.Parse(v, s, snorql.Strict())
		}
	}
	out := map[string]any{"go": gc.String(), "method": method}
	if err != nil {
		out["ok"], out["status"], out["error"] = false, snorql.HTTPStatus(method, err), err.Error()
		return out
	}

	out["ok"], out["status"] = true, 200
	out["query"] = map[string]any{
		"filters": node(q.Filters), "fields": q.Fields, "sort": q.Sort, "groupBy": q.GroupBy,
		"agg": q.Aggregations, "pagination": q.Pagination, "populate": pops(snorql.ResolvePopulates(s, q)),
	}

	table := strings.TrimSuffix(spec.Name, "s") + "s"
	sqls := map[string]any{}
	for name, d := range map[string]hsql.Dialect{"postgres": hsql.Postgres, "mysql": hsql.MySQL, "sqlite": hsql.SQLite} {
		st, err := hsql.Builder{Dialect: d, Table: table, IgnorePopulate: true}.Select(s, q)
		if err != nil {
			sqls[name] = map[string]any{"error": err.Error()}
			continue
		}
		sqls[name] = map[string]any{"sql": st.SQL, "args": st.Args}
	}
	out["sql"] = sqls
	return out
}

func main() {
	js.Global().Set("snorqlRun", js.FuncOf(func(_ js.Value, a []js.Value) any {
		b, _ := json.Marshal(run(a[0].String(), a[1].String(), a[2].String()))
		return string(b)
	}))
	select {}
}

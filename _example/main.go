// Package main demonstrates ALL Snorql features by walking a comprehensive query.
//
// This example is the reference contract for integrating Snorql with any
// database or query builder. It parses a rich query string containing every
// Snorql feature, then recursively walks the resulting tree. The walkFilterVerbose
// and walkPopulateVerbose functions show the canonical shape every adapter must
// support: type-coerced condition values ([snorql.Condition.Values], populated by
// [snorql.Parse]) with a raw-string fallback via [snorql.Coerce], LIKE-wildcard
// escaping via [snorql.EscapeLike], and the [$null]/[$notNull] helpers.
//
// Usage:
//
//	go run ./_example
package main

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/DhimasYulian/snorql"
)

func main() {
	authorSchema, err := snorql.NewSchema("author").
		Filterable("name", snorql.TypeString, snorql.OpEq, snorql.OpContainsi).
		Filterable("email", snorql.TypeString, snorql.OpEq).
		Sortable("name").
		Selectable("name", "email").
		Build()
	if err != nil {
		panic(err)
	}

	schema, err := snorql.NewSchema("article").
		Filterable("title", snorql.TypeString, snorql.OpEq, snorql.OpNe, snorql.OpContains, snorql.OpContainsi, snorql.OpStartsWith, snorql.OpStartsWithi, snorql.OpEndsWith, snorql.OpEndsWithi).
		Filterable("views", snorql.TypeNumber, snorql.OpGt, snorql.OpGte, snorql.OpLt, snorql.OpLte, snorql.OpBetween).
		Filterable("status", snorql.TypeString, snorql.OpEq, snorql.OpNe, snorql.OpIn, snorql.OpNotIn).
		Filterable("publishedAt", snorql.TypeDate, snorql.OpNull, snorql.OpNotNull).
		Filterable("active", snorql.TypeBool, snorql.OpEq).
		Sortable("title", "createdAt", "views", "status").
		Selectable("id", "title", "body", "views", "status", "publishedAt", "createdAt").
		Groupable("status", "createdAt").
		Aggregatable("views").
		Relation("author", authorSchema, 3).
		MaxLimit(100).
		Build()
	if err != nil {
		panic(err)
	}

	// Build a comprehensive query string covering every Snorql feature.
	//
	// Filter operators used:
	//   $eq, $ne, $gt, $lte, $between, $in, $null, $contains, $containsi
	// Logical combinators:
	//   $and, $or, $not
	// Other features:
	//   fields, sort (asc/desc), groupBy, agg (count/sum/avg),
	//   pagination (start/limit), populate with nested fields/sort/filters
	values := url.Values{
		// --- Filters (implicit AND at root) ---
		"filters[title][$containsi]":     {"go"},
		"filters[views][$gt]":            {"100"},
		"filters[publishedAt][$notNull]": {"true"},

		// --- Fields ---
		// When grouping, selected fields and sort keys must be groupBy fields.
		"fields[0]": {"status"},

		// --- Sort ---
		"sort[0]": {"status:desc"},

		// --- Group By ---
		"groupBy[0]": {"status"},

		// --- Aggregations ---
		"agg[articleCount][func]": {"count"},
		"agg[totalViews][func]":   {"sum"},
		"agg[totalViews][field]":  {"views"},
		"agg[avgViews][func]":     {"avg"},
		"agg[avgViews][field]":    {"views"},

		// --- Pagination ---
		"pagination[limit]": {"25"},
		"pagination[start]": {"0"},

		// --- Populate (relation-keyed syntax only) ---
		"populate[author][fields][0]":          {"name"},
		"populate[author][sort][0]":            {"name:asc"},
		"populate[author][filters][name][$eq]": {"Alice"},
	}

	query, err := snorql.Parse(values, schema)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	printComprehensive(query)

	// The same query can arrive as a JSON body (HTTP QUERY, RFC 10008). The
	// JSON mirrors the bracket syntax and yields an identical Query.
	body := `{"filters":{"views":{"$gt":100}},"fields":["status"],"groupBy":["status"],
	  "agg":{"articleCount":{"func":"count"}},"pagination":{"limit":25}}`

	fromJSON, err := snorql.ParseBody(snorql.MediaTypeJSON, strings.NewReader(body), schema)
	if err != nil {
		fmt.Println("json body error:", err)
		return
	}

	fmt.Println()
	fmt.Println("== Same shape as a JSON QUERY body ==")
	fmt.Printf("filters: %v\n", fromJSON.Filters)
	fmt.Printf("groupBy: %v, aggregations: %+v\n", fromJSON.GroupBy, fromJSON.Aggregations)
}

// printComprehensive walks and prints every section of the parsed Query.
func printComprehensive(q *snorql.Query) {
	fmt.Println("=== snorql Comprehensive Query Demo ===")

	// Filters
	if q.Filters != nil {
		fmt.Println("◆ Filters:")
		walkFilterVerbose(q.Filters, 1)
		fmt.Println()
	}

	// Fields
	if len(q.Fields) > 0 {
		fmt.Printf("◆ Fields: %s\n\n", strings.Join(q.Fields, ", "))
	}

	// Sort
	if len(q.Sort) > 0 {
		fmt.Println("◆ Sort:")
		for i, s := range q.Sort {
			dir := strings.ToUpper(string(s.Direction))
			fmt.Printf("  %d. %s %s\n", i+1, s.Path[0], dir)
		}
		fmt.Println()
	}

	// GroupBy
	if len(q.GroupBy) > 0 {
		fmt.Printf("◆ Group By: %s\n\n", strings.Join(q.GroupBy, ", "))
	}

	// Aggregations
	if len(q.Aggregations) > 0 {
		fmt.Println("◆ Aggregations:")
		for _, a := range q.Aggregations {
			if a.Field == "" || a.Field == "*" {
				fmt.Printf("  - %s: %s(*)\n", a.Alias, a.Func)
			} else {
				fmt.Printf("  - %s: %s(%s)\n", a.Alias, a.Func, a.Field)
			}
		}
		fmt.Println()
	}

	// Pagination
	fmt.Println("◆ Pagination:")
	if q.Pagination.Start != nil {
		fmt.Printf("  Start: %d\n", *q.Pagination.Start)
	}
	if q.Pagination.Limit != nil {
		fmt.Printf("  Limit: %d\n", *q.Pagination.Limit)
	}
	fmt.Println()

	// Populate
	if q.PopulateAll {
		fmt.Println("◆ Populate: * (all relations)")
	} else if len(q.Populates) > 0 {
		fmt.Println("◆ Populate:")
		for _, p := range q.Populates {
			walkPopulateVerbose(p, 1)
		}
		fmt.Println()
	}
}

// ---------------------------------------------------------------------------
// Filter tree walker
// ---------------------------------------------------------------------------

func walkCondition(c snorql.Condition) string {
	field := c.Path[0]
	val := c.Value[0]

	// $null / $notNull carry no value; the helpers make them explicit.
	if snorql.IsNullOperator(c.Operator) {
		return fmt.Sprintf("%s IS NULL", field)
	}
	if snorql.IsNotNullOperator(c.Operator) {
		return fmt.Sprintf("%s IS NOT NULL", field)
	}

	switch c.Operator {
	case snorql.OpEq:
		return fmt.Sprintf("%s = %v", field, valueAt(c, 0))
	case snorql.OpNe:
		return fmt.Sprintf("%s != %v", field, valueAt(c, 0))
	case snorql.OpGt:
		return fmt.Sprintf("%s > %v", field, valueAt(c, 0))
	case snorql.OpGte:
		return fmt.Sprintf("%s >= %v", field, valueAt(c, 0))
	case snorql.OpLt:
		return fmt.Sprintf("%s < %v", field, valueAt(c, 0))
	case snorql.OpLte:
		return fmt.Sprintf("%s <= %v", field, valueAt(c, 0))
	case snorql.OpIn:
		return fmt.Sprintf("%s IN (%s)", field, joinValues(c))
	case snorql.OpNotIn:
		return fmt.Sprintf("%s NOT IN (%s)", field, joinValues(c))
	case snorql.OpBetween:
		return fmt.Sprintf("%s BETWEEN %v AND %v", field, valueAt(c, 0), valueAt(c, 1))
	case snorql.OpContains:
		return fmt.Sprintf("%s LIKE '%%%s%%'", field, snorql.EscapeLike(val))
	case snorql.OpContainsi:
		return fmt.Sprintf("%s ILIKE '%%%s%%'", field, snorql.EscapeLike(val))
	case snorql.OpStartsWith:
		return fmt.Sprintf("%s LIKE '%s%%'", field, snorql.EscapeLike(val))
	case snorql.OpStartsWithi:
		return fmt.Sprintf("%s ILIKE '%s%%'", field, snorql.EscapeLike(val))
	case snorql.OpEndsWith:
		return fmt.Sprintf("%s LIKE '%%%s'", field, snorql.EscapeLike(val))
	case snorql.OpEndsWithi:
		return fmt.Sprintf("%s ILIKE '%%%s'", field, snorql.EscapeLike(val))
	default:
		return fmt.Sprintf("%s %s %v", field, c.Operator, valueAt(c, 0))
	}
}

// valueAt returns the i-th condition value with its schema-declared type.
// snorql.Parse populates Condition.Values with the coerced values; the raw
// string fallback supports hand-built queries that skipped Parse.
func valueAt(c snorql.Condition, i int) any {
	if i < len(c.Values) {
		return c.Values[i]
	}
	if i < len(c.Value) {
		if v, err := snorql.Coerce(c.FieldType, c.Value[i]); err == nil {
			return v
		}
	}
	return ""
}

// joinValues renders every condition value comma-separated.
func joinValues(c snorql.Condition) string {
	parts := make([]string, len(c.Value))
	for i := range c.Value {
		parts[i] = fmt.Sprintf("%v", valueAt(c, i))
	}
	return strings.Join(parts, ", ")
}

func walkFilterVerbose(f snorql.Filter, depth int) {
	indent := strings.Repeat("  ", depth)
	switch node := f.(type) {
	case snorql.Condition:
		fmt.Printf("%s▸ Condition: %s\n", indent, walkCondition(node))
	case snorql.And:
		fmt.Printf("%s▸ AND:\n", indent)
		for _, child := range node.Filters {
			walkFilterVerbose(child, depth+1)
		}
	case snorql.Or:
		fmt.Printf("%s▸ OR:\n", indent)
		for _, child := range node.Filters {
			walkFilterVerbose(child, depth+1)
		}
	case snorql.Not:
		fmt.Printf("%s▸ NOT:\n", indent)
		walkFilterVerbose(node.Filter, depth+1)
	}
}

// ---------------------------------------------------------------------------
// Populate tree walker
// ---------------------------------------------------------------------------

func walkPopulateVerbose(p snorql.Populate, depth int) {
	indent := strings.Repeat("  ", depth)
	fmt.Printf("%s▸ Relation: %s\n", indent, p.Relation)

	if len(p.Fields) > 0 {
		fmt.Printf("%s  Fields: %s\n", indent, strings.Join(p.Fields, ", "))
	}

	if len(p.Sorts) > 0 {
		for _, s := range p.Sorts {
			dir := strings.ToUpper(string(s.Direction))
			fmt.Printf("%s  Sort: %s %s\n", indent, s.Path[0], dir)
		}
	}

	if p.Filters != nil {
		fmt.Printf("%s  Filters:\n", indent)
		walkFilterVerbose(p.Filters, depth+2)
	}

	if len(p.Populates) > 0 {
		for _, child := range p.Populates {
			walkPopulateVerbose(child, depth+1)
		}
	}
}

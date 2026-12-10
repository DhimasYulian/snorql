package snorql

import (
	"errors"
	"fmt"
	"maps"

	"github.com/DhimasYulian/snorql/internal/query"
	"github.com/DhimasYulian/snorql/internal/schema"
)

// DefaultMaxLimit is the default maximum pagination limit.
const DefaultMaxLimit = schema.DefaultMaxLimit

// AbsoluteMaxLimit is the hard upper bound for pagination limits.
const AbsoluteMaxLimit = schema.AbsoluteMaxLimit

// DefaultMaxStart is the default maximum pagination offset.
const DefaultMaxStart = schema.DefaultMaxStart

// comparisonOps apply to every ordered or equatable type.
var comparisonOps = []Operator{
	OpEq, OpNe, OpGt, OpGte, OpLt, OpLte, OpIn, OpNotIn, OpBetween, OpNull, OpNotNull,
}

// typeOperators lists which operators make sense for each field type.
// Pattern operators ($contains, ...) only apply to strings; booleans only
// support equality and null checks. Declaring anything else is a schema bug
// that would otherwise surface as wrong results (e.g. LIKE '%1e+06%').
var typeOperators = map[FieldType]map[Operator]bool{
	TypeString: toSet(append([]Operator{OpContains, OpContainsi, OpStartsWith, OpStartsWithi, OpEndsWith, OpEndsWithi}, comparisonOps...)),
	TypeInt:    toSet(comparisonOps),
	TypeNumber: toSet(comparisonOps),
	TypeDate:   toSet(comparisonOps),
	TypeBool:   toSet([]Operator{OpEq, OpNe, OpNull, OpNotNull}),
}

func toSet(ops []Operator) map[Operator]bool {
	m := make(map[Operator]bool, len(ops))
	for _, op := range ops {
		m[op] = true
	}
	return m
}

// allOperators is the canonical operator set from the query package.
var allOperators = query.AllOperators

// SchemaBuilder constructs a Schema with accumulated validation errors.
// Call Build to finalize and check for errors.
type SchemaBuilder struct {
	schema *schema.Schema
	errs   []error
}

// NewSchema creates a new SchemaBuilder with the given resource name.
func NewSchema(name string) *SchemaBuilder {
	b := &SchemaBuilder{
		schema: &schema.Schema{
			Name:         name,
			Filterable:   make(map[string]schema.FieldDef),
			Sortable:     make(map[string]struct{}),
			Selectable:   make(map[string]struct{}),
			Groupable:    make(map[string]struct{}),
			Aggregatable: make(map[string]struct{}),
			Relations:    make(map[string]schema.RelationDef),
			MaxLimit:     DefaultMaxLimit,
			MaxStart:     DefaultMaxStart,
		},
	}

	if name == "" {
		b.fail(ErrEmptyName)
	}

	return b
}

func (b *SchemaBuilder) fail(err error) {
	b.errs = append(b.errs, err)
}

// Filterable declares a field as filterable with a type and set of allowed
// operators. Operators must be valid for the type: pattern operators
// ($contains, $containsi, $startsWith, $endsWith) are string-only and boolean
// fields only support $eq, $ne, $null and $notNull.
func (b *SchemaBuilder) Filterable(name string, t FieldType, ops ...Operator) *SchemaBuilder {
	if name == "" {
		b.fail(ErrEmptyName)
		return b
	}

	if _, exists := b.schema.Filterable[name]; exists {
		b.fail(fmt.Errorf("%w: %q", ErrDuplicateField, name))
		return b
	}

	valid, known := typeOperators[t]
	if !known {
		b.fail(fmt.Errorf("%w: %q on field %q", ErrUnknownFieldType, t, name))
		return b
	}

	if len(ops) == 0 {
		b.fail(fmt.Errorf("%w: %q", ErrNoOperators, name))
		return b
	}

	opSet := make(map[Operator]bool, len(ops))
	for _, op := range ops {
		if !allOperators[op] {
			b.fail(fmt.Errorf("%w: %q on field %q", ErrUnknownOperator, op, name))
			return b
		}
		if !valid[op] {
			b.fail(fmt.Errorf("%w: %q on %s field %q", ErrOperatorTypeMismatch, op, t, name))
			return b
		}
		opSet[op] = true
	}

	b.schema.Filterable[name] = schema.FieldDef{Name: name, Type: t, Operators: opSet}

	return b
}

func (b *SchemaBuilder) declare(set map[string]struct{}, names []string) *SchemaBuilder {
	for _, name := range names {
		if name == "" {
			b.fail(ErrEmptyName)
			continue
		}
		set[name] = struct{}{}
	}
	return b
}

// Sortable declares fields as sortable.
func (b *SchemaBuilder) Sortable(names ...string) *SchemaBuilder {
	return b.declare(b.schema.Sortable, names)
}

// Selectable declares fields as selectable (available for field selection).
func (b *SchemaBuilder) Selectable(names ...string) *SchemaBuilder {
	return b.declare(b.schema.Selectable, names)
}

// Groupable declares fields as groupable (available for groupBy).
func (b *SchemaBuilder) Groupable(names ...string) *SchemaBuilder {
	return b.declare(b.schema.Groupable, names)
}

// Aggregatable declares fields as aggregatable (available for aggregations).
func (b *SchemaBuilder) Aggregatable(names ...string) *SchemaBuilder {
	return b.declare(b.schema.Aggregatable, names)
}

// RelationOption configures a relation declaration.
type RelationOption func(*schema.RelationDef)

// Hidden marks a relation as hidden from wildcard populate (populate=*).
func Hidden() RelationOption {
	return func(r *schema.RelationDef) {
		r.HiddenFromWildcard = true
	}
}

// Relation declares a named relation to another schema with a max nesting depth.
func (b *SchemaBuilder) Relation(name string, target *Schema, maxDepth int, opts ...RelationOption) *SchemaBuilder {
	if name == "" {
		b.fail(ErrEmptyName)
		return b
	}

	if _, exists := b.schema.Relations[name]; exists {
		b.fail(fmt.Errorf("%w: %q", ErrDuplicateRelation, name))
		return b
	}

	if target == nil {
		b.fail(fmt.Errorf("%w: relation %q", ErrNilTarget, name))
		return b
	}

	if maxDepth < 1 {
		b.fail(fmt.Errorf("%w: relation %q", ErrInvalidMaxDepth, name))
		return b
	}

	rel := schema.RelationDef{Name: name, Target: target.inner, MaxDepth: maxDepth}
	for _, opt := range opts {
		opt(&rel)
	}

	b.schema.Relations[name] = rel

	return b
}

// MaxLimit sets the maximum allowed pagination limit. Must be between 1 and AbsoluteMaxLimit.
func (b *SchemaBuilder) MaxLimit(n int) *SchemaBuilder {
	if n < 1 || n > AbsoluteMaxLimit {
		b.fail(fmt.Errorf("%w: got %d", ErrInvalidMaxLimit, n))
		return b
	}
	b.schema.MaxLimit = n
	return b
}

// DefaultLimit sets the limit applied when a request carries no
// pagination[limit], so a query can never return an unbounded result set.
// Must be between 1 and MaxLimit; defaults to MaxLimit.
func (b *SchemaBuilder) DefaultLimit(n int) *SchemaBuilder {
	b.schema.DefaultLimit = n
	return b
}

// MaxStart sets the maximum allowed pagination offset (default
// DefaultMaxStart). Large offsets force the database to scan and discard rows;
// prefer keyset pagination for deep paging.
func (b *SchemaBuilder) MaxStart(n int) *SchemaBuilder {
	if n < 0 {
		b.fail(fmt.Errorf("%w: got %d", schema.ErrInvalidMaxStart, n))
		return b
	}
	b.schema.MaxStart = n
	return b
}

// Build finalizes the schema and returns any accumulated validation errors.
// The returned Schema is an immutable snapshot: further calls on the builder
// do not affect it.
func (b *SchemaBuilder) Build() (*Schema, error) {
	errs := b.errs

	if b.schema.DefaultLimit != 0 && (b.schema.DefaultLimit < 1 || b.schema.DefaultLimit > b.schema.MaxLimit) {
		errs = append(errs, fmt.Errorf("%w: got %d, max limit is %d",
			schema.ErrInvalidDefaultLimit, b.schema.DefaultLimit, b.schema.MaxLimit))
	}

	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}

	return &Schema{inner: cloneSchema(b.schema)}, nil
}

func cloneSchema(s *schema.Schema) *schema.Schema {
	c := *s

	c.Filterable = make(map[string]schema.FieldDef, len(s.Filterable))
	for name, def := range s.Filterable {
		def.Operators = maps.Clone(def.Operators)
		c.Filterable[name] = def
	}

	c.Sortable = maps.Clone(s.Sortable)
	c.Selectable = maps.Clone(s.Selectable)
	c.Groupable = maps.Clone(s.Groupable)
	c.Aggregatable = maps.Clone(s.Aggregatable)
	c.Relations = maps.Clone(s.Relations)

	return &c
}

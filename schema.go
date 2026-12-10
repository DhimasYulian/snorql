package snorql

import (
	"maps"
	"slices"

	"github.com/DhimasYulian/snorql/internal/schema"
)

// FieldType represents the data type of a filterable field.
type FieldType = schema.FieldType

// Field types.
const (
	// TypeString is a text field; values are coerced to string.
	TypeString = schema.TypeString
	// TypeInt is a 64-bit integer field; values are coerced to int64 without
	// precision loss. Prefer it over TypeNumber for IDs and counters.
	TypeInt = schema.TypeInt
	// TypeNumber is a floating point field; values are coerced to a finite
	// float64 (NaN and Inf are rejected).
	TypeNumber = schema.TypeNumber
	// TypeBool is a boolean field.
	TypeBool = schema.TypeBool
	// TypeDate is an RFC 3339 timestamp field; values are coerced to time.Time.
	TypeDate = schema.TypeDate
)

// FieldDef describes a filterable field: its name, type, and allowed
// operators. It is an immutable snapshot; modifying it never affects the
// Schema it came from.
type FieldDef struct {
	Name string
	Type FieldType

	ops map[Operator]struct{}
}

// Allows reports whether the operator may be used on the field.
func (d FieldDef) Allows(op Operator) bool {
	_, ok := d.ops[op]
	return ok
}

// Operators returns the allowed operators in sorted order.
func (d FieldDef) Operators() []Operator {
	out := make([]Operator, 0, len(d.ops))
	for op := range d.ops {
		out = append(out, op)
	}
	slices.Sort(out)
	return out
}

// RelationDef describes a named relation to another schema with a max nesting
// depth.
type RelationDef struct {
	Name               string
	Target             *Schema
	MaxDepth           int
	HiddenFromWildcard bool
}

// Schema defines the allowed query operations for a resource. Build one with
// [NewSchema]. A built Schema is immutable and safe for concurrent use.
type Schema struct {
	inner *schema.Schema
}

// Name returns the schema's resource name.
func (s *Schema) Name() string {
	return s.inner.Name
}

// Filterable returns the field definition if the field is filterable.
func (s *Schema) Filterable(name string) (FieldDef, bool) {
	def, ok := s.inner.GetFilterable(name)
	if !ok {
		return FieldDef{}, false
	}
	ops := make(map[Operator]struct{}, len(def.Operators))
	for op, allowed := range def.Operators {
		if allowed {
			ops[op] = struct{}{}
		}
	}
	return FieldDef{Name: def.Name, Type: def.Type, ops: ops}, true
}

// FilterableFields returns all filterable field names in sorted order.
func (s *Schema) FilterableFields() []string {
	return sortedKeys(s.inner.Filterable)
}

// Sortable reports whether the field is sortable.
func (s *Schema) Sortable(name string) bool {
	return s.inner.GetSortable(name)
}

// SortableFields returns all sortable field names in sorted order.
func (s *Schema) SortableFields() []string {
	return sortedKeys(s.inner.Sortable)
}

// Selectable reports whether the field can be selected.
func (s *Schema) Selectable(name string) bool {
	return s.inner.GetSelectable(name)
}

// SelectableFields returns all selectable field names in sorted order.
func (s *Schema) SelectableFields() []string {
	return s.inner.GetSelectableFields()
}

// Groupable reports whether the field can be used in groupBy.
func (s *Schema) Groupable(name string) bool {
	return s.inner.GetGroupable(name)
}

// Aggregatable reports whether the field can be used in aggregations.
func (s *Schema) Aggregatable(name string) bool {
	return s.inner.GetAggregatable(name)
}

// Relations returns a copy of all declared relations.
func (s *Schema) Relations() map[string]RelationDef {
	out := make(map[string]RelationDef, len(s.inner.Relations))
	for name, rel := range s.inner.Relations {
		out[name] = publicRelation(rel)
	}
	return out
}

// RelationNames returns all relation names in sorted order.
func (s *Schema) RelationNames() []string {
	return sortedKeys(s.inner.Relations)
}

// Relation returns the named relation definition if it exists.
func (s *Schema) Relation(name string) (RelationDef, bool) {
	rel, ok := s.inner.GetRelation(name)
	if !ok {
		return RelationDef{}, false
	}
	return publicRelation(rel), true
}

// MaxLimit returns the maximum pagination limit allowed by this schema.
func (s *Schema) MaxLimit() int {
	return s.inner.GetMaxLimit()
}

// DefaultLimit returns the limit applied when a request carries none. It is
// MaxLimit unless overridden with [SchemaBuilder.DefaultLimit].
func (s *Schema) DefaultLimit() int {
	return s.inner.GetDefaultLimit()
}

// MaxStart returns the maximum pagination offset allowed by this schema.
func (s *Schema) MaxStart() int {
	return s.inner.GetMaxStart()
}

func publicRelation(rel schema.RelationDef) RelationDef {
	return RelationDef{
		Name:               rel.Name,
		Target:             &Schema{inner: rel.Target},
		MaxDepth:           rel.MaxDepth,
		HiddenFromWildcard: rel.HiddenFromWildcard,
	}
}

func sortedKeys[V any](m map[string]V) []string {
	return slices.Sorted(maps.Keys(m))
}

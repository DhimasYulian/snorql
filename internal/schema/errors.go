package schema

import "errors"

var (
	// ErrEmptyName indicates a schema or field name is empty.
	ErrEmptyName = errors.New("snorql: schema name must not be empty")
	// ErrNoOperators indicates a filterable field has no allowed operators.
	ErrNoOperators = errors.New("snorql: field must allow at least one operator")
	// ErrUnknownOperator indicates an operator is not recognized.
	ErrUnknownOperator = errors.New("snorql: unknown operator")
	// ErrDuplicateField indicates a field is declared twice in the same schema.
	ErrDuplicateField = errors.New("snorql: field already declared")
	// ErrDuplicateRelation indicates a relation is declared twice in the same schema.
	ErrDuplicateRelation = errors.New("snorql: relation already declared")
	// ErrNilTarget indicates a relation target schema is nil.
	ErrNilTarget = errors.New("snorql: relation target must not be nil")
	// ErrInvalidMaxDepth indicates a relation max depth is less than 1.
	ErrInvalidMaxDepth = errors.New("snorql: relation max depth must be >= 1")
	// ErrInvalidMaxLimit indicates a max limit is out of range.
	ErrInvalidMaxLimit = errors.New("snorql: max limit must be between 1 and AbsoluteMaxLimit")
	// ErrInvalidDefaultLimit indicates a default limit is out of range.
	ErrInvalidDefaultLimit = errors.New("snorql: default limit must be between 1 and the max limit")
	// ErrInvalidMaxStart indicates a max start offset is out of range.
	ErrInvalidMaxStart = errors.New("snorql: max start must be >= 0")
	// ErrOperatorTypeMismatch indicates an operator cannot apply to a field type.
	ErrOperatorTypeMismatch = errors.New("snorql: operator not valid for field type")
	// ErrUnknownFieldType indicates a field type is not recognized.
	ErrUnknownFieldType = errors.New("snorql: unknown field type")
)

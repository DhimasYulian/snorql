package validate

import "errors"

var (
	// ErrInvalidPath indicates a filter or sort path is invalid.
	ErrInvalidPath = errors.New("snorql: invalid path")
	// ErrUnknownField indicates a field is not declared in the schema.
	ErrUnknownField = errors.New("snorql: unknown field")
	// ErrOperatorNotAllowed indicates an operator is not allowed on a field.
	ErrOperatorNotAllowed = errors.New("snorql: operator not allowed")
	// ErrNestingTooDeep indicates relation nesting exceeds the allowed depth.
	ErrNestingTooDeep = errors.New("snorql: nesting too deep")
	// ErrInvalidValue indicates a filter value doesn't match the field type.
	ErrInvalidValue = errors.New("snorql: invalid value")
	// ErrUnknownFilterNode indicates a filter node type is not recognized.
	ErrUnknownFilterNode = errors.New("snorql: unknown filter node")
	// ErrMissingSchema indicates the root schema is nil.
	ErrMissingSchema = errors.New("snorql: schema must not be nil")
	// ErrUnknownGroupBy indicates a groupBy field is not declared in the schema.
	ErrUnknownGroupBy = errors.New("snorql: unknown groupBy field")
)

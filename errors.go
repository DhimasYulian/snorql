package snorql

import (
	"errors"

	"github.com/DhimasYulian/snorql/internal/build"
	"github.com/DhimasYulian/snorql/internal/parse"
	"github.com/DhimasYulian/snorql/internal/query"
	"github.com/DhimasYulian/snorql/internal/schema"
	"github.com/DhimasYulian/snorql/internal/validate"
)

// Parse phase errors.
var (
	ErrEmptyKey            = parse.ErrEmptyKey
	ErrEmptySegment        = parse.ErrEmptySegment
	ErrInvalidSyntax       = parse.ErrInvalidSyntax
	ErrUnexpectedCharacter = parse.ErrUnexpectedCharacter
)

// Build phase errors.
var (
	ErrInvalidFields  = build.ErrInvalidFields
	ErrInvalidSort    = build.ErrInvalidSort
	ErrInvalidFilters = build.ErrInvalidFilters
	ErrInvalidGroupBy = build.ErrInvalidGroupBy
)

// Schema builder errors.
var (
	ErrEmptyName         = schema.ErrEmptyName
	ErrNoOperators       = schema.ErrNoOperators
	ErrUnknownOperator   = schema.ErrUnknownOperator
	ErrDuplicateField    = schema.ErrDuplicateField
	ErrDuplicateRelation = schema.ErrDuplicateRelation
	ErrNilTarget         = schema.ErrNilTarget
	ErrInvalidMaxDepth   = schema.ErrInvalidMaxDepth
	ErrInvalidMaxLimit   = schema.ErrInvalidMaxLimit
	ErrUnknownFieldType  = schema.ErrUnknownFieldType

	// ErrOperatorTypeMismatch is returned by SchemaBuilder.Build when a
	// field declares an operator that does not apply to its type.
	ErrOperatorTypeMismatch = schema.ErrOperatorTypeMismatch
	// ErrInvalidDefaultLimit is returned when the default limit is out of range.
	ErrInvalidDefaultLimit = schema.ErrInvalidDefaultLimit
	// ErrInvalidMaxStart is returned when the max start offset is negative.
	ErrInvalidMaxStart = schema.ErrInvalidMaxStart
)

// Validation phase errors.
var (
	ErrInvalidPath        = validate.ErrInvalidPath
	ErrUnknownField       = validate.ErrUnknownField
	ErrOperatorNotAllowed = validate.ErrOperatorNotAllowed
	ErrNestingTooDeep     = validate.ErrNestingTooDeep
	ErrInvalidValue       = validate.ErrInvalidValue
	ErrUnknownFilterNode  = validate.ErrUnknownFilterNode
	ErrMissingSchema      = validate.ErrMissingSchema
	ErrUnknownGroupBy     = validate.ErrUnknownGroupBy
)

// Resource-limit and request errors.
var (
	// ErrLimitExceeded indicates the input exceeds a configured limit
	// (parameter count, key or value length, path depth, list size).
	ErrLimitExceeded = query.ErrLimitExceeded
	// ErrUnknownParameter indicates an unrecognized top-level parameter in
	// strict mode or in a request body.
	ErrUnknownParameter = errors.New("snorql: unknown parameter")
	// ErrInvalidBody indicates a malformed or missing request body.
	ErrInvalidBody = errors.New("snorql: invalid request body")
	// ErrBodyTooLarge indicates the request body exceeds Limits.MaxBodyBytes.
	ErrBodyTooLarge = errors.New("snorql: request body too large")
	// ErrUnsupportedMediaType indicates a body media type Snorql cannot parse.
	ErrUnsupportedMediaType = errors.New("snorql: unsupported media type")
	// ErrUnsupportedMethod indicates an HTTP method ParseRequest does not handle.
	ErrUnsupportedMethod = errors.New("snorql: unsupported HTTP method")
)

// Shared cross-domain errors.
var (
	ErrInvalidPopulate    = query.ErrInvalidPopulate
	ErrInvalidPagination  = query.ErrInvalidPagination
	ErrInvalidAggregation = query.ErrInvalidAggregation
)

// Error is a structured validation error with context about what failed.
type Error = query.Error

package build

import "errors"

var (
	// ErrInvalidFields indicates a fields parameter is malformed.
	ErrInvalidFields = errors.New("snorql: invalid fields")
	// ErrInvalidSort indicates a sort parameter is malformed.
	ErrInvalidSort = errors.New("snorql: invalid sort")
	// ErrInvalidFilters indicates a filter parameter is malformed.
	ErrInvalidFilters = errors.New("snorql: invalid filters")
	// ErrInvalidGroupBy indicates a groupBy parameter is malformed.
	ErrInvalidGroupBy = errors.New("snorql: invalid groupBy")
)

package build

import (
	"fmt"
	"strconv"

	"github.com/DhimasYulian/snorql/internal/query"
)

// BuildPagination builds a Pagination from params with "start" and "limit" keys.
func BuildPagination(params []query.Param) (query.Pagination, error) {
	var pagination query.Pagination

	intFields := map[string]**int{
		"start": &pagination.Start,
		"limit": &pagination.Limit,
	}

	for _, p := range params {
		if len(p.Path) != 2 {
			return pagination, query.PathError(query.ErrInvalidPagination, p.Path, "invalid pagination path")
		}

		key := p.Path[1]

		field, ok := intFields[key]
		if !ok {
			return pagination, query.PathError(query.ErrInvalidPagination, p.Path, fmt.Sprintf("unknown pagination key %q", key))
		}

		if *field != nil {
			return pagination, query.PathError(query.ErrInvalidPagination, p.Path, fmt.Sprintf("duplicate %s", key))
		}

		value, err := strconv.Atoi(p.Value)
		if err != nil {
			return pagination, query.PathError(query.ErrInvalidPagination, p.Path, fmt.Sprintf("invalid %s %q", key, p.Value))
		}

		if value < 0 {
			return pagination, query.PathError(query.ErrInvalidPagination, p.Path, fmt.Sprintf("%s must be non-negative", key))
		}

		*field = &value
	}

	return pagination, nil
}

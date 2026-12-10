package validate

import (
	"fmt"

	"github.com/DhimasYulian/snorql/internal/query"
	"github.com/DhimasYulian/snorql/internal/schema"
)

// ValidatePagination checks that the limit is within [1, schema max limit]
// and the start offset does not exceed the schema's max start.
func ValidatePagination(p query.Pagination, root *schema.Schema) error {
	if p.Limit != nil {
		switch {
		case *p.Limit < 1:
			return query.QueryError(query.ErrInvalidPagination, fmt.Sprintf("limit %d must be at least 1", *p.Limit))
		case *p.Limit > root.GetMaxLimit():
			return query.QueryError(query.ErrInvalidPagination, fmt.Sprintf("limit %d exceeds max %d", *p.Limit, root.GetMaxLimit()))
		}
	}

	if p.Start != nil && *p.Start > root.GetMaxStart() {
		return query.QueryError(query.ErrInvalidPagination, fmt.Sprintf("start %d exceeds max %d", *p.Start, root.GetMaxStart()))
	}

	return nil
}

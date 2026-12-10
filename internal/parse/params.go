package parse

import (
	"fmt"
	"net/url"
	"slices"

	"github.com/DhimasYulian/snorql/internal/query"
)

// ParseParams converts url.Values into a sorted slice of Param values using
// the default limits. Keys are sorted alphabetically to ensure deterministic
// ordering.
func ParseParams(values url.Values) ([]query.Param, error) {
	return ParseParamsWithLimits(values, query.DefaultLimits())
}

// ParseParamsWithLimits is ParseParams with explicit resource limits. The
// limits are checked before any key is parsed so oversized input is rejected
// cheaply.
func ParseParamsWithLimits(values url.Values, limits query.Limits) ([]query.Param, error) {
	limits = limits.WithDefaults()

	total := 0
	for _, vs := range values {
		total += len(vs)
	}
	if total > limits.MaxParams {
		return nil, query.QueryError(query.ErrLimitExceeded,
			fmt.Sprintf("too many parameters: %d exceeds max %d", total, limits.MaxParams))
	}

	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	slices.Sort(keys)

	params := make([]query.Param, 0, total)

	for _, key := range keys {
		if len(key) > limits.MaxKeyLength {
			return nil, query.QueryError(query.ErrLimitExceeded,
				fmt.Sprintf("key length %d exceeds max %d", len(key), limits.MaxKeyLength))
		}

		path, err := ParsePath(key)
		if err != nil {
			return nil, err
		}

		if len(path) > limits.MaxPathDepth {
			return nil, query.QueryError(query.ErrLimitExceeded,
				fmt.Sprintf("key has %d path segments, max is %d", len(path), limits.MaxPathDepth))
		}

		for _, value := range values[key] {
			if len(value) > limits.MaxValueLength {
				return nil, query.QueryError(query.ErrLimitExceeded,
					fmt.Sprintf("value length %d exceeds max %d", len(value), limits.MaxValueLength))
			}

			params = append(params, query.Param{Path: path, Value: value})
		}
	}

	return params, nil
}

package build

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/DhimasYulian/snorql/internal/query"
)

type indexedItem[T any] struct {
	index int
	value T
}

// BuildIndexed is a generic builder for ordered numeric-index arrays.
// It handles both shorthand syntax (single value) and indexed syntax
// (e.g. "fields[0]=name"), producing an ordered result.
func BuildIndexed[T any](
	params []query.Param,
	sentinel error,
	parseValue func(string) (T, error),
) ([]T, error) {
	if len(params) == 0 {
		return nil, nil
	}

	if len(params) == 1 && len(params[0].Path) == 1 {
		value, err := parseValue(params[0].Value)
		if err != nil {
			return nil, err
		}

		return []T{value}, nil
	}

	items := make([]indexedItem[T], 0, len(params))

	shorthandCount := 0

	for _, p := range params {
		if len(p.Path) == 1 {
			shorthandCount++
		}
	}

	if shorthandCount > 0 && shorthandCount != len(params) {
		return nil, query.QueryError(sentinel, "cannot mix shorthand and indexed syntax")
	}

	if shorthandCount > 1 && shorthandCount == len(params) {
		return nil, query.QueryError(sentinel, "shorthand syntax does not support multiple values")
	}

	seen := make(map[int]bool, len(params))

	for _, p := range params {
		if len(p.Path) != 2 {
			return nil, query.PathError(sentinel, p.Path, "invalid path")
		}

		index, ok := parseIndex(p.Path[1])
		if !ok {
			return nil, query.PathError(sentinel, p.Path, fmt.Sprintf("invalid index %q", p.Path[1]))
		}

		if seen[index] {
			return nil, query.PathError(sentinel, p.Path, fmt.Sprintf("duplicate index %d", index))
		}
		seen[index] = true

		value, err := parseValue(p.Value)
		if err != nil {
			return nil, err
		}

		items = append(items, indexedItem[T]{index: index, value: value})
	}

	slices.SortFunc(items, func(a, b indexedItem[T]) int {
		return cmp.Compare(a.index, b.index)
	})

	result := make([]T, len(items))
	for i, item := range items {
		result[i] = item.value
	}

	return result, nil
}

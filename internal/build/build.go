package build

import (
	"fmt"
	"strings"

	"github.com/DhimasYulian/snorql/internal/query"
)

// BuildQuery orchestrates building all query sections from parsed params.
// It dispatches to section-specific builders for filters, fields, sort,
// groupBy, pagination, and populate, then assembles the results into a Query.
//
// Params are partitioned once by root section so each section builder sees
// only its own params without repeated full scans.
func BuildQuery(params []query.Param) (*query.Query, error) {
	return BuildQueryWithLimits(params, query.DefaultLimits())
}

// BuildQueryWithLimits is BuildQuery with explicit resource limits.
func BuildQueryWithLimits(params []query.Param, limits query.Limits) (*query.Query, error) {
	limits = limits.WithDefaults()

	if err := checkListSizes(params, limits.MaxListValues); err != nil {
		return nil, err
	}

	var (
		filterParams  []query.Param
		fieldParams   []query.Param
		sortParams    []query.Param
		groupByParams []query.Param
		aggParams     []query.Param
		pagParams     []query.Param
		popParams     []query.Param
	)

	for _, p := range params {
		if len(p.Path) == 0 {
			continue
		}

		switch p.Path[0] {
		case "filters":
			filterParams = append(filterParams, p)
		case "fields":
			fieldParams = append(fieldParams, p)
		case "sort":
			sortParams = append(sortParams, p)
		case "groupBy":
			groupByParams = append(groupByParams, p)
		case "agg":
			aggParams = append(aggParams, p)
		case "pagination":
			pagParams = append(pagParams, p)
		case "populate":
			popParams = append(popParams, p)
		}
	}

	filters, err := buildFiltersFromParams(filterParams)
	if err != nil {
		return nil, err
	}

	fields, err := BuildFields(fieldParams)
	if err != nil {
		return nil, err
	}

	sorts, err := BuildSort(sortParams)
	if err != nil {
		return nil, err
	}

	groupBy, err := BuildGroupBy(groupByParams)
	if err != nil {
		return nil, err
	}

	aggregations, err := BuildAggregations(aggParams)
	if err != nil {
		return nil, err
	}

	pagination, err := BuildPagination(pagParams)
	if err != nil {
		return nil, err
	}

	populates, populateAll, err := BuildPopulate(popParams)
	if err != nil {
		return nil, err
	}

	return &query.Query{
		Filters:      filters,
		Fields:       fields,
		Sort:         sorts,
		GroupBy:      groupBy,
		Aggregations: aggregations,
		Pagination:   pagination,
		Populates:    populates,
		PopulateAll:  populateAll,
	}, nil
}

func buildFiltersFromParams(params []query.Param) (query.Filter, error) {
	t := NewTree()

	for _, p := range params {
		if len(p.Path) == 0 || p.Path[0] != "filters" {
			continue
		}
		if err := t.Insert(p.Path, p.Value); err != nil {
			return nil, err
		}
	}

	return BuildFiltersFromTree(t)
}

// checkListSizes rejects $in / $notIn / $between value lists larger than max.
// It scans every param path (including populate filters) and counts how many
// params share the same prefix ending at a list operator.
func checkListSizes(params []query.Param, maxValues int) error {
	var counts map[string]int

	for _, p := range params {
		for i, seg := range p.Path {
			if (seg != "$in" && seg != "$notIn" && seg != "$between") || i == len(p.Path)-1 {
				continue
			}

			if counts == nil {
				counts = make(map[string]int)
			}

			key := strings.Join(p.Path[:i+1], "\x00")
			counts[key]++

			if counts[key] > maxValues {
				return query.PathError(query.ErrLimitExceeded, p.Path[:i+1],
					fmt.Sprintf("%s has more than %d values", seg, maxValues))
			}

			break
		}
	}

	return nil
}

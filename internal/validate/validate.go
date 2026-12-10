package validate

import (
	"errors"
	"fmt"

	"github.com/DhimasYulian/snorql/internal/query"
	"github.com/DhimasYulian/snorql/internal/schema"
)

// Validate checks all query sections against the schema and returns accumulated
// errors via errors.Join. Returns nil if the query is valid or nil.
//
// Validation also enriches the query in place: every leaf [query.Condition]
// (including those inside populate subtrees) gains its schema-declared
// FieldType and type-coerced Values.
func Validate(q *query.Query, root *schema.Schema) error {
	if root == nil {
		return ErrMissingSchema
	}

	if q == nil {
		return nil
	}

	var errs []error

	if err := validateFilterSection(q, root); err != nil {
		errs = append(errs, err)
	}

	if err := ValidateSort(q.Sort, root); err != nil {
		errs = append(errs, err)
	}

	if err := ValidateFields(q.Fields, root); err != nil {
		errs = append(errs, err)
	}

	if err := ValidateGroupBy(q.GroupBy, root); err != nil {
		errs = append(errs, err)
	}

	if err := ValidateAggregations(q.Aggregations, root); err != nil {
		errs = append(errs, err)
	}

	if err := validateGrouping(q); err != nil {
		errs = append(errs, err)
	}

	if err := validatePopulateSection(q, root); err != nil {
		errs = append(errs, err)
	}

	if err := ValidatePagination(q.Pagination, root); err != nil {
		errs = append(errs, err)
	}

	if len(errs) == 0 {
		return nil
	}

	return errors.Join(errs...)
}

// validateFilterSection validates and enriches the root filter tree, assigning
// the enriched tree back into the query on success.
func validateFilterSection(q *query.Query, root *schema.Schema) error {
	filters, err := ValidateFilter(q.Filters, root)
	if err != nil {
		return err
	}
	q.Filters = filters
	return nil
}

// validatePopulateSection validates and enriches populate subtrees, skipping
// relation validation when populate=* (wildcard) is used, since the build phase
// already ensures it's used alone. The enriched tree is assigned back into the
// query on success.
func validatePopulateSection(q *query.Query, root *schema.Schema) error {
	if q.PopulateAll {
		return nil
	}

	populates, err := ValidatePopulate(q.Populates, root)
	if err != nil {
		return err
	}
	q.Populates = populates
	return nil
}

// validateGrouping enforces SQL/pipeline-safe combinations when the query
// groups or aggregates: every selected field and every sort key on the root
// must be one of the groupBy fields, otherwise the database rejects the
// statement (a 500 for what is really a bad request).
func validateGrouping(q *query.Query) error {
	if len(q.GroupBy) == 0 && len(q.Aggregations) == 0 {
		return nil
	}

	grouped := make(map[string]struct{}, len(q.GroupBy))
	for _, g := range q.GroupBy {
		grouped[g] = struct{}{}
	}

	for _, f := range q.Fields {
		if _, ok := grouped[f]; !ok {
			return query.FieldError(query.ErrInvalidAggregation, f,
				fmt.Sprintf("field %q must appear in groupBy when grouping or aggregating", f))
		}
	}

	for _, s := range q.Sort {
		if len(s.Path) != 1 {
			return query.PathError(query.ErrInvalidAggregation, s.Path, "cannot sort by a relation path when grouping or aggregating")
		}
		if _, ok := grouped[s.Path[0]]; !ok {
			return query.PathError(query.ErrInvalidAggregation, s.Path,
				fmt.Sprintf("sort field %q must appear in groupBy when grouping or aggregating", s.Path[0]))
		}
	}

	return nil
}

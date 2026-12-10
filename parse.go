package snorql

import (
	"net/url"

	"github.com/DhimasYulian/snorql/internal/build"
	"github.com/DhimasYulian/snorql/internal/parse"
	"github.com/DhimasYulian/snorql/internal/query"
	"github.com/DhimasYulian/snorql/internal/validate"
)

// Limits bounds the resources a single parse may consume. Zero fields use the
// defaults from [DefaultLimits].
type Limits = query.Limits

// DefaultLimits returns the secure-by-default limits applied by every parse.
func DefaultLimits() Limits { return query.DefaultLimits() }

// Option configures [Parse], [ParseRequest] and [ParseBody].
type Option func(*options)

type options struct {
	limits Limits
	strict bool
}

func newOptions(opts []Option) options {
	o := options{limits: query.DefaultLimits()}
	for _, opt := range opts {
		opt(&o)
	}
	o.limits = o.limits.WithDefaults()
	return o
}

// WithLimits overrides the resource limits. Zero fields keep their default.
func WithLimits(l Limits) Option {
	return func(o *options) { o.limits = l }
}

// Strict makes Parse reject unknown top-level parameters (for example a typo
// such as "filter[title]" or "sorts[0]") instead of silently ignoring them.
// Leave it off when the query string also carries unrelated parameters.
// Request bodies are always strict.
func Strict() Option {
	return func(o *options) { o.strict = true }
}

// rootKeys are the recognized top-level parameter names.
var rootKeys = map[string]bool{
	"filters": true, "fields": true, "sort": true, "groupBy": true,
	"agg": true, "pagination": true, "populate": true,
}

// Parse processes URL query values through the three-stage pipeline
// (parse → build → validate) and returns a validated Query.
//
// When the request carries no pagination[limit], the schema's default limit
// (see [SchemaBuilder.DefaultLimit]) is applied so a query never returns an
// unbounded result set.
func Parse(values url.Values, root *Schema, opts ...Option) (*Query, error) {
	if root == nil {
		return nil, ErrMissingSchema
	}

	o := newOptions(opts)

	params, err := parse.ParseParamsWithLimits(values, o.limits)
	if err != nil {
		return nil, err
	}

	if o.strict {
		if err := checkRootKeys(params); err != nil {
			return nil, err
		}
	}

	return finish(params, root, o)
}

// finish runs build and validate over already-flattened params.
func finish(params []query.Param, root *Schema, o options) (*Query, error) {
	q, err := build.BuildQueryWithLimits(params, o.limits)
	if err != nil {
		return nil, err
	}

	if err := validate.Validate(q, root.inner); err != nil {
		return nil, err
	}

	if q.Pagination.Limit == nil {
		limit := root.inner.GetDefaultLimit()
		q.Pagination.Limit = &limit
	}

	return q, nil
}

func checkRootKeys(params []query.Param) error {
	for _, p := range params {
		if len(p.Path) > 0 && !rootKeys[p.Path[0]] {
			return query.PathError(ErrUnknownParameter, p.Path, "unknown parameter "+p.Path[0])
		}
	}
	return nil
}

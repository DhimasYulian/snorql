package snorql

import (
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"

	"github.com/DhimasYulian/snorql/internal/query"
)

// MethodQuery is the HTTP QUERY method (RFC 10008): a safe, idempotent
// request that carries its query in the request content.
const MethodQuery = "QUERY"

// Media types accepted for QUERY request bodies.
const (
	// MediaTypeJSON is a JSON document mirroring the bracket syntax; see
	// docs/http-query.md.
	MediaTypeJSON = "application/json"
	// MediaTypeForm is the same bracket syntax as the URL query string,
	// carried in the body.
	MediaTypeForm = "application/x-www-form-urlencoded"
)

// AcceptQuery is the value to send in the Accept-Query response header
// (RFC 10008, section 3) to advertise the supported body media types.
const AcceptQuery = MediaTypeJSON + ", " + MediaTypeForm

// ParseRequest parses the query carried by an HTTP request:
//
//   - GET and HEAD read the URL query string (see [Parse]).
//   - QUERY and POST read the request body according to its Content-Type
//     (see [ParseBody]). The URL query string is ignored.
//
// Any other method returns [ErrUnsupportedMethod]. Use [HTTPStatus] to map
// the returned error to a response status code.
func ParseRequest(r *http.Request, root *Schema, opts ...Option) (*Query, error) {
	switch r.Method {
	case http.MethodGet, http.MethodHead, "":
		return Parse(r.URL.Query(), root, opts...)

	case MethodQuery, http.MethodPost:
		if r.Body == nil || r.Body == http.NoBody {
			return nil, query.QueryError(ErrInvalidBody, "request body is empty")
		}
		return ParseBody(r.Header.Get("Content-Type"), r.Body, root, opts...)

	default:
		return nil, query.QueryError(ErrUnsupportedMethod, r.Method)
	}
}

// ParseBody parses a query from a request body. contentType selects the
// format:
//
//   - application/json — a JSON object mirroring the bracket syntax.
//   - application/x-www-form-urlencoded — the bracket syntax itself.
//
// A missing or malformed Content-Type is [ErrInvalidBody]; any other media
// type, or a charset other than UTF-8, is [ErrUnsupportedMediaType]. Content
// is never sniffed. The body is read through a limit of Limits.MaxBodyBytes
// and larger bodies fail with [ErrBodyTooLarge].
func ParseBody(contentType string, body io.Reader, root *Schema, opts ...Option) (*Query, error) {
	if root == nil {
		return nil, ErrMissingSchema
	}

	o := newOptions(opts)

	if strings.TrimSpace(contentType) == "" {
		return nil, query.QueryError(ErrInvalidBody, "missing Content-Type")
	}

	mediaType, mparams, err := mime.ParseMediaType(contentType)
	if err != nil {
		return nil, query.QueryError(ErrInvalidBody, "malformed Content-Type")
	}

	if cs, ok := mparams["charset"]; ok && !strings.EqualFold(cs, "utf-8") {
		return nil, query.QueryError(ErrUnsupportedMediaType, fmt.Sprintf("charset %q (only utf-8 is supported)", cs))
	}

	if mediaType != MediaTypeJSON && mediaType != MediaTypeForm {
		return nil, query.QueryError(ErrUnsupportedMediaType,
			fmt.Sprintf("%q (supported: %s)", mediaType, AcceptQuery))
	}

	data, err := readBody(body, o.limits.MaxBodyBytes)
	if err != nil {
		return nil, err
	}

	if mediaType == MediaTypeForm {
		values, err := url.ParseQuery(string(data))
		if err != nil {
			return nil, query.QueryError(ErrInvalidBody, "malformed form body: "+err.Error())
		}
		// Bodies are always strict: an unknown key is a client bug.
		return Parse(values, root, WithLimits(o.limits), Strict())
	}

	params, err := jsonParams(data, o.limits)
	if err != nil {
		return nil, err
	}

	return finish(params, root, o)
}

func readBody(r io.Reader, maxBytes int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if err != nil {
		return nil, query.QueryError(ErrInvalidBody, "cannot read body: "+err.Error())
	}
	if int64(len(data)) > maxBytes {
		return nil, query.QueryError(ErrBodyTooLarge, fmt.Sprintf("body exceeds %d bytes", maxBytes))
	}
	return data, nil
}

// HTTPStatus suggests the HTTP status code for an error returned by Parse,
// ParseRequest or ParseBody. method is the request method: for QUERY and POST
// a well-formed body that fails schema validation is 422 (Unprocessable
// Content, as RFC 10008 recommends); for GET it is 400. It returns 200 for a
// nil error and 500 for errors that did not come from Snorql.
func HTTPStatus(method string, err error) int {
	switch {
	case err == nil:
		return http.StatusOK
	case errors.Is(err, ErrBodyTooLarge):
		return http.StatusRequestEntityTooLarge
	case errors.Is(err, ErrUnsupportedMediaType):
		return http.StatusUnsupportedMediaType
	case errors.Is(err, ErrUnsupportedMethod):
		return http.StatusMethodNotAllowed
	case errors.Is(err, ErrMissingSchema):
		return http.StatusInternalServerError
	case isSyntaxError(err):
		return http.StatusBadRequest
	case isSnorqlError(err):
		if method == MethodQuery || method == http.MethodPost {
			return http.StatusUnprocessableEntity
		}
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}

var syntaxErrors = []error{
	ErrEmptyKey, ErrEmptySegment, ErrInvalidSyntax, ErrUnexpectedCharacter,
	ErrInvalidBody, ErrLimitExceeded, ErrUnknownParameter,
	ErrInvalidFields, ErrInvalidSort, ErrInvalidFilters, ErrInvalidGroupBy,
}

var validationErrors = []error{
	ErrInvalidPath, ErrUnknownField, ErrOperatorNotAllowed, ErrNestingTooDeep,
	ErrInvalidValue, ErrUnknownFilterNode, ErrUnknownGroupBy,
	ErrInvalidPopulate, ErrInvalidPagination, ErrInvalidAggregation,
}

func isSyntaxError(err error) bool { return matchesAny(err, syntaxErrors) }

func isSnorqlError(err error) bool { return matchesAny(err, validationErrors) }

func matchesAny(err error, targets []error) bool {
	for _, t := range targets {
		if errors.Is(err, t) {
			return true
		}
	}
	return false
}

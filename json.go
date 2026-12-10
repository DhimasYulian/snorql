package snorql

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/DhimasYulian/snorql/internal/query"
)

// jsonParams flattens a JSON query document into the same path/value params
// that the bracket syntax produces, so the build and validate stages are shared
// and a JSON body can never express anything the query string cannot:
//
//	{"filters":{"views":{"$gt":10}},"sort":["title:desc"]}
//
// is exactly
//
//	filters[views][$gt]=10&sort[0]=title:desc
//
// Objects become path segments, arrays become numeric indices, and strings,
// numbers (kept as their literal text, so integers never lose precision) and
// booleans become values. null is rejected.
//
// The decoder is driven token by token so Snorql enforces what encoding/json
// does not: duplicate object keys, nesting depth, element counts, valid UTF-8
// and no trailing data. It uses only encoding/json v1 so it works on every
// supported Go release; on Go 1.27+ encoding/json is backed by the faster v2
// implementation automatically.
func jsonParams(data []byte, limits Limits) ([]query.Param, error) {
	if !utf8.Valid(data) {
		return nil, bodyErr("body is not valid UTF-8")
	}

	f := &flattener{
		dec:    json.NewDecoder(bytes.NewReader(data)),
		limits: limits,
	}
	f.dec.UseNumber()

	tok, err := f.dec.Token()
	if err != nil {
		return nil, bodyErr("invalid JSON: " + err.Error())
	}
	if d, ok := tok.(json.Delim); !ok || d != '{' {
		return nil, bodyErr("body must be a JSON object")
	}

	if err := f.object(nil, 1); err != nil {
		return nil, err
	}

	if _, err := f.dec.Token(); !errors.Is(err, io.EOF) {
		return nil, bodyErr("unexpected data after the JSON object")
	}

	// Canonical order: sort exactly as the query-string path does (by the
	// bracket-form key), so a JSON body and its query-string twin produce an
	// identical Query regardless of the order of keys in the document.
	slices.SortStableFunc(f.params, func(a, b query.Param) int {
		return cmp.Compare(bracketKey(a.Path), bracketKey(b.Path))
	})

	return f.params, nil
}

// bracketKey renders a path as the query-string key it corresponds to.
func bracketKey(path []string) string {
	var sb strings.Builder
	for i, seg := range path {
		if i == 0 {
			sb.WriteString(seg)
			continue
		}
		sb.WriteByte('[')
		sb.WriteString(seg)
		sb.WriteByte(']')
	}
	return sb.String()
}

type flattener struct {
	dec    *json.Decoder
	limits Limits
	params []query.Param
}

func bodyErr(msg string) error { return query.QueryError(ErrInvalidBody, msg) }

func (f *flattener) add(path []string, value string) error {
	if len(f.params) >= f.limits.MaxParams {
		return query.QueryError(query.ErrLimitExceeded,
			fmt.Sprintf("too many values: max %d", f.limits.MaxParams))
	}
	if len(value) > f.limits.MaxValueLength {
		return query.PathError(query.ErrLimitExceeded, path,
			fmt.Sprintf("value length %d exceeds max %d", len(value), f.limits.MaxValueLength))
	}

	f.params = append(f.params, query.Param{Path: path, Value: value})
	return nil
}

func child(path []string, seg string) []string {
	out := make([]string, len(path)+1)
	copy(out, path)
	out[len(path)] = seg
	return out
}

// object consumes the members of an object whose '{' was already read.
func (f *flattener) object(path []string, depth int) error {
	if depth > f.limits.MaxPathDepth {
		return query.QueryError(query.ErrLimitExceeded,
			fmt.Sprintf("JSON nesting exceeds max depth %d", f.limits.MaxPathDepth))
	}

	seen := make(map[string]struct{})

	for f.dec.More() {
		tok, err := f.dec.Token()
		if err != nil {
			return bodyErr("invalid JSON: " + err.Error())
		}
		key, ok := tok.(string)
		if !ok {
			return bodyErr("object key must be a string")
		}

		if key == "" {
			return query.QueryError(ErrEmptySegment, "empty object key")
		}
		if len(key) > f.limits.MaxKeyLength {
			return query.QueryError(query.ErrLimitExceeded,
				fmt.Sprintf("key length %d exceeds max %d", len(key), f.limits.MaxKeyLength))
		}
		if _, dup := seen[key]; dup {
			return bodyErr(fmt.Sprintf("duplicate key %q", key))
		}
		seen[key] = struct{}{}

		if depth == 1 && !rootKeys[key] {
			return query.PathError(ErrUnknownParameter, []string{key}, "unknown parameter "+key)
		}

		if err := f.value(child(path, key), depth); err != nil {
			return err
		}
	}

	return f.closing('}')
}

// array consumes the elements of an array whose '[' was already read.
func (f *flattener) array(path []string, depth int) error {
	if depth > f.limits.MaxPathDepth {
		return query.QueryError(query.ErrLimitExceeded,
			fmt.Sprintf("JSON nesting exceeds max depth %d", f.limits.MaxPathDepth))
	}

	for i := 0; f.dec.More(); i++ {
		if err := f.value(child(path, strconv.Itoa(i)), depth); err != nil {
			return err
		}
	}

	return f.closing(']')
}

func (f *flattener) closing(want json.Delim) error {
	tok, err := f.dec.Token()
	if err != nil {
		return bodyErr("invalid JSON: " + err.Error())
	}
	if d, ok := tok.(json.Delim); !ok || d != want {
		return bodyErr("invalid JSON structure")
	}
	return nil
}

func (f *flattener) value(path []string, depth int) error {
	tok, err := f.dec.Token()
	if err != nil {
		return bodyErr("invalid JSON: " + err.Error())
	}

	switch t := tok.(type) {
	case json.Delim:
		if t == '{' {
			return f.object(path, depth+1)
		}
		return f.array(path, depth+1)

	case string:
		// encoding/json v1 silently turns lone surrogates and bad escapes
		// into U+FFFD; refuse them rather than query with altered text.
		if bytes.ContainsRune([]byte(t), utf8.RuneError) {
			return bodyErr("string contains an invalid character")
		}
		return f.add(path, t)

	case json.Number:
		return f.add(path, t.String())

	case bool:
		return f.add(path, strconv.FormatBool(t))

	case nil:
		return query.PathError(ErrInvalidBody, path, "null is not allowed")

	default:
		return bodyErr(fmt.Sprintf("unexpected JSON token %T", tok))
	}
}

package videosdk

import (
	"net/url"
	"strconv"
	"strings"
)

// qb accumulates query-string parameters, omitting nil pointers and empty
// strings — matching the wire behavior of the TypeScript SDK (arrays are
// comma-joined, blank values dropped).
type qb struct{ v url.Values }

func newQB() *qb { return &qb{v: url.Values{}} }

func (q *qb) str(key string, val *string) *qb {
	if val != nil && *val != "" {
		q.v.Set(key, *val)
	}
	return q
}

func (q *qb) strVal(key, val string) *qb {
	if val != "" {
		q.v.Set(key, val)
	}
	return q
}

func (q *qb) int(key string, val *int) *qb {
	if val != nil {
		q.v.Set(key, strconv.Itoa(*val))
	}
	return q
}

func (q *qb) intVal(key string, val int) *qb {
	q.v.Set(key, strconv.Itoa(val))
	return q
}

func (q *qb) int64(key string, val *int64) *qb {
	if val != nil {
		q.v.Set(key, strconv.FormatInt(*val, 10))
	}
	return q
}

func (q *qb) bool(key string, val *bool) *qb {
	if val != nil {
		q.v.Set(key, strconv.FormatBool(*val))
	}
	return q
}

// strs sets a comma-joined value for a list param (the format the API expects).
func (q *qb) strs(key string, vals []string) *qb {
	if len(vals) > 0 {
		q.v.Set(key, strings.Join(vals, ","))
	}
	return q
}

func (q *qb) values() url.Values { return q.v }

// derefEnum returns the string form of an optional string-typed enum, or "".
func derefEnum[T ~string](v *T) string {
	if v == nil {
		return ""
	}
	return string(*v)
}

// enumSlice converts a slice of string-typed enums to a plain []string.
func enumSlice[T ~string](vals []T) []string {
	if len(vals) == 0 {
		return nil
	}
	out := make([]string, len(vals))
	for i, v := range vals {
		out[i] = string(v)
	}
	return out
}

// strEmpty reports whether an optional string is unset or empty.
func strEmpty(p *string) bool { return p == nil || *p == "" }

// nilIfEmpty returns a pointer to s, or nil when s is empty (so it is omitted).
func nilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

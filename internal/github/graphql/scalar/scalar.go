// Package scalar holds the GraphQL scalars whose JSON GitHub spells in a way
// gqlgen's built-ins don't (bound in gqlgen.yml).
package scalar

import (
	"io"
	"math"
	"strconv"

	"github.com/99designs/gqlgen/graphql"
)

// Float is GraphQL's Float, written as GitHub writes one: a whole number with
// a ".0" (captured: Milestone.progressPercentage is 0.0, issues-graphql 153),
// where gqlgen's writes 0. The rest is the shortest text that reads back as
// the same number, as gqlgen's does.
type Float float64

// MarshalFloat writes f as GitHub does.
func MarshalFloat(f Float) graphql.Marshaler {
	return graphql.WriterFunc(func(w io.Writer) {
		v := float64(f)
		text := strconv.FormatFloat(v, 'f', -1, 64)
		if v == math.Trunc(v) && !math.IsInf(v, 0) {
			text = strconv.FormatFloat(v, 'f', 1, 64)
		}
		_, _ = io.WriteString(w, text)
	})
}

// UnmarshalFloat reads a Float as gqlgen does, from a JSON number, an
// integer or a string.
func UnmarshalFloat(v any) (Float, error) {
	f, err := graphql.UnmarshalFloat(v)
	return Float(f), err
}

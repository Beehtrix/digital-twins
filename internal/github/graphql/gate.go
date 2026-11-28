package graphql

import (
	"context"
	_ "embed"
	"fmt"
	"slices"
	"strings"

	gqlgen "github.com/99designs/gqlgen/graphql"
	"github.com/vektah/gqlparser/v2/ast"
)

// fields.txt lists the fields the twin implements, one schema coordinate
// (Type.field) per line, with the concrete object type: a field reached
// through an interface is listed on each type that implements it.
//
//go:embed fields.txt
var fieldsTxt string

func implementedFields() map[string]bool {
	implemented := map[string]bool{}
	for line := range strings.Lines(fieldsTxt) {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "#") {
			implemented[line] = true
		}
	}
	return implemented
}

// checkFields fails if an implemented field isn't an object type's field in
// the schema, so a typo or a schema refresh can't leave a field ungated.
func checkFields(schema *ast.Schema, implemented map[string]bool) error {
	var bad []string
	for coord := range implemented {
		typeName, field, ok := strings.Cut(coord, ".")
		def := schema.Types[typeName]
		if !ok || def == nil || def.Kind != ast.Object || def.Fields.ForName(field) == nil {
			bad = append(bad, coord)
		}
	}
	if len(bad) > 0 {
		slices.Sort(bad)
		return fmt.Errorf("%w: %s", ErrBadImplementedField, strings.Join(bad, ", "))
	}
	return nil
}

// gate answers "not implemented" for any field not in fields.txt. gqlgen runs
// field middleware for every field, including fields read straight from a
// model struct, so this is the one place that decides what's served.
type gate struct {
	implemented map[string]bool
}

func (g gate) around(ctx context.Context, next gqlgen.Resolver) (any, error) {
	fc := gqlgen.GetFieldContext(ctx)
	// Introspection (__schema, __type and the __Type... objects) is served in full.
	if strings.HasPrefix(fc.Object, "__") || strings.HasPrefix(fc.Field.Name, "__") ||
		g.implemented[fc.Object+"."+fc.Field.Name] {
		return next(ctx)
	}
	return nil, notImplemented(ctx)
}

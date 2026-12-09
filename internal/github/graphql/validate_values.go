package graphql

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

// literalOK says whether a literal (with any variables in it taken as
// fitting) is a value of type t. GitHub's own scalars (DateTime, URI,
// GitObjectID, ...) take any scalar literal here (believed: graphql-ruby
// calls each scalar's coercion, whose messages weren't captured).
func (v *validator) literalOK(val *ast.Value, t *ast.Type) bool {
	switch {
	case val.Kind == ast.Variable:
		return true
	case val.Kind == ast.NullValue:
		return !t.NonNull
	case t.Elem != nil:
		if val.Kind != ast.ListValue {
			return v.literalOK(val, t.Elem)
		}
		for _, item := range val.Children {
			if !v.literalOK(item.Value, t.Elem) {
				return false
			}
		}
		return true
	}
	def := v.schema.Types[t.NamedType]
	if def == nil {
		return true
	}
	switch def.Kind { //nolint:exhaustive // output types are never an argument's (default)
	case ast.Scalar:
		return scalarLiteralOK(def.Name, val)
	case ast.Enum:
		return val.Kind == ast.EnumValue && def.EnumValues.ForName(val.Raw) != nil
	case ast.InputObject:
		if val.Kind != ast.ObjectValue {
			return false
		}
		for _, child := range val.Children {
			f := def.Fields.ForName(child.Name)
			if f == nil || !v.literalOK(child.Value, f.Type) {
				return false
			}
		}
		for _, f := range def.Fields {
			if f.Type.NonNull && f.DefaultValue == nil && val.Children.ForName(f.Name) == nil {
				return false
			}
		}
		return true
	default:
		return false
	}
}

func scalarLiteralOK(name string, val *ast.Value) bool {
	switch name {
	case "Int":
		n, err := strconv.ParseInt(val.Raw, 10, 32)
		return val.Kind == ast.IntValue && err == nil && n >= math.MinInt32
	case "Float":
		return val.Kind == ast.IntValue || val.Kind == ast.FloatValue
	case "String":
		return val.Kind == ast.StringValue || val.Kind == ast.BlockValue
	case "Boolean":
		return val.Kind == ast.BooleanValue
	case "ID":
		return val.Kind == ast.StringValue || val.Kind == ast.BlockValue || val.Kind == ast.IntValue
	default:
		return val.Kind != ast.ListValue && val.Kind != ast.ObjectValue
	}
}

// printValue prints a literal as graphql-ruby's printer does: strings
// quoted, enums bare, lists and objects with ", " between items.
func printValue(val *ast.Value) string {
	switch val.Kind { //nolint:exhaustive // the other literals print as written (default)
	case ast.Variable:
		return "$" + val.Raw
	case ast.StringValue, ast.BlockValue:
		return graphQLString(val.Raw)
	case ast.NullValue:
		return "null"
	case ast.ListValue:
		items := make([]string, 0, len(val.Children))
		for _, c := range val.Children {
			items = append(items, printValue(c.Value))
		}
		return "[" + strings.Join(items, ", ") + "]"
	case ast.ObjectValue:
		fields := make([]string, 0, len(val.Children))
		for _, c := range val.Children {
			fields = append(fields, c.Name+": "+printValue(c.Value))
		}
		return "{" + strings.Join(fields, ", ") + "}"
	default:
		return val.Raw
	}
}

// graphQLString quotes a string as a GraphQL string literal.
func graphQLString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\t':
			b.WriteString(`\t`)
		case r == '\r':
			b.WriteString(`\r`)
		case r < 0x20:
			fmt.Fprintf(&b, `\u%04x`, r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// rubyInspect writes a JSON value as Ruby's inspect does, as graphql-ruby's
// messages quote values: "x", 5, nil, [1, 2], {"a" => 1}.
func rubyInspect(v any) string {
	switch v := v.(type) {
	case nil:
		return "nil"
	case string:
		return graphQLString(v)
	case json.Number:
		return v.String()
	case bool:
		return strconv.FormatBool(v)
	case []any:
		items := make([]string, 0, len(v))
		for _, item := range v {
			items = append(items, rubyInspect(item))
		}
		return "[" + strings.Join(items, ", ") + "]"
	case map[string]any:
		keys := sortedKeys(v)
		pairs := make([]string, 0, len(keys))
		for _, k := range keys {
			pairs = append(pairs, graphQLString(k)+" => "+rubyInspect(v[k]))
		}
		return "{" + strings.Join(pairs, ", ") + "}"
	default:
		return fmt.Sprint(v)
	}
}

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// coerceVariables checks the chosen operation's variables against their
// declared types as graphql-ruby does. Each variable that doesn't coerce is
// one error at its definition, with no path, carrying the value given and
// each problem's path inside it (captured, validation 056 and 058: missing,
// and 5 for String!). Believed, from graphql-ruby: the enum, input object
// and list explanations, and that a variable the operation doesn't declare
// is ignored.
func coerceVariables(schema *ast.Schema, op *ast.OperationDefinition, vars map[string]any) gqlerror.List {
	var errs gqlerror.List
	for _, d := range op.VariableDefinitions {
		if def := schema.Types[d.Type.Name()]; def == nil || !def.IsInputType() {
			continue
		}
		value, given := vars[d.Variable]
		if !given && d.DefaultValue != nil {
			continue
		}
		problems := coerce(schema, value, d.Type, []any{})
		if len(problems) == 0 {
			continue
		}
		errs = append(errs, &gqlerror.Error{
			Err:        ErrInvalidQuery,
			Message:    invalidValueMessage(d.Variable, d.Type.String(), problems),
			Locations:  []gqlerror.Location{{Line: d.Position.Line, Column: d.Position.Column}},
			Extensions: map[string]any{"value": value, "problems": problems},
		})
	}
	return errs
}

// runtimeEnumOrder is the order GitHub lists an enum's values in when it
// refuses one, for the enums where it isn't the schema's alphabetical order
// (captured: issues-graphql 95, a reaction's content, which is also the
// order of a subject's reaction groups).
var runtimeEnumOrder = map[string][]string{ //nolint:gochecknoglobals // a constant table
	"ReactionContent": {"THUMBS_UP", "THUMBS_DOWN", "LAUGH", "HOORAY", "CONFUSED", "HEART", "ROCKET", "EYES"},
}

// invalidValueMessage is graphql-ruby's message for a variable that doesn't
// coerce: a problem inside the value (an input object's field) is named after
// it, "for content (Expected ...)" (captured: issues-graphql 95); one of the
// whole value, such as an enum variable, is not.
func invalidValueMessage(name, typeName string, problems []map[string]any) string {
	msg := fmt.Sprintf("Variable $%s of type %s was provided invalid value", name, typeName)
	if len(problems) == 0 {
		return msg
	}
	if path, _ := problems[0]["path"].([]any); len(path) == 0 {
		return msg
	}
	parts := make([]string, len(problems))
	for i, p := range problems {
		path, _ := p["path"].([]any)
		segs := make([]string, len(path))
		for j, s := range path {
			segs[j] = fmt.Sprint(s)
		}
		parts[i] = fmt.Sprintf("%s (%v)", strings.Join(segs, "."), p["explanation"])
	}
	return msg + " for " + strings.Join(parts, ", ")
}

func problem(path []any, format string, args ...any) []map[string]any {
	return []map[string]any{{"path": slices.Clone(path), "explanation": fmt.Sprintf(format, args...)}}
}

func coerce(schema *ast.Schema, value any, t *ast.Type, path []any) []map[string]any {
	if value == nil {
		if t.NonNull {
			return problem(path, "Expected value to not be null")
		}
		return nil
	}
	if t.Elem != nil {
		items, ok := value.([]any)
		if !ok {
			return coerce(schema, value, t.Elem, path)
		}
		var out []map[string]any
		for i, item := range items {
			out = append(out, coerce(schema, item, t.Elem, append(slices.Clone(path), i))...)
		}
		return out
	}
	def := schema.Types[t.NamedType]
	switch def.Kind { //nolint:exhaustive // a variable's type is an input type (validated)
	case ast.Scalar:
		if !scalarInputOK(def.Name, value) {
			return problem(path, "Could not coerce value %s to %s", rubyInspect(value), def.Name)
		}
	case ast.Enum:
		if s, ok := value.(string); !ok || def.EnumValues.ForName(s) == nil {
			names := make([]string, 0, len(def.EnumValues))
			for _, e := range def.EnumValues {
				names = append(names, e.Name)
			}
			if order, ok := runtimeEnumOrder[def.Name]; ok && len(order) == len(names) {
				names = order
			}
			return problem(path, "Expected %s to be one of: %s", rubyInspect(value), strings.Join(names, ", "))
		}
	case ast.InputObject:
		return coerceInput(schema, value, def, path)
	default:
	}
	return nil
}

// coerceInput checks a JSON value for an input object: unknown fields
// first, then each of the type's fields in order.
func coerceInput(schema *ast.Schema, value any, def *ast.Definition, path []any) []map[string]any {
	m, ok := value.(map[string]any)
	if !ok {
		return problem(path, "Expected %s to be a key-value object.", rubyInspect(value))
	}
	var out []map[string]any
	for _, k := range sortedKeys(m) {
		if def.Fields.ForName(k) == nil {
			out = append(out, problem(append(slices.Clone(path), k), "Field is not defined on %s", def.Name)...)
		}
	}
	for _, f := range def.Fields {
		v, present := m[f.Name]
		switch {
		case present:
			out = append(out, coerce(schema, v, f.Type, append(slices.Clone(path), f.Name))...)
		case f.Type.NonNull && f.DefaultValue == nil:
			out = append(out, problem(append(slices.Clone(path), f.Name), "Expected value to not be null")...)
		}
	}
	return out
}

// scalarInputOK says whether a JSON value is an input for a built-in scalar.
// GitHub's own scalars take any JSON scalar here (believed).
func scalarInputOK(name string, value any) bool {
	switch name {
	case "String":
		_, ok := value.(string)
		return ok
	case "Int":
		n, ok := value.(json.Number)
		if !ok {
			return false
		}
		i, err := strconv.ParseInt(n.String(), 10, 32)
		return err == nil && i >= math.MinInt32
	case "Float":
		_, ok := value.(json.Number)
		return ok
	case "Boolean":
		_, ok := value.(bool)
		return ok
	case "ID":
		if _, ok := value.(string); ok {
			return true
		}
		n, ok := value.(json.Number)
		if !ok {
			return false
		}
		_, err := strconv.ParseInt(n.String(), 10, 64)
		return err == nil
	default:
		switch value.(type) {
		case []any, map[string]any:
			return false
		default:
			return true
		}
	}
}

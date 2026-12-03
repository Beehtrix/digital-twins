package graphql

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	gqlgen "github.com/99designs/gqlgen/graphql"
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/gqlerror"
	"github.com/vektah/gqlparser/v2/lexer"
	"github.com/vektah/gqlparser/v2/parser"
)

// GitHub validates queries with graphql-ruby; gqlgen validates with
// gqlparser, which follows graphql-js. They agree on what is valid (both
// follow the spec, on the same schema) but not on how they say it, so the
// twin checks a request itself first, in GitHub's words and shape, and only
// hands gqlgen one it accepts. gqlgen's own validation still runs after, as
// a backstop: anything it refuses that this didn't comes back in gqlgen's
// words, with its GRAPHQL_VALIDATION_FAILED code, which GitHub never sends.
//
// The order is GitHub's: the body (request.go), parsing (parse_errors.go),
// choosing the operation, static validation of the whole document, then the
// chosen operation's variables (validate_values.go). A static error has no
// data, a path that starts with its operation ("query Name", "query" when
// anonymous) or fragment ("fragment F"), extensions with a camelCase code
// and the rule's own fields, and locations. Every error is reported, in the
// order graphql-ruby's single pass finds them (believed beyond the captured
// pairs). See docs/graphql-codegen.md "Validation errors", which lists what
// is captured and what is believed.

// checkQuery returns GitHub's errors for a request that shouldn't run, or
// nil.
func checkQuery(schema *ast.Schema, p *gqlgen.RawParams) gqlerror.List {
	src := &ast.Source{Input: p.Query}
	doc, err := parser.ParseQuery(src)
	if err != nil {
		return gqlerror.List{parseError(src, err)}
	}
	op, errs := selectOperation(doc, p.OperationName)
	if errs != nil {
		return errs
	}
	if errs := validate(schema, doc, src); len(errs) > 0 {
		return errs
	}
	if op == nil {
		return nil // no operation at all: gqlgen says so
	}
	return coerceVariables(schema, op, p.Variables)
}

// selectOperation picks the operation to run before validating, as
// graphql-ruby does: by name, or the only one. Operations are told apart by
// name, so two of the same name with none given pass here and fail
// validation (captured, validation 064 and 066; 088 for an unknown name).
func selectOperation(doc *ast.QueryDocument, name string) (*ast.OperationDefinition, gqlerror.List) {
	if name != "" {
		if op := doc.Operations.ForName(name); op != nil {
			return op, nil
		}
		return nil, gqlerror.List{bodyError(fmt.Sprintf(msgNoOperation, name))}
	}
	var names []string
	for _, op := range doc.Operations {
		if !slices.Contains(names, op.Name) {
			names = append(names, op.Name)
		}
	}
	switch len(names) {
	case 0:
		return nil, nil
	case 1:
		return doc.Operations[0], nil
	default:
		return nil, gqlerror.List{bodyError(msgNeedOperation)}
	}
}

// GitHub's codes, extensions.code of a static validation error. Captured
// unless marked.
const (
	codeUndefinedField          = "undefinedField"
	codeArgumentNotAccepted     = "argumentNotAccepted"
	codeMissingArguments        = "missingRequiredArguments"
	codeArgumentLiterals        = "argumentLiteralsIncompatible"
	codeMissingInputAttribute   = "missingRequiredInputObjectAttribute"
	codeSelectionMismatch       = "selectionMismatch"
	codeUndefinedType           = "undefinedType"
	codeCannotSpread            = "cannotSpreadFragment"
	codeUseAndDefineFragment    = "useAndDefineFragment"
	codeInfiniteLoop            = "infiniteLoop"
	codeVariableNotDefined      = "variableNotDefined"
	codeVariableNotUsed         = "variableNotUsed"
	codeVariableMismatch        = "variableMismatch"
	codeUniqueOperations        = "uniquelyNamedOperations"
	codeFieldConflict           = "fieldConflict"
	codeUndefinedDirective      = "undefinedDirective"
	codeMissingSubscriptionRoot = "missingSubscriptionConfiguration"
	// Believed, from graphql-ruby's rules; never captured.
	codeFragmentNotComposite = "fragmentOnNonCompositeType"
	codeVariableInputType    = "variableRequiresValidType"
	codeDirectivePlacement   = "directiveCannotBeApplied"
	codeDirectiveUnique      = "directiveNotUniqueForLocation"
	codeArgumentUnique       = "argumentNotUnique"
	codeVariableUnique       = "variableNotUnique"
	codeFragmentUnique       = "fragmentNotUnique"
	codeMissingMutationRoot  = "missingMutationConfiguration"
)

// The kinds of thing that take arguments, as graphql-ruby names them in its
// messages and in typeName or className.
const (
	ownerField       = "Field"
	ownerDirective   = "Directive"
	ownerInputObject = "InputObject"
)

type validator struct {
	schema *ast.Schema
	doc    *ast.QueryDocument
	toks   []lexer.Token
	errs   gqlerror.List
	path   ast.Path
	// cur is the operation or fragment being walked.
	cur *definition
	// lastOp is the operation most recently walked.
	lastOp *ast.OperationDefinition
	// defs holds every operation's and fragment's, by root path element;
	// order holds them all in document order, duplicates too.
	defs  map[string]*definition
	order []*definition
}

// definition is what the walk collects about one operation or fragment.
type definition struct {
	op      *ast.OperationDefinition // nil for a fragment
	prior   *ast.OperationDefinition // a fragment: the operation before it in the document, if any
	usages  []varUsage
	spreads []spreadUse
}

// varUsage is one use of a variable: where, and what the argument it is
// given to expects there (want, nil for none).
type varUsage struct {
	name string
	pos  *ast.Position
	path ast.Path
	arg  argUse
	want *ast.Type
}

type spreadUse struct {
	spread *ast.FragmentSpread
	path   ast.Path
}

func validate(schema *ast.Schema, doc *ast.QueryDocument, src *ast.Source) gqlerror.List {
	v := &validator{schema: schema, doc: doc, toks: lexTokens(src), defs: map[string]*definition{}}
	type def struct {
		pos *ast.Position
		run func()
	}
	defs := make([]def, 0, len(doc.Operations)+len(doc.Fragments))
	for _, op := range doc.Operations {
		defs = append(defs, def{op.Position, func() { v.operation(op) }})
	}
	for _, f := range doc.Fragments {
		defs = append(defs, def{f.Position, func() { v.fragment(f) }})
	}
	slices.SortStableFunc(defs, func(a, b def) int { return cmp.Compare(a.pos.Start, b.pos.Start) })
	for _, d := range defs {
		d.run()
	}
	v.uniqueOperations()
	v.fragmentUse()
	// A fragment's variable uses are checked against the operation before it
	// in the document, once; before any operation, not at all (captured, card
	// 043: graphql-ruby checks them as it walks, against the operation it is in).
	for _, d := range v.order {
		if d.op == nil && d.prior != nil {
			for _, u := range d.usages {
				v.usage(d.prior, u)
			}
		}
	}
	for _, op := range doc.Operations {
		v.variableUse(op)
	}
	return v.errs
}

// add records an error at the current path.
func (v *validator) add(message string, ext map[string]any, at ...*ast.Position) {
	v.addAt(slices.Clone(v.path), message, ext, at...)
}

func (v *validator) addAt(path ast.Path, message string, ext map[string]any, at ...*ast.Position) {
	if path == nil {
		path = ast.Path{}
	}
	e := &gqlerror.Error{Err: ErrInvalidQuery, Message: message, Path: path, Extensions: ext}
	for _, p := range at {
		if p != nil {
			e.Locations = append(e.Locations, gqlerror.Location{Line: p.Line, Column: p.Column})
		}
	}
	v.errs = append(v.errs, e)
}

func (v *validator) push(name string) { v.path = append(v.path, ast.PathName(name)) }
func (v *validator) pop()             { v.path = v.path[:len(v.path)-1] }

// before is the position of the token before the one at p: the "..." of a
// fragment or the "@" of a directive, where graphql-ruby places them;
// gqlparser places them at the token after.
func (v *validator) before(p *ast.Position) *ast.Position {
	i := slices.IndexFunc(v.toks, func(t lexer.Token) bool { return t.Pos.Start == p.Start })
	if i <= 0 {
		return p
	}
	return &v.toks[i-1].Pos
}

func operationPath(op *ast.OperationDefinition) string {
	if op.Name == "" {
		return string(op.Operation)
	}
	return string(op.Operation) + " " + op.Name
}

func (v *validator) operation(op *ast.OperationDefinition) {
	root := operationPath(op)
	d := &definition{op: op}
	v.cur = d
	v.lastOp = op
	v.order = append(v.order, d)
	if _, dup := v.defs[root]; !dup {
		v.defs[root] = d
	}
	v.path = ast.Path{ast.PathName(root)}
	defer func() { v.path = nil }()
	v.variableDefinitions(op.VariableDefinitions)
	v.directives(op.Directives, ast.DirectiveLocation(strings.ToUpper(string(op.Operation))))
	var rootType *ast.Definition
	switch op.Operation {
	case ast.Query:
		rootType = v.schema.Query
	case ast.Mutation:
		rootType = v.schema.Mutation
		if rootType == nil {
			v.add("Schema is not configured for mutations", ext(codeMissingMutationRoot), op.Position)
			return
		}
	case ast.Subscription:
		rootType = v.schema.Subscription
		if rootType == nil {
			// GitHub has no subscriptions, and validates nothing under one
			// (captured, validation 076).
			v.add("Schema is not configured for subscriptions", ext(codeMissingSubscriptionRoot), op.Position)
			return
		}
	}
	v.selectionSet(op.SelectionSet, rootType)
}

func (v *validator) fragment(f *ast.FragmentDefinition) {
	root := "fragment " + f.Name
	d := &definition{prior: v.lastOp}
	v.cur = d
	v.order = append(v.order, d)
	if _, dup := v.defs[root]; !dup {
		v.defs[root] = d
	} else {
		v.add(fmt.Sprintf("Fragment name %q must be unique", f.Name), ext(codeFragmentUnique, "fragmentName", f.Name), f.Position)
	}
	v.path = ast.Path{ast.PathName(root)}
	defer func() { v.path = nil }()
	v.directives(f.Directives, ast.LocationFragmentDefinition)
	t := v.fragmentType(f.TypeCondition, f.Position)
	if t == nil {
		return
	}
	v.selectionSet(f.SelectionSet, t)
}

// fragmentType is the type a fragment applies to, or nil with an error.
func (v *validator) fragmentType(name string, at *ast.Position) *ast.Definition {
	t := v.schema.Types[name]
	switch {
	case t == nil:
		v.add(fmt.Sprintf("No such type %s, so it can't be a fragment condition", name), ext(codeUndefinedType, "typeName", name), at)
		return nil
	case !t.IsCompositeType():
		v.add(fmt.Sprintf("Invalid fragment on type %s (must be Union, Interface or Object)", name),
			ext(codeFragmentNotComposite, "typeName", name), at)
		return nil
	}
	return t
}

func (v *validator) variableDefinitions(defs ast.VariableDefinitionList) {
	var seen []string
	for _, d := range defs {
		if slices.Contains(seen, d.Variable) {
			v.add(fmt.Sprintf("There can only be one variable named %q", d.Variable), ext(codeVariableUnique, "variableName", d.Variable), d.Position)
			continue
		}
		seen = append(seen, d.Variable)
		v.directives(d.Directives, ast.LocationVariableDefinition)
		t := v.schema.Types[d.Type.Name()]
		switch {
		case t == nil:
			v.add(fmt.Sprintf("%s isn't a defined input type (on $%s)", d.Type.Name(), d.Variable),
				ext(codeVariableInputType, "typeName", d.Type.Name(), "variableName", d.Variable), d.Position)
		case !t.IsInputType():
			v.add(fmt.Sprintf("%s isn't a valid input type (on $%s)", d.Type.Name(), d.Variable),
				ext(codeVariableInputType, "typeName", d.Type.Name(), "variableName", d.Variable), d.Position)
		}
	}
}

func (v *validator) selectionSet(set ast.SelectionSet, parent *ast.Definition) {
	v.conflicts(set, parent)
	for _, sel := range set {
		switch s := sel.(type) {
		case *ast.Field:
			v.field(s, parent)
		case *ast.InlineFragment:
			v.inlineFragment(s, parent)
		case *ast.FragmentSpread:
			v.fragmentSpread(s, parent)
		}
	}
}

// typenameField is __typename, which every composite type has.
var typenameField = &ast.FieldDefinition{Name: "__typename", Type: ast.NonNullNamedType("String", nil)} //nolint:gochecknoglobals // a constant definition

func fieldDefinition(parent *ast.Definition, name string) *ast.FieldDefinition {
	if name == typenameField.Name {
		return typenameField
	}
	return parent.Fields.ForName(name)
}

func (v *validator) field(f *ast.Field, parent *ast.Definition) {
	v.push(f.Alias)
	defer v.pop()
	def := fieldDefinition(parent, f.Name)
	if def == nil {
		v.add(fmt.Sprintf("Field '%s' doesn't exist on type '%s'", f.Name, parent.Name),
			ext(codeUndefinedField, "typeName", parent.Name, "fieldName", f.Name), f.Position)
		return
	}
	t := v.schema.Types[def.Type.Name()]
	leaf := t == nil || t.IsLeafType()
	switch {
	case leaf && len(f.SelectionSet) > 0:
		kind := strings.ToLower(strings.Replace(string(t.Kind), "_", " ", 1))
		v.add(fmt.Sprintf("Selections can't be made on %ss (field '%s' returns %s but has selections [%s])", kind, f.Name, t.Name, selectionNames(f.SelectionSet)),
			ext(codeSelectionMismatch, "nodeName", "field '"+f.Name+"'", "typeName", t.Name), f.Position)
	case !leaf && len(f.SelectionSet) == 0:
		v.add(fmt.Sprintf("Field must have selections (field '%s' returns %s but has no selections. Did you mean '%s { ... }'?)", f.Name, t.Name, f.Name),
			ext(codeSelectionMismatch, "nodeName", "field '"+f.Name+"'", "typeName", t.Name), f.Position)
	}
	v.arguments(f.Arguments, def.Arguments, argOwner{kind: ownerField, name: f.Name, pos: f.Position})
	v.directives(f.Directives, ast.LocationField)
	if !leaf && len(f.SelectionSet) > 0 {
		v.selectionSet(f.SelectionSet, t)
	}
}

// selectionNames lists the selections under a leaf as graphql-ruby does.
func selectionNames(set ast.SelectionSet) string {
	names := make([]string, 0, len(set))
	for _, sel := range set {
		switch s := sel.(type) {
		case *ast.Field:
			names = append(names, `"`+s.Name+`"`)
		case *ast.FragmentSpread:
			names = append(names, `"`+s.Name+`"`)
		case *ast.InlineFragment:
			names = append(names, `"... on `+s.TypeCondition+` { ... }"`)
		}
	}
	return strings.Join(names, ", ")
}

func (v *validator) inlineFragment(f *ast.InlineFragment, parent *ast.Definition) {
	at := v.before(f.Position)
	name := "..."
	if f.TypeCondition != "" {
		name = "... on " + f.TypeCondition
	}
	v.push(name)
	defer v.pop()
	v.directives(f.Directives, ast.LocationInlineFragment)
	t := parent
	if f.TypeCondition != "" {
		if t = v.fragmentType(f.TypeCondition, at); t == nil {
			return
		}
		if !v.overlap(parent, t) {
			v.add(fmt.Sprintf("Fragment on %s can't be spread inside %s", t.Name, parent.Name),
				ext(codeCannotSpread, "typeName", t.Name, "fragmentName", "unknown", "parentName", parent.Name), at)
		}
	}
	v.selectionSet(f.SelectionSet, t)
}

func (v *validator) fragmentSpread(s *ast.FragmentSpread, parent *ast.Definition) {
	v.push("... " + s.Name)
	defer v.pop()
	v.cur.spreads = append(v.cur.spreads, spreadUse{spread: s, path: slices.Clone(v.path)})
	v.directives(s.Directives, ast.LocationFragmentSpread)
	f := v.doc.Fragments.ForName(s.Name)
	if f == nil {
		return // reported with the document's other fragment errors
	}
	if t := v.schema.Types[f.TypeCondition]; t != nil && t.IsCompositeType() && !v.overlap(parent, t) {
		v.add(fmt.Sprintf("Fragment %s on %s can't be spread inside %s", s.Name, t.Name, parent.Name),
			ext(codeCannotSpread, "typeName", t.Name, "fragmentName", s.Name, "parentName", parent.Name), v.before(s.Position))
	}
}

// overlap says whether some object type is both a and b.
func (v *validator) overlap(a, b *ast.Definition) bool {
	bs := v.possible(b)
	return slices.ContainsFunc(v.possible(a), func(n string) bool { return slices.Contains(bs, n) })
}

func (v *validator) possible(t *ast.Definition) []string {
	if t.Kind == ast.Object {
		return []string{t.Name}
	}
	var names []string
	for _, p := range v.schema.GetPossibleTypes(t) {
		names = append(names, p.Name)
	}
	return names
}

// argOwner is what arguments belong to: a field, a directive, or an input
// object (whose fields graphql-ruby treats as arguments).
type argOwner struct {
	kind, name string
	// pos is where an error about the owner's arguments is placed: the
	// field, the directive's "@", or the input object's "{".
	pos *ast.Position
}

func (v *validator) arguments(args ast.ArgumentList, defs ast.ArgumentDefinitionList, owner argOwner) {
	var missing []string
	for _, d := range defs {
		if d.Type.NonNull && d.DefaultValue == nil && args.ForName(d.Name) == nil {
			missing = append(missing, d.Name)
		}
	}
	if len(missing) > 0 {
		v.add(fmt.Sprintf("%s '%s' is missing required arguments: %s", owner.kind, owner.name, strings.Join(missing, ", ")),
			ext(codeMissingArguments, "className", owner.kind, "name", owner.name, "arguments", strings.Join(missing, ", ")), owner.pos)
	}
	var seen []string
	for _, a := range args {
		if slices.Contains(seen, a.Name) {
			v.add(fmt.Sprintf("There can be only one argument named %q", a.Name), ext(codeArgumentUnique, "name", a.Name), a.Position)
			continue
		}
		seen = append(seen, a.Name)
		d := defs.ForName(a.Name)
		v.push(a.Name)
		if d == nil {
			v.add(fmt.Sprintf("%s '%s' doesn't accept argument '%s'", owner.kind, owner.name, a.Name),
				ext(codeArgumentNotAccepted, "name", owner.name, "typeName", owner.kind, "argumentName", a.Name), a.Position)
		} else {
			v.argument(argUse{name: a.Name, pos: a.Position, typ: d.Type, hasDefault: d.DefaultValue != nil}, a.Value, owner)
		}
		v.pop()
	}
}

// argUse is an argument (or input object field) given a value.
type argUse struct {
	name       string
	pos        *ast.Position
	typ        *ast.Type
	hasDefault bool
}

// argument checks one argument's value. Errors inside it come first: an
// unknown or missing input object field, or a nested field's bad literal.
// Only if there are none is the literal as a whole checked, so one mistake
// gives one error (captured, validation 034 and 036).
func (v *validator) argument(a argUse, val *ast.Value, owner argOwner) {
	before := len(v.errs)
	v.value(a, val, a.typ)
	if val.Kind == ast.Variable || len(v.errs) > before || v.literalOK(val, a.typ) {
		return
	}
	v.add(fmt.Sprintf("Argument '%s' on %s '%s' has an invalid value (%s). Expected type '%s'.", a.name, owner.kind, owner.name, printValue(val), a.typ.String()),
		ext(codeArgumentLiterals, "typeName", owner.kind, "argumentName", a.name), owner.pos)
}

// value walks a value of type t given to argument a: variables, list items
// and input object fields.
func (v *validator) value(a argUse, val *ast.Value, t *ast.Type) {
	switch val.Kind { //nolint:exhaustive // scalar literals hold nothing to walk (default)
	case ast.Variable:
		v.variable(a, val, t)
	case ast.ListValue:
		elem := t
		if t.Elem != nil {
			elem = t.Elem
		}
		for _, item := range val.Children {
			v.value(a, item.Value, elem)
		}
	case ast.ObjectValue:
		def := v.schema.Types[t.Name()]
		if def == nil || def.Kind != ast.InputObject || t.Elem != nil {
			return
		}
		owner := argOwner{kind: ownerInputObject, name: def.Name, pos: val.Position}
		for _, f := range def.Fields {
			if f.Type.NonNull && f.DefaultValue == nil && val.Children.ForName(f.Name) == nil {
				v.push(f.Name)
				v.add(fmt.Sprintf("Argument '%s' on InputObject '%s' is required. Expected type %s", f.Name, def.Name, f.Type.String()),
					ext(codeMissingInputAttribute, "argumentName", f.Name, "argumentType", f.Type.String(), "inputObjectType", def.Name), val.Position)
				v.pop()
			}
		}
		for _, child := range val.Children {
			v.push(child.Name)
			if f := def.Fields.ForName(child.Name); f == nil {
				v.add(fmt.Sprintf("InputObject '%s' doesn't accept argument '%s'", def.Name, child.Name),
					ext(codeArgumentNotAccepted, "name", def.Name, "typeName", ownerInputObject, "argumentName", child.Name), child.Position)
			} else {
				v.argument(argUse{name: child.Name, pos: child.Position, typ: f.Type, hasDefault: f.DefaultValue != nil}, child.Value, owner)
			}
			v.pop()
		}
	default:
	}
}

// variable records a variable's use and, in an operation, checks it suits its
// position (usage). A fragment's uses are checked later, against each
// operation that reaches the fragment (variableUse).
func (v *validator) variable(a argUse, val *ast.Value, t *ast.Type) {
	u := varUsage{name: val.Raw, pos: val.Position, path: slices.Clone(v.path), arg: a, want: t}
	v.cur.usages = append(v.cur.usages, u)
	if v.cur.op != nil {
		v.usage(v.cur.op, u)
	}
}

// usage checks a variable's use against op's definition of it, with
// graphql-ruby's three mismatches (captured: type and nullability,
// validation 060 and 062), at the argument. A variable with a default other
// than null counts as non-null (as the spec's IsVariableUsageAllowed), and so
// does an argument with one. Believed: in a list, the variable is compared
// with the list's item type.
func (v *validator) usage(op *ast.OperationDefinition, u varUsage) {
	d := op.VariableDefinitions.ForName(u.name)
	if d == nil || u.want == nil || v.schema.Types[d.Type.Name()] == nil {
		return
	}
	varType, t, a := d.Type, u.want, u.arg
	if d.DefaultValue != nil && d.DefaultValue.Kind != ast.NullValue && !varType.NonNull {
		varType = &ast.Type{NamedType: varType.NamedType, Elem: varType.Elem, NonNull: true}
	}
	want := t
	if t == a.typ && a.hasDefault && t.NonNull {
		want = &ast.Type{NamedType: t.NamedType, Elem: t.Elem}
	}
	var problem string
	switch {
	case varType.Name() != want.Name():
		problem = "Type mismatch"
	case listDepth(varType) != listDepth(want):
		problem = "List dimension mismatch"
	case !nonNullMatch(want, varType):
		problem = "Nullability mismatch"
	default:
		return
	}
	v.addAt(u.path, fmt.Sprintf("%s on variable $%s and argument %s (%s / %s)", problem, u.name, a.name, varType.String(), t.String()),
		ext(codeVariableMismatch, "variableName", u.name, "typeName", varType.String(), "argumentName", a.name, "errorMessage", problem), a.pos)
}

func listDepth(t *ast.Type) int {
	if t.Elem == nil {
		return 0
	}
	return 1 + listDepth(t.Elem)
}

// nonNullMatch says whether a variable of type have may stand where want is
// expected, as far as non-null goes.
func nonNullMatch(want, have *ast.Type) bool {
	if want.NonNull && !have.NonNull {
		return false
	}
	if want.Elem != nil && have.Elem != nil {
		return nonNullMatch(want.Elem, have.Elem)
	}
	return true
}

func (v *validator) directives(list ast.DirectiveList, loc ast.DirectiveLocation) {
	var seen []string
	for _, d := range list {
		at := v.before(d.Position)
		def := v.schema.Directives[d.Name]
		if def == nil {
			v.add(fmt.Sprintf("Directive @%s is not defined", d.Name), ext(codeUndefinedDirective, "directiveName", d.Name), at)
			continue
		}
		if !slices.Contains(def.Locations, loc) {
			allowed := make([]string, 0, len(def.Locations))
			for _, l := range def.Locations {
				allowed = append(allowed, locationName(l))
			}
			v.add(fmt.Sprintf("'@%s' can't be applied to %s (allowed: %s)", d.Name, locationName(loc), strings.Join(allowed, ", ")),
				ext(codeDirectivePlacement, "targetName", locationTarget(loc), "name", d.Name), at)
			continue
		}
		if !def.IsRepeatable && slices.Contains(seen, d.Name) {
			v.add(fmt.Sprintf("The directive %q can only be used once at this location.", d.Name),
				ext(codeDirectiveUnique, "nodeName", locationTarget(loc), "directiveName", d.Name), at)
		}
		seen = append(seen, d.Name)
		v.arguments(d.Arguments, def.Arguments, argOwner{kind: ownerDirective, name: d.Name, pos: at})
	}
}

// locationName is graphql-ruby's plural for a directive location: FIELD is
// "fields", FRAGMENT_SPREAD "fragment spreads", QUERY "queries" (believed).
func locationName(l ast.DirectiveLocation) string {
	s := strings.ToLower(strings.ReplaceAll(string(l), "_", " "))
	if before, ok := strings.CutSuffix(s, "y"); ok {
		return before + "ies"
	}
	return s + "s"
}

// locationTarget is the kind of node a directive is on, as graphql-ruby's
// node classes name it (believed).
func locationTarget(l ast.DirectiveLocation) string {
	switch l { //nolint:exhaustive // the schema's locations never hold a query's directive (default)
	case ast.LocationQuery, ast.LocationMutation, ast.LocationSubscription:
		return "OperationDefinition"
	case ast.LocationField:
		return ownerField
	case ast.LocationFragmentSpread:
		return "FragmentSpread"
	case ast.LocationInlineFragment:
		return "InlineFragment"
	case ast.LocationFragmentDefinition:
		return "FragmentDefinition"
	case ast.LocationVariableDefinition:
		return "VariableDefinition"
	default:
		return string(l)
	}
}

// uniqueOperations reports each name given to more than one operation, once,
// at all of them (captured, validation 064). Believed: an anonymous
// operation among others.
func (v *validator) uniqueOperations() {
	byName := map[string][]*ast.Position{}
	var names []string
	for _, op := range v.doc.Operations {
		if _, ok := byName[op.Name]; !ok {
			names = append(names, op.Name)
		}
		byName[op.Name] = append(byName[op.Name], op.Position)
	}
	for _, name := range names {
		switch {
		case name == "" && len(v.doc.Operations) > 1:
			v.addAt(nil, "Operation name is required when multiple operations are present", ext(codeUniqueOperations), byName[name]...)
		case name != "" && len(byName[name]) > 1:
			v.addAt(nil, fmt.Sprintf("Operation name %q must be unique", name), ext(codeUniqueOperations, "operationName", name), byName[name]...)
		}
	}
}

// fragmentUse reports spreads of fragments that don't exist, fragments no
// operation uses, and fragments that spread themselves (captured,
// validation 046, 048 and 050; GitHub reports each fragment in a cycle).
func (v *validator) fragmentUse() {
	for _, d := range v.order {
		for _, s := range d.spreads {
			if v.doc.Fragments.ForName(s.spread.Name) == nil {
				v.addAt(s.path, fmt.Sprintf("Fragment %s was used, but not defined", s.spread.Name),
					ext(codeUseAndDefineFragment, "fragmentName", s.spread.Name), v.before(s.spread.Position))
			}
		}
	}
	used := map[string]bool{}
	for _, op := range v.doc.Operations {
		for _, name := range v.reachable(v.defs[operationPath(op)]) {
			used[name] = true
		}
	}
	for _, f := range v.doc.Fragments {
		if !used[f.Name] {
			v.addAt(ast.Path{ast.PathName("fragment " + f.Name)}, fmt.Sprintf("Fragment %s was defined, but not used", f.Name),
				ext(codeUseAndDefineFragment, "fragmentName", f.Name), f.Position)
		}
	}
	for _, f := range v.doc.Fragments {
		if slices.Contains(v.reachable(v.defs["fragment "+f.Name]), f.Name) {
			v.addAt(ast.Path{ast.PathName("fragment " + f.Name)}, fmt.Sprintf("Fragment %s contains an infinite loop", f.Name),
				ext(codeInfiniteLoop, "fragmentName", f.Name), f.Position)
		}
	}
}

// reachable lists the fragments a definition spreads, directly or through
// other fragments, each once.
func (v *validator) reachable(d *definition) []string {
	var seen []string
	var walk func(d *definition)
	walk = func(d *definition) {
		if d == nil {
			return
		}
		for _, s := range d.spreads {
			if slices.Contains(seen, s.spread.Name) || v.doc.Fragments.ForName(s.spread.Name) == nil {
				continue
			}
			seen = append(seen, s.spread.Name)
			walk(v.defs["fragment "+s.spread.Name])
		}
	}
	walk(d)
	return seen
}

// variableUse reports the variables an operation's fragments use where their
// type doesn't suit (usage), then the operation's variables that nothing
// uses, at the operation, and the variables it or its fragments use that it
// doesn't declare, at the last use (captured, validation 052 and 054).
// Believed: "anonymous query" names an operation with no name; a mismatch in
// a fragment is reported with the captured mismatch's words, at the
// argument in the fragment (path "fragment F", ...), once, against the
// operation before the fragment in the document (captured, card 043; see
// validate).
func (v *validator) variableUse(op *ast.OperationDefinition) {
	d := v.defs[operationPath(op)]
	if d == nil || d.op != op {
		return // a second operation of the same name
	}
	usages := slices.Clone(d.usages)
	for _, name := range v.reachable(d) {
		usages = append(usages, v.defs["fragment "+name].usages...)
	}
	by := op.Name
	if by == "" {
		by = "anonymous " + string(op.Operation)
	}
	for _, vd := range op.VariableDefinitions {
		if !slices.ContainsFunc(usages, func(u varUsage) bool { return u.name == vd.Variable }) {
			v.addAt(ast.Path{ast.PathName(operationPath(op))}, fmt.Sprintf("Variable $%s is declared by %s but not used", vd.Variable, by),
				ext(codeVariableNotUsed, "variableName", vd.Variable), op.Position)
		}
	}
	var undeclared []string
	last := map[string]varUsage{}
	for _, u := range usages {
		if op.VariableDefinitions.ForName(u.name) != nil {
			continue
		}
		if _, ok := last[u.name]; !ok {
			undeclared = append(undeclared, u.name)
		}
		last[u.name] = u
	}
	for _, name := range undeclared {
		u := last[name]
		v.addAt(u.path, fmt.Sprintf("Variable $%s is used by %s but not declared", name, by),
			ext(codeVariableNotDefined, "variableName", name), u.pos)
	}
}

// ext is an error's extensions: the code, then the rule's own fields as
// name-value pairs.
func ext(code string, kv ...string) map[string]any {
	m := map[string]any{"code": code}
	for i := 0; i+1 < len(kv); i += 2 {
		m[kv[i]] = kv[i+1]
	}
	return m
}

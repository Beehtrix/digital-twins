package graphql

import (
	"fmt"
	"slices"
	"strings"

	"github.com/vektah/gqlparser/v2/ast"
)

// graphql-ruby's FieldsWillMerge, as GitHub words it: two fields with one
// response name in a selection set must be the same field with the same
// arguments and return the same shape, unless their parents are different
// object types. Each response name with a conflict gets one error
// per kind, naming every distinct field (or argument list, or type) and
// located at every field involved, with an empty path (captured, validation
// 068: "Field 'x' has a field conflict: login or id?"). Believed: the
// argument and return-type wording, from graphql-ruby, never captured.

// conflictKinds are graphql-ruby's kinds of conflict, in the order it
// reports them.
var conflictKinds = []string{"field", "argument", "return_type"} //nolint:gochecknoglobals // a constant list

// mergeField is a field in a selection set, with the type it is selected on
// and the fragments it was spread through, outermost first.
type mergeField struct {
	node   *ast.Field
	parent *ast.Definition
	def    *ast.FieldDefinition
	via    []string
}

// conflict collects one response name's conflicts of one kind.
type conflict struct {
	kind, key string
	values    []string
	nodes     []*ast.Field
}

func (c *conflict) add(f *ast.Field, value string) {
	if !slices.Contains(c.values, value) {
		c.values = append(c.values, value)
	}
	if !slices.Contains(c.nodes, f) {
		c.nodes = append(c.nodes, f)
	}
}

type merger struct {
	v         *validator
	conflicts []*conflict
	// compared holds the pairs already compared, so fragments that spread
	// themselves (an error of their own) can't recurse forever.
	compared map[[2]*ast.Field]bool
}

// conflicts reports the conflicts among the fields one selection set merges,
// fragments included. A field's own selection set is checked when the walk
// reaches it; here, sub-selections are compared only between fields.
func (v *validator) conflicts(set ast.SelectionSet, parent *ast.Definition) {
	m := &merger{v: v, compared: map[[2]*ast.Field]bool{}}
	fields := v.collect(set, parent, nil, nil)
	for i, a := range fields {
		for _, b := range fields[i+1:] {
			if a.node.Alias == b.node.Alias {
				m.find(a, b, false)
			}
		}
	}
	for _, kind := range conflictKinds {
		for _, c := range m.conflicts {
			if c.kind != kind {
				continue
			}
			article := "a"
			if kind == "argument" {
				article = "an"
			}
			at := make([]*ast.Position, 0, len(c.nodes))
			for _, n := range c.nodes {
				at = append(at, n.Position)
			}
			joined := strings.Join(c.values, " or ")
			v.addAt(nil, fmt.Sprintf("Field '%s' has %s %s conflict: %s?", c.key, article, kind, joined),
				ext(codeFieldConflict, "fieldName", c.key, "conflicts", joined), at...)
		}
	}
}

// collect flattens a selection set into its fields, through inline
// fragments and fragment spreads (each fragment once), noting the spreads
// each came through after via.
func (v *validator) collect(set ast.SelectionSet, parent *ast.Definition, seen, via []string) []mergeField {
	var out []mergeField
	for _, sel := range set {
		switch s := sel.(type) {
		case *ast.Field:
			var def *ast.FieldDefinition
			if parent != nil {
				def = fieldDefinition(parent, s.Name)
			}
			out = append(out, mergeField{node: s, parent: parent, def: def, via: via})
		case *ast.InlineFragment:
			t := parent
			if s.TypeCondition != "" {
				t = v.schema.Types[s.TypeCondition]
			}
			out = append(out, v.collect(s.SelectionSet, t, seen, via)...)
		case *ast.FragmentSpread:
			f := v.doc.Fragments.ForName(s.Name)
			if f == nil || slices.Contains(seen, s.Name) {
				continue
			}
			seen = append(seen, s.Name)
			out = append(out, v.collect(f.SelectionSet, v.schema.Types[f.TypeCondition], seen, append(slices.Clip(via), s.Name))...)
		}
	}
	return out
}

func (m *merger) record(kind, key string, a, b *ast.Field, va, vb string) {
	i := slices.IndexFunc(m.conflicts, func(c *conflict) bool { return c.kind == kind && c.key == key })
	if i < 0 {
		m.conflicts = append(m.conflicts, &conflict{kind: kind, key: key})
		i = len(m.conflicts) - 1
	}
	m.conflicts[i].add(a, va)
	m.conflicts[i].add(b, vb)
}

// find compares two fields with the same response name. Two that came
// through the same fragment are both in its selection set, where the walk
// of the fragment's definition compares them, so they aren't compared again
// at each spread of it, and their conflict is reported once.
func (m *merger) find(a, b mergeField, exclusive bool) {
	if a.def == nil || b.def == nil || a.node == b.node || m.compared[[2]*ast.Field{a.node, b.node}] {
		return
	}
	if slices.ContainsFunc(a.via, func(f string) bool { return slices.Contains(b.via, f) }) {
		return
	}
	m.compared[[2]*ast.Field{a.node, b.node}] = true
	key := a.node.Alias
	exclusive = exclusive || (a.parent != b.parent && a.parent.Kind == ast.Object && b.parent.Kind == ast.Object)
	if !exclusive {
		// Two different fields, or one with different arguments, is the
		// conflict; their types aren't compared too (captured: login and id
		// give only a field conflict).
		if a.node.Name != b.node.Name {
			m.record("field", key, a.node, b.node, a.node.Name, b.node.Name)
			return
		}
		if pa, pb := printArguments(a.node.Arguments), printArguments(b.node.Arguments); pa != pb {
			m.record("argument", key, a.node, b.node, pa, pb)
			return
		}
	}
	// The return types are compared only under one parent: GitHub runs gh's
	// `...on User{name} ...on Team{name}` (String and String!), which the
	// spec's SameResponseShape refuses (believed, card 039).
	if !exclusive && m.v.typesConflict(a.def.Type, b.def.Type) {
		m.record("return_type", key, a.node, b.node, "`"+a.def.Type.String()+"`", "`"+b.def.Type.String()+"`")
		return
	}
	if len(a.node.SelectionSet) == 0 || len(b.node.SelectionSet) == 0 {
		return
	}
	subA := m.v.collect(a.node.SelectionSet, m.v.schema.Types[a.def.Type.Name()], nil, nil)
	subB := m.v.collect(b.node.SelectionSet, m.v.schema.Types[b.def.Type.Name()], nil, nil)
	for _, x := range subA {
		for _, y := range subB {
			if x.node.Alias == y.node.Alias {
				m.find(x, y, exclusive)
			}
		}
	}
}

// typesConflict is the spec's DoTypesConflict: lists and non-null must
// match, and leaf types must be the same type.
func (v *validator) typesConflict(a, b *ast.Type) bool {
	if a.NonNull != b.NonNull || (a.Elem == nil) != (b.Elem == nil) {
		return true
	}
	if a.Elem != nil {
		return v.typesConflict(a.Elem, b.Elem)
	}
	ta, tb := v.schema.Types[a.NamedType], v.schema.Types[b.NamedType]
	if ta == nil || tb == nil {
		return false
	}
	if ta.IsLeafType() || tb.IsLeafType() {
		return ta != tb
	}
	return false
}

// printArguments prints a field's arguments, sorted by name, as
// graphql-ruby serialises them in an argument conflict: `{first:"1"}`, the
// value quoted whatever its type (captured for an Int, card 043; a string,
// an enum, a list or a variable are believed to be quoted the same way).
func printArguments(args ast.ArgumentList) string {
	parts := make([]string, 0, len(args))
	for _, a := range args {
		v := printValue(a.Value)
		if a.Value.Kind == ast.StringValue || a.Value.Kind == ast.BlockValue {
			v = a.Value.Raw
		}
		parts = append(parts, a.Name+":"+graphQLString(v))
	}
	slices.Sort(parts)
	return "{" + strings.Join(parts, ", ") + "}"
}

package fidelity

import (
	"bytes"
	"encoding/json"
	"slices"

	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/formatter"
	"github.com/vektah/gqlparser/v2/parser"
)

// pruneQuery removes the fields at the given response paths (a GraphQL
// error's path, aliases and list indices included) from a query, and any
// selection left empty with them, and drops variables nothing uses any more.
// It answers false if the query doesn't parse, nothing was removed, or
// nothing is left to ask (every field asked for is unimplemented).
//
// The replay uses it when the twin answers NOT_IMPLEMENTED: a non-null field
// it doesn't implement (PullRequest.mergeStateStatus) nulls its whole parent,
// which would hide every implemented field beside it. Asking again without
// the unimplemented fields compares what a consumer asking only for those
// would get, and the pruned fields still count, as not implemented.
func pruneQuery(query string, paths [][]any) (string, bool) {
	doc, err := parser.ParseQuery(&ast.Source{Input: query})
	if err != nil {
		return "", false
	}
	removed := false
	for _, op := range doc.Operations {
		for _, p := range paths {
			var names []string
			for _, x := range p {
				if s, ok := x.(string); ok {
					names = append(names, s)
				}
			}
			if len(names) > 0 && prune(doc, &op.SelectionSet, names) {
				removed = true
			}
		}
	}
	if !removed || !slices.ContainsFunc(doc.Operations, func(op *ast.OperationDefinition) bool { return len(op.SelectionSet) > 0 }) {
		return "", false
	}
	for _, op := range doc.Operations {
		op.VariableDefinitions = slices.DeleteFunc(op.VariableDefinitions, func(v *ast.VariableDefinition) bool {
			return !usesVariable(doc, op.SelectionSet, v.Variable)
		})
	}
	var b bytes.Buffer
	formatter.NewFormatter(&b).FormatQueryDocument(doc)
	return b.String(), true
}

// prune removes the field at names (response keys) from set, looking through
// inline fragments and fragment spreads, and removes selections left empty.
func prune(doc *ast.QueryDocument, set *ast.SelectionSet, names []string) bool {
	removed := false
	keep := (*set)[:0]
	for _, sel := range *set {
		r, drop := pruneSelection(doc, sel, names)
		removed = removed || r
		if !drop {
			keep = append(keep, sel)
		}
	}
	*set = keep
	return removed
}

// pruneSelection prunes names from one selection: whether it removed
// anything, and whether the selection itself goes (it was the field named,
// or it's left empty).
func pruneSelection(doc *ast.QueryDocument, sel ast.Selection, names []string) (removed, drop bool) {
	inner := func(set *ast.SelectionSet, names []string) (bool, bool) {
		if !prune(doc, set, names) {
			return false, false
		}
		return true, len(*set) == 0
	}
	switch s := sel.(type) {
	case *ast.Field:
		key := s.Alias
		if key == "" {
			key = s.Name
		}
		switch {
		case key != names[0]:
			return false, false
		case len(names) == 1:
			return true, true
		}
		return inner(&s.SelectionSet, names[1:])
	case *ast.InlineFragment:
		return inner(&s.SelectionSet, names)
	case *ast.FragmentSpread:
		if f := doc.Fragments.ForName(s.Name); f != nil {
			return inner(&f.SelectionSet, names)
		}
	}
	return false, false
}

func usesVariable(doc *ast.QueryDocument, set ast.SelectionSet, name string) bool {
	for _, sel := range set {
		switch s := sel.(type) {
		case *ast.Field:
			for _, a := range s.Arguments {
				if valueUses(a.Value, name) {
					return true
				}
			}
			if usesVariable(doc, s.SelectionSet, name) {
				return true
			}
		case *ast.InlineFragment:
			if usesVariable(doc, s.SelectionSet, name) {
				return true
			}
		case *ast.FragmentSpread:
			if f := doc.Fragments.ForName(s.Name); f != nil && usesVariable(doc, f.SelectionSet, name) {
				return true
			}
		}
	}
	return false
}

func valueUses(v *ast.Value, name string) bool {
	if v == nil {
		return false
	}
	if v.Kind == ast.Variable && v.Raw == name {
		return true
	}
	for _, c := range v.Children {
		if valueUses(c.Value, name) {
			return true
		}
	}
	return false
}

// notImplementedPaths is the paths of a GraphQL response's NOT_IMPLEMENTED
// errors.
func notImplementedPaths(raw []byte) [][]any {
	var body struct {
		Errors []struct {
			Type string `json:"type"`
			Path []any  `json:"path"`
		} `json:"errors"`
	}
	if json.Unmarshal(raw, &body) != nil {
		return nil
	}
	var out [][]any
	for _, e := range body.Errors {
		if e.Type == typeNotImplemented && len(e.Path) > 0 {
			out = append(out, e.Path)
		}
	}
	return out
}

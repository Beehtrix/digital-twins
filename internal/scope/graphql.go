package scope

import (
	"bufio"
	_ "embed"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/parser"
)

//go:embed graphql.rules
var graphqlRules string

// Field is one field of an object type, or one mutation, and where the rules
// put it. Fields of the same milestone are what its capture must read and
// its implementation must resolve (internal/github/graphql/fields.txt).
type Field struct {
	Coord     string // "Type.field", the schema coordinate fields.txt uses
	Milestone int
	Status    Status
	Reason    string
}

type gqlRule struct {
	kind      string // type, field or mutation
	line      int
	milestone int
	status    Status
	globs     []string
	reason    string
	used      bool
}

// LoadFields reads GitHub's GraphQL schema under root and classifies every
// field of its object types, and every mutation. A field's milestone is the
// later of its type's and its return type's, so Repository.issues (a field of
// a milestone 1 type that returns milestone 2's Issue) is milestone 2's.
func LoadFields(root string) ([]Field, error) {
	raw, err := os.ReadFile(filepath.Join(root, "specs", "github", "schema.docs.graphql")) //nolint:gosec // G304: the pinned spec
	if err != nil {
		return nil, fmt.Errorf("scope: %w", err)
	}
	doc, perr := parser.ParseSchema(&ast.Source{Name: "schema.docs.graphql", Input: string(raw)})
	if perr != nil {
		return nil, fmt.Errorf("scope: %w", perr)
	}
	rules, err := parseGraphQLRules(graphqlRules)
	if err != nil {
		return nil, err
	}
	l := &gqlLoader{defs: map[string]*ast.Definition{}, rules: rules}
	for _, d := range doc.Definitions {
		l.defs[d.Name] = d
	}
	var out []Field
	for _, d := range doc.Definitions {
		if d.Kind != ast.Object || strings.HasPrefix(d.Name, "__") {
			continue
		}
		switch d.Name {
		case "Mutation":
			out = append(out, l.mutations(d)...)
		default:
			out = append(out, l.objectFields(d)...)
		}
	}
	for _, r := range rules {
		if !r.used {
			return nil, fmt.Errorf("%w: graphql.rules line %d: %s", ErrUnused, r.line, strings.Join(r.globs, " "))
		}
	}
	slices.SortStableFunc(out, func(a, b Field) int { return strings.Compare(a.Coord, b.Coord) })
	return out, nil
}

type gqlLoader struct {
	defs  map[string]*ast.Definition
	rules []*gqlRule
}

type verdict struct {
	milestone int
	status    Status
	reason    string
	assigned  bool
}

func (l *gqlLoader) lastRule(kind, name string) *gqlRule {
	var hit *gqlRule
	for _, r := range l.rules {
		if r.kind != kind {
			continue
		}
		for _, g := range r.globs {
			if ok, _ := path.Match(g, name); ok {
				r.used = true
				hit = r
			}
		}
	}
	return hit
}

// typeVerdict is what the rules say about a type, a Connection or an Edge
// taking its node type's; a scalar or an enum belongs to whoever returns it.
func (l *gqlLoader) typeVerdict(name string) verdict {
	d := l.defs[name]
	if d == nil || d.Kind == ast.Scalar || d.Kind == ast.Enum {
		return verdict{}
	}
	if r := l.lastRule("type", name); r != nil {
		return verdict{r.milestone, r.status, r.reason, true}
	}
	for _, suffix := range []string{"Connection", "Edge"} {
		if base, ok := strings.CutSuffix(name, suffix); ok && l.defs[base] != nil {
			return l.typeVerdict(base)
		}
	}
	if base, ok := strings.CutSuffix(name, "Payload"); ok {
		if r := l.lastRule("mutation", strings.ToLower(base[:1])+base[1:]); r != nil {
			return verdict{r.milestone, r.status, r.reason, true}
		}
	}
	return verdict{}
}

func (l *gqlLoader) objectFields(d *ast.Definition) []Field {
	tv := l.typeVerdict(d.Name)
	if !tv.assigned || tv.status == Out {
		return nil // an out type's fields are not listed one by one
	}
	out := make([]Field, 0, len(d.Fields))
	for _, f := range d.Fields {
		if strings.HasPrefix(f.Name, "__") {
			continue
		}
		coord := d.Name + "." + f.Name
		fld := Field{Coord: coord, Milestone: tv.milestone, Status: tv.status, Reason: tv.reason}
		switch r := l.lastRule("field", coord); {
		case r != nil:
			fld.Milestone, fld.Status, fld.Reason = r.milestone, r.status, r.reason
		case tv.status != In:
		case f.Directives.ForName("deprecated") != nil:
			fld.Status, fld.Reason = Out, deprecatedReason
		default:
			rv := l.typeVerdict(f.Type.Name())
			switch {
			case !rv.assigned:
				if rd := l.defs[f.Type.Name()]; rd != nil && rd.Kind != ast.Scalar && rd.Kind != ast.Enum {
					fld.Status, fld.Reason = Later, "returns "+f.Type.Name()+", which no milestone models"
				}
			case rv.status != In:
				fld.Status, fld.Reason = rv.status, "returns "+f.Type.Name()+": "+rv.reason
				fld.Milestone = max(fld.Milestone, rv.milestone)
			default:
				fld.Milestone = max(fld.Milestone, rv.milestone)
			}
		}
		out = append(out, fld)
	}
	return out
}

// mutations classifies the Mutation type's fields by the mutation rules; one
// no rule names is later, unscoped (milestone 0).
func (l *gqlLoader) mutations(d *ast.Definition) []Field {
	out := make([]Field, 0, len(d.Fields))
	for _, f := range d.Fields {
		fld := Field{Coord: "Mutation." + f.Name, Status: Later, Reason: "not in a milestone yet"}
		if r := l.lastRule("mutation", f.Name); r != nil {
			fld.Milestone, fld.Status, fld.Reason = r.milestone, r.status, r.reason
			if fld.Status == In && f.Directives.ForName("deprecated") != nil {
				fld.Status, fld.Reason = Out, deprecatedReason
			}
		}
		out = append(out, fld)
	}
	return out
}

func parseGraphQLRules(text string) ([]*gqlRule, error) {
	var rules []*gqlRule
	sc := bufio.NewScanner(strings.NewReader(text))
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		head, reason, _ := strings.Cut(line, "|")
		f := strings.Fields(head)
		if len(f) < 4 {
			return nil, fmt.Errorf("%w: graphql.rules line %d: %q", ErrRule, n, line)
		}
		m, err := strconv.Atoi(f[1])
		if err != nil || m < 1 || m > Milestones {
			return nil, fmt.Errorf("%w: graphql.rules line %d: milestone %q", ErrRule, n, f[1])
		}
		r := &gqlRule{kind: f[0], line: n, milestone: m, status: Status(f[2]), globs: f[3:], reason: strings.TrimSpace(reason)}
		if r.kind != "type" && r.kind != "field" && r.kind != "mutation" {
			return nil, fmt.Errorf("%w: graphql.rules line %d: kind %q", ErrRule, n, f[0])
		}
		if r.status != In && r.status != Out && r.status != Later {
			return nil, fmt.Errorf("%w: graphql.rules line %d: status %q", ErrRule, n, f[2])
		}
		if r.status != In && r.reason == "" {
			return nil, fmt.Errorf("%w: graphql.rules line %d", ErrNoReason, n)
		}
		rules = append(rules, r)
	}
	return rules, sc.Err() //nolint:wrapcheck // a scanner over a string
}

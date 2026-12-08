package main

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
)

var (
	ErrBadOverlayLine = errors.New("overlay.txt line is not `set property [after=name] {schema}`")
	ErrOverlayExists  = errors.New("overlay property is already in GitHub's schema")
)

// addition is one property overlay.txt adds to a schema of GitHub's
// description: one that GitHub sends but its pinned description doesn't
// have (captured).
type addition struct {
	set      string // a fields.txt set: a component, or a dotted path to an inline object
	property string
	after    string // the property it follows, or "" for the end
	schema   string // its JSON schema
}

// readOverlay reads overlay.txt: one `set property [after=name] {schema}`
// per line; blank lines and # comments are ignored (a schema holds no #).
func readOverlay(path string) ([]addition, error) {
	data, err := os.ReadFile(path) //nolint:gosec // G304: the path is a generator flag, not user input
	if err != nil {
		return nil, fmt.Errorf("read: %w", err)
	}
	var out []addition
	for n, line := range strings.Split(string(data), "\n") {
		line, _, _ = strings.Cut(line, "#")
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		head, schema, ok := strings.Cut(line, "{")
		words := strings.Fields(head)
		if !ok || len(words) < 2 || len(words) > 3 {
			return nil, fmt.Errorf("%w: line %d", ErrBadOverlayLine, n+1)
		}
		a := addition{set: words[0], property: words[1], schema: "{" + schema}
		if len(words) == 3 {
			if a.after, ok = strings.CutPrefix(words[2], "after="); !ok {
				return nil, fmt.Errorf("%w: line %d", ErrBadOverlayLine, n+1)
			}
		}
		out = append(out, a)
	}
	return out, nil
}

// applyOverlay adds each property to every version's description, before
// anything else reads them, so fields.txt can list it and the omitted table
// and the trim treat it as GitHub's own. It fails if GitHub's description
// already has the property (the overlay entry is then stale) or if after
// names no property.
func applyOverlay(docs []*object, adds []addition) error {
	for _, doc := range docs {
		for _, a := range adds {
			schema, err := resolveSet(doc, a.set)
			if err != nil {
				return fmt.Errorf("overlay %s: %w", a.set, err)
			}
			props, err := schema.child("properties")
			if err != nil {
				return fmt.Errorf("overlay %s: %w", a.set, err)
			}
			if _, ok := props.get(a.property); ok {
				return fmt.Errorf("%w: %s.%s", ErrOverlayExists, a.set, a.property)
			}
			v, err := decodeObject(strings.NewReader(a.schema))
			if err != nil {
				return fmt.Errorf("overlay %s.%s: %w", a.set, a.property, err)
			}
			at := len(props.keys)
			if a.after != "" {
				i := slices.Index(props.keys, a.after)
				if i < 0 {
					return fmt.Errorf("overlay %s after=%s: %w", a.set, a.after, ErrUnknownField)
				}
				at = i + 1
			}
			props.vals[a.property] = v
			props.keys = slices.Insert(props.keys, at, a.property)
		}
	}
	return nil
}

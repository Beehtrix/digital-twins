package main

import (
	"fmt"
	"slices"
	"strings"
)

// trim builds the description ogen generates from: the listed operations, the
// components they reach, no examples, and query parameters loosened to plain
// strings.
func trim(src *object, routes []route, ids []string) (*object, error) {
	for _, id := range ids {
		if !slices.ContainsFunc(routes, func(r route) bool { return r.id == id }) {
			return nil, fmt.Errorf("%w: %s", ErrUnknownOperation, id)
		}
	}
	walk(src, stripExamples)

	srcPaths, err := src.child("paths")
	if err != nil {
		return nil, err
	}
	paths := newObject()
	for _, r := range routes { // sorted by path, then method
		if !slices.Contains(ids, r.id) {
			continue
		}
		item, err := srcPaths.child(r.path)
		if err != nil {
			return nil, err
		}
		dst, err := pathItem(paths, item, r.path)
		if err != nil {
			return nil, err
		}
		m := strings.ToLower(r.method)
		op, _ := item.get(m)
		dst.set(m, op)
	}

	out := newObject()
	for _, k := range []string{"openapi", "info"} {
		v, _ := src.get(k)
		out.set(k, v)
	}
	out.set("paths", paths)
	components, err := reachable(src, paths)
	if err != nil {
		return nil, err
	}
	out.set("components", components)
	walk(out, loosenQuery)
	return out, nil
}

// pathItem returns the trimmed path item for path, creating it with the
// path-level parameters of the original.
func pathItem(paths, src *object, path string) (*object, error) {
	if v, ok := paths.get(path); ok {
		item, ok := v.(*object)
		if !ok {
			return nil, fmt.Errorf("%s: %w", path, ErrNotObject)
		}
		return item, nil
	}
	item := newObject()
	if params, ok := src.get("parameters"); ok {
		item.set("parameters", params)
	}
	paths.set(path, item)
	return item, nil
}

// reachable copies every component that from refers to, directly or through
// other components, sorted by section and name.
func reachable(src *object, from any) (*object, error) {
	srcComponents, err := src.child("components")
	if err != nil {
		return nil, err
	}
	out := newObject()
	queue := refs(from)
	seen := map[string]bool{}
	for len(queue) > 0 {
		ref := queue[0]
		queue = queue[1:]
		if seen[ref] {
			continue
		}
		seen[ref] = true
		section, name, err := splitRef(ref)
		if err != nil {
			return nil, err
		}
		srcSection, err := srcComponents.child(section)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", ref, err)
		}
		v, ok := srcSection.get(name)
		if !ok {
			return nil, fmt.Errorf("%w: %s doesn't exist", ErrBadRef, ref)
		}
		dst, ok := out.vals[section].(*object)
		if !ok {
			dst = newObject()
			out.set(section, dst)
		}
		dst.set(name, v)
		queue = append(queue, refs(v)...)
	}
	slices.Sort(out.keys)
	for _, section := range out.vals {
		if o, ok := section.(*object); ok {
			slices.Sort(o.keys)
		}
	}
	return out, nil
}

// refs lists the $ref targets inside v, in document order.
func refs(v any) []string {
	var out []string
	walk(v, func(o *object) {
		if ref := o.str("$ref"); ref != "" {
			out = append(out, ref)
		}
	})
	return out
}

func splitRef(ref string) (section, name string, err error) {
	rest, ok := strings.CutPrefix(ref, "#/components/")
	if !ok {
		return "", "", fmt.Errorf("%w: %s", ErrBadRef, ref)
	}
	section, name, ok = strings.Cut(rest, "/")
	if !ok || strings.Contains(name, "/") {
		return "", "", fmt.Errorf("%w: %s", ErrBadRef, ref)
	}
	name = strings.NewReplacer("~1", "/", "~0", "~").Replace(name)
	return section, name, nil
}

// walk calls fn on every object inside v, parents before children.
func walk(v any, fn func(*object)) {
	switch t := v.(type) {
	case *object:
		fn(t)
		for _, k := range t.keys {
			walk(t.vals[k], fn)
		}
	case []any:
		for _, e := range t {
			walk(e, fn)
		}
	}
}

// stripExamples drops OpenAPI example maps (media type and parameter
// "examples"). They are most of the description's size and ogen ignores them.
// The description is OpenAPI 3.0, where JSON Schema has no "examples" keyword.
func stripExamples(o *object) {
	if v, ok := o.get("examples"); ok {
		if _, isMap := v.(*object); isMap {
			o.del("examples")
		}
	}
}

// loosenQuery makes a query parameter a plain optional string. GitHub ignores
// malformed or out-of-range query values (observed 2026-11-29: per_page=abc,
// page=abc and type=bogus all return 200 with the defaults), so ogen must not
// reject them; handlers parse and default them the way GitHub does.
func loosenQuery(o *object) {
	if o.str("in") != "query" || o.str("name") == "" {
		return
	}
	if _, ok := o.get("schema"); !ok {
		return
	}
	schema := newObject()
	schema.set("type", "string")
	o.set("schema", schema)
	o.del("required")
}

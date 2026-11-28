package rest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/go-faster/jx"
)

// obj is a JSON object built in code: keys in the order they were set,
// values that encoding/json can write (strings, numbers, bools, nil for
// null, slices, other objs). A representation is built as an obj and then
// decoded into the generated type for its schema, which is the check that it
// fits: a key the type doesn't have, or a required one missing, fails.
//
// Presence matters on GitHub (a field absent for one viewer and null for
// another), so the builder only sets what the viewer gets, and nil is a null
// that is sent.
type obj struct {
	keys []string
	vals map[string]any
}

func newObj() *obj { return &obj{vals: map[string]any{}} }

// set adds or replaces a key and returns the object.
func (o *obj) set(key string, v any) *obj {
	if _, ok := o.vals[key]; !ok {
		o.keys = append(o.keys, key)
	}
	o.vals[key] = v
	return o
}

// setIf sets the key only if ok.
func (o *obj) setIf(ok bool, key string, v any) *obj {
	if ok {
		o.set(key, v)
	}
	return o
}

// MarshalJSON writes the keys in order.
func (o *obj) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, k := range o.keys {
		if i > 0 {
			b.WriteByte(',')
		}
		kb, err := json.Marshal(k)
		if err != nil {
			return nil, fmt.Errorf("encode key: %w", err)
		}
		b.Write(kb)
		b.WriteByte(':')
		vb, err := json.Marshal(o.vals[k])
		if err != nil {
			return nil, fmt.Errorf("encode %q: %w", k, err)
		}
		b.Write(vb)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

// coder is what ogen generates on every type.
type coder interface {
	Decode(*jx.Decoder) error
	Encode(*jx.Encoder)
}

// decodeInto decodes o into v, a pointer to a generated type, and fails
// (ErrRepresentation) if encoding v gives back anything different: a key the
// generated type dropped, a number or string it changed. So the body ogen
// sends is exactly the one built.
func decodeInto(o any, v coder) error {
	data, err := json.Marshal(o)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrRepresentation, err)
	}
	if err := v.Decode(jx.DecodeBytes(data)); err != nil {
		return fmt.Errorf("%w: %T: %w", ErrRepresentation, v, err)
	}
	e := jx.GetEncoder()
	defer jx.PutEncoder(e)
	v.Encode(e)
	if diff := diffJSON(data, e.Bytes()); diff != "" {
		return fmt.Errorf("%w: %T: %s", ErrRepresentation, v, diff)
	}
	return nil
}

// decodeAll is decodeInto for each of a list.
func decodeAll[T any, P interface {
	*T
	coder
}](objs []*obj) ([]T, error) {
	out := make([]T, len(objs))
	for i, o := range objs {
		if err := decodeInto(o, P(&out[i])); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// diffJSON describes how two JSON documents differ, or "" if they don't.
func diffJSON(want, got []byte) string {
	var w, g any
	if err := json.Unmarshal(want, &w); err != nil {
		return err.Error()
	}
	if err := json.Unmarshal(got, &g); err != nil {
		return err.Error()
	}
	if reflect.DeepEqual(w, g) {
		return ""
	}
	return strings.Join(diffPaths("", w, g), "; ")
}

func diffPaths(path string, want, got any) []string {
	wm, wok := want.(map[string]any)
	gm, gok := got.(map[string]any)
	if wok && gok {
		keys := make([]string, 0, len(wm)+len(gm))
		for k := range wm {
			keys = append(keys, k)
		}
		for k := range gm {
			if _, ok := wm[k]; !ok {
				keys = append(keys, k)
			}
		}
		slices.Sort(keys)
		var out []string
		for _, k := range keys {
			wv, inWant := wm[k]
			gv, inGot := gm[k]
			switch {
			case !inGot:
				out = append(out, path+k+" was dropped (not in the schema)")
			case !inWant:
				out = append(out, path+k+" appeared")
			default:
				out = append(out, diffPaths(path+k+".", wv, gv)...)
			}
		}
		return out
	}
	ws, wok := want.([]any)
	gs, gok := got.([]any)
	if wok && gok && len(ws) == len(gs) {
		var out []string
		for i := range ws {
			out = append(out, diffPaths(fmt.Sprintf("%s%d.", path, i), ws[i], gs[i])...)
		}
		return out
	}
	if reflect.DeepEqual(want, got) {
		return nil
	}
	return []string{fmt.Sprintf("%s changed from %v to %v", strings.TrimSuffix(path, "."), want, got)}
}

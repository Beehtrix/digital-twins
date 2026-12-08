package rest

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/jay-aye-see-kay/digital-twins/internal/github/rest/oas"
)

// TestObjEncodesAsEachValueDoes checks that MarshalJSON's one buffer writes
// the bytes encoding/json writes through every level (marshalEach), and that
// a value that doesn't encode fails with encoding/json's error.
func TestObjEncodesAsEachValueDoes(t *testing.T) {
	t.Parallel()
	owner := newObj().set("login", "a<b>&c  é\"\\").set("id", int64(1)<<60).set("site_admin", false)
	o := newObj().
		set("owner", owner).
		set("nil obj", (*obj)(nil)).
		set("nil objs", []*obj(nil)).
		set("objs", []*obj{owner, nil, newObj()}).
		set("empty objs", []*obj{}).
		set("anys", []any{owner, 1.5, nil, "x", []*obj{owner}}).
		set("strings", []string{"<", ">"}).
		set("map", map[string]any{"z": owner, "a": 1}).
		set("null", nil).
		set("deep", newObj().set("deeper", newObj().set("deepest", []*obj{owner})))
	want, err := json.Marshal(eachLevel{o})
	if err != nil {
		t.Fatal(err)
	}
	got, err := json.Marshal(o)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("one buffer:\n%s\nthrough each level:\n%s", got, want)
	}

	bad := newObj().set("ok", 1).set("inner", newObj().set("nan", math.NaN()))
	_, wantErr := json.Marshal(eachLevel{bad})
	_, gotErr := json.Marshal(bad)
	// eachLevel stands in for *obj in the error encoding/json writes.
	if wantErr == nil || fmt.Sprint(gotErr) != strings.ReplaceAll(fmt.Sprint(wantErr), "*rest.eachLevel", "*rest.obj") {
		t.Errorf("error %v, want %v", gotErr, wantErr)
	}
}

// eachLevel encodes an obj, and every obj inside it, with marshalEach.
type eachLevel struct{ o *obj }

func (e eachLevel) MarshalJSON() ([]byte, error) {
	c := newObj()
	for _, k := range e.o.keys {
		c.set(k, wrap(e.o.vals[k]))
	}
	return c.marshalEach()
}

func wrap(v any) any {
	switch v := v.(type) {
	case *obj:
		if v != nil {
			return eachLevel{v}
		}
	case []*obj:
		if v != nil {
			out := make([]any, len(v))
			for i, o := range v {
				out[i] = wrap(o)
			}
			return out
		}
	}
	return v
}

// TestSameJSONOnlyWhenUnmarshalAgrees checks that the canonical comparison
// answers "the same" only where reading both into Go values does, and leaves
// diffJSON's answer unchanged everywhere.
func TestSameJSONOnlyWhenUnmarshalAgrees(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		a, b string
		same bool // what sameJSON may say
	}{
		{`{"a":1,"b":[true,null,"x"]}`, `{"b":[true,null,"x"],"a":1}`, true},
		{`{"a":1.0}`, `{"a":1}`, true},
		{`{"a":-0}`, `{"a":0}`, true},
		{`{"a":12345678901234567890}`, `{"a":12345678901234567891}`, true}, // the same float64
		{`{"a":"<"}`, `{"a":"<"}`, true},
		{`{"a":1}`, `{"a":2}`, false},
		{`{"a":1}`, `{"a":1,"b":null}`, false},
		{`{"a":1e400}`, `{"a":1e401}`, false},                                     // Unmarshal fails on both
		{`{"a":1.7976931348623157e+308}`, `{"a":1.7976931348623157e+308}`, false}, // not decided here
		{`{"a":1,"a":2}`, `{"a":2}`, false},                                       // duplicates: the last wins
		{"{\"a\":\"\xff\"}", "{\"a\":\"\xfe\"}", false},                           // both read as U+FFFD
		{`[1,2]`, `[2,1]`, false},
	} {
		if got := sameJSON([]byte(c.a), []byte(c.b)); got && !c.same {
			t.Errorf("sameJSON(%s, %s) = true", c.a, c.b)
		} else if !got && c.same {
			t.Errorf("sameJSON(%s, %s) = false; it should decide this", c.a, c.b)
		}
		var a, b any
		errA, errB := json.Unmarshal([]byte(c.a), &a), json.Unmarshal([]byte(c.b), &b)
		if sameJSON([]byte(c.a), []byte(c.b)) && (errA != nil || errB != nil || !reflect.DeepEqual(a, b)) {
			t.Errorf("sameJSON(%s, %s) is true but Unmarshal reads %#v, %v and %#v, %v", c.a, c.b, a, errA, b, errB)
		}
	}
}

// TestDecodeIntoFailsOnWhatTheTypeChanges checks the representation check:
// a body that fits its type passes, and a key the type drops fails.
func TestDecodeIntoFailsOnWhatTheTypeChanges(t *testing.T) {
	t.Parallel()
	label := func() *obj {
		return newObj().set("id", int64(7)).set("node_id", "LA_x").set("url", "http://twin.test/repos/a/b/labels/bug").
			set("name", "bug").set("description", nil).set("color", "d73a4a").set("default", true).
			set("archived_at", nil).set("archived_by", nil)
	}
	var out oas.Label
	if err := decodeInto(label(), &out); err != nil {
		t.Errorf("a label that fits: %v", err)
	}
	err := decodeInto(label().set("unknown_key", 1), &out)
	if !errors.Is(err, ErrRepresentation) || !strings.Contains(err.Error(), "unknown_key was dropped (not in the schema)") {
		t.Errorf("a key the type drops: %v", err)
	}
}

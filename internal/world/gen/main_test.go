package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/jay-aye-see-kay/digital-twins/internal/story"
	"github.com/jay-aye-see-kay/digital-twins/internal/world"
)

func TestRunWritesTheBaseWorldAndTheStories(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	if err := run([]string{dir}); err != nil {
		t.Fatal(err)
	}
	check := func(path string, w *story.World) {
		t.Helper()
		got, err := os.ReadFile(path) //nolint:gosec // G304: a path in the test's own temporary directory
		if err != nil {
			t.Fatal(err)
		}
		want, err := w.JSONL()
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s isn't what its story tells", path)
		}
	}
	check(filepath.Join(dir, "base.jsonl"), world.Base())
	for _, s := range world.Stories() {
		w, err := world.Tell(s.Name)
		if err != nil {
			t.Fatal(err)
		}
		check(filepath.Join(dir, "stories", s.Name+".jsonl"), w)
	}
}

func TestRunNeedsOneArgument(t *testing.T) {
	t.Parallel()

	if err := run(nil); !errors.Is(err, ErrUsage) {
		t.Errorf("no arguments: %v, want ErrUsage", err)
	}
	if err := run([]string{"a", "b"}); !errors.Is(err, ErrUsage) {
		t.Errorf("two arguments: %v, want ErrUsage", err)
	}
}

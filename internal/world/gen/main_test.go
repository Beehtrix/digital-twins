package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/jay-aye-see-kay/digital-twins/internal/world"
)

func TestRunWritesTheBaseWorld(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "base.jsonl")
	if err := run([]string{path}); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path) //nolint:gosec // G304: a path in the test's own temporary directory
	if err != nil {
		t.Fatal(err)
	}
	want, err := world.Base().JSONL()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Error("the file isn't the base world")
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

package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// TestListsRejectDuplicates: operations.txt and fields.txt are union-merged
// (.gitattributes), so a line two branches both added is there twice, which
// the generator refuses, naming it, rather than generating from it.
func TestListsRejectDuplicates(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write := func(name, content string) string {
		t.Helper()
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	if _, err := readOperations(write("operations.txt", "# x\nrepos/get\nrepos/delete\nrepos/get\n")); !errors.Is(err, ErrDuplicate) {
		t.Errorf("operations.txt: %v, want ErrDuplicate", err)
	}
	if _, err := readFields(write("fields.txt", "repository: id name\nrepository: id\n")); !errors.Is(err, ErrDuplicate) {
		t.Errorf("fields.txt: %v, want ErrDuplicate", err)
	}
	if _, err := readOperations(write("ok.txt", "repos/get\nrepos/delete\n")); err != nil {
		t.Errorf("no duplicates: %v", err)
	}
}

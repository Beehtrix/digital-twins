package lab_test

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/jay-aye-see-kay/digital-twins/internal/fidelity/lab"
	"github.com/jay-aye-see-kay/digital-twins/internal/gitmodel"
)

// The lab tells without error, and the same way twice.
func TestTell(t *testing.T) {
	t.Parallel()
	a, err := lab.JSONL()
	if err != nil {
		t.Fatal(err)
	}
	b, err := lab.JSONL()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Fatal("the lab story told differently twice")
	}
}

// The diffs capture's big files have patches of exactly the sizes they're
// named for, so the capture brackets GitHub's cap where it means to.
func TestDiffPatchSizes(t *testing.T) {
	t.Parallel()
	sizes := map[string]int{}
	for _, f := range gitmodel.DiffTrees(lab.DiffBase(), lab.DiffHead()) {
		sizes[f.Path] = len(f.Patch())
		t.Logf("%-28s %-8s %-22s +%d -%d binary=%v patch=%d", f.Path, f.Status, f.PreviousPath, f.Additions, f.Deletions, f.Binary, len(f.Patch()))
	}
	for _, size := range lab.DiffPatchSizes() {
		if p := fmt.Sprintf("diffs/big/%06d.txt", size); sizes[p] != size {
			t.Errorf("%s: patch is %d bytes", p, sizes[p])
		}
	}
}

package lab_test

import (
	"bytes"
	"testing"

	"github.com/jay-aye-see-kay/digital-twins/internal/fidelity/lab"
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

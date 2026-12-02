package fidelity

import (
	"net/http"
	"strings"
	"testing"
)

// A text body (a pull request's diff or patch) is a string in the capture
// and compared as one, placeholders included.
func TestTextBody(t *testing.T) {
	sha := strings.Repeat("a", 40)
	rec := StepResponse{Status: http.StatusOK, Body: "From {{sha:1}} Mon Sep 17 00:00:00 2001\n"}
	for _, tc := range []struct {
		name, twin string
		divs       int
	}{
		{"the same", "From " + sha + " Mon Sep 17 00:00:00 2001\n", 0},
		{"different", "From " + sha + " Mon Sep 17 00:00:00 2001\n\n", 1},
	} {
		c := &comparison{b: newBinder(), stepAt: "step 001"}
		compareResponse(c, rec, answer{status: http.StatusOK, header: http.Header{}}, []byte(tc.twin), nil)
		if len(c.divs) != tc.divs {
			t.Errorf("%s: %v", tc.name, c.divs)
		}
	}
	// JSON where text was recorded is still a divergence.
	c := &comparison{b: newBinder(), stepAt: "step 001"}
	compareResponse(c, rec, answer{status: http.StatusOK, header: http.Header{}}, []byte(`{"a":1}`), nil)
	if len(c.divs) != 1 || c.divs[0].Kind != DivType {
		t.Errorf("JSON for text: %v", c.divs)
	}
}

package fidelity

import (
	"errors"
	"net/http"
	"testing"
)

// The twin writes api.github.com into its URLs (a redirect's Location), so
// the replay's client refuses any other host: it never calls GitHub.
func TestReplayStaysOffline(t *testing.T) {
	t.Parallel()
	called := false
	tr := twinOnly{host: "127.0.0.1:1", next: roundTripFunc(func(*http.Request) (*http.Response, error) {
		called = true
		return nil, nil //nolint:nilnil // never reached
	})}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://api.github.com/organizations/1/public_members/x", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := tr.RoundTrip(req)
	if resp != nil {
		_ = resp.Body.Close()
	}
	if !errors.Is(err, ErrOffline) || called {
		t.Errorf("RoundTrip = %v, called %v; want ErrOffline", err, called)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

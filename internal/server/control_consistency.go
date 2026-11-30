package server

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/consistdomain"
)

// A consistency setting is an event (docs/server.md), so POST only builds a
// consistency_set line and appends it as POST /_twin/events would.

// setConsistencyRequest is the settings to change, and optionally when: a
// time after the clock's now schedules the change.
type setConsistencyRequest struct {
	At *string `json:"at,omitempty"`
	consistdomain.ConsistencySet
}

func (c *control) setConsistency(w http.ResponseWriter, r *http.Request) {
	var req setConsistencyRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		fail(w, fmt.Errorf("%w: want consistency settings, such as {\"updated_at_delay\": 10, \"mergeable_delay\": 2}: %w", errBadRequest, err))
		return
	}
	c.appendLine(w, req.At, req.ConsistencySet)
}

func (c *control) consistency(w http.ResponseWriter, r *http.Request) {
	s, err := c.twin.Consistency(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, s)
}

package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/faultdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection"
)

// A fault rule is an event (docs/faults.md), so these endpoints only build the
// event's line and append it the way POST /_twin/events does: the same
// validation, statuses and answer. POST /_twin/events with a fault_scripted
// line is the same thing.

// scriptFaultRequest is a rule, and optionally when it starts: a time after
// the clock's now schedules it.
type scriptFaultRequest struct {
	At *string `json:"at,omitempty"`
	faultdomain.Rule
}

func (c *control) scriptFault(w http.ResponseWriter, r *http.Request) {
	var req scriptFaultRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		fail(w, fmt.Errorf("%w: want a fault rule, such as {\"method\": \"GET\", \"path\": \"/repos/{owner}/{repo}/pulls\", \"after\": 1, \"times\": 1, \"effect\": \"secondary_rate_limit\"}: %w", errBadRequest, err))
		return
	}
	c.appendLine(w, req.At, faultdomain.FaultScripted{Rule: req.Rule})
}

func (c *control) clearFaults(w http.ResponseWriter, _ *http.Request) {
	c.appendLine(w, nil, faultdomain.FaultsCleared{})
}

// appendLine appends one harness event through twin.Append, as a JSONL line.
func (c *control) appendLine(w http.ResponseWriter, at *string, p eventlog.Payload) {
	line := struct {
		At      *string          `json:"at,omitempty"`
		Actor   string           `json:"actor"`
		Type    eventlog.Type    `json:"type"`
		Payload eventlog.Payload `json:"payload"`
	}{at, orgdomain.HarnessActor, p.EventType(), p}
	raw, err := json.Marshal(line)
	if err != nil {
		fail(w, fmt.Errorf("encode event: %w", err))
		return
	}
	appended, _, err := c.twin.Append(bytes.NewReader(raw))
	if appended == nil {
		appended = []eventlog.Event{}
	}
	if err != nil {
		writeJSON(w, statusFor(err), appendJSON{Message: err.Error(), Appended: appended})
		return
	}
	writeJSON(w, http.StatusOK, appendJSON{Appended: appended})
}

type faultRuleJSON struct {
	ID int64  `json:"id"`
	At string `json:"at"`
	faultdomain.Rule
	Matched int64 `json:"matched"`
	Fired   int64 `json:"fired"`
}

func (c *control) faults(w http.ResponseWriter, r *http.Request) {
	rules, err := c.twin.Faults(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	out := make([]faultRuleJSON, 0, len(rules))
	for _, fr := range rules {
		out = append(out, faultRuleJSON{
			ID: fr.ID, At: projection.FormatTime(fr.At), Rule: fr.Rule.Rule,
			Matched: fr.Matched, Fired: fr.Fired,
		})
	}
	writeJSON(w, http.StatusOK, struct {
		Rules []faultRuleJSON `json:"rules"`
	}{out})
}

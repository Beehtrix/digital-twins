// Package ids derives the twin's identifiers deterministically.
//
// Database IDs come from the event sequence: the entity created by event N has
// database ID N, so ordering by ID is creation order (the tie-break GitHub
// uses). Node IDs are derived from a type and a database ID and never stored.
package ids

import (
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/jay-aye-see-kay/digital-twins/internal/msgpack"
)

// Kind is the type prefix of a node ID.
type Kind string

// Node ID prefixes. Believed from GitHub's "migrating global node IDs" doc;
// organisation, user and repository are confirmed by observation (see
// docs/domain.md). Bot and App are still believed.
const (
	Organization Kind = "O"
	User         Kind = "U"
	Repository   Kind = "R"
	Bot          Kind = "BOT"
	App          Kind = "A"
)

// ErrNodeID is wrapped by every error from ParseNode.
var ErrNodeID = errors.New("invalid node ID")

// ErrNodeTemplate is also wrapped when the ID decodes but isn't a [0, id]
// array, which GitHub answers with "Invalid global ID template" rather than
// the not-found message it gives an ID that doesn't decode at all (observed
// 2026-11-29 for [2, 5], believed for other shapes).
var ErrNodeTemplate = errors.New("invalid global ID template")

// Database returns the database ID of the entity created by the event with the
// given sequence number. It is the single place that decides the mapping, so a
// change (an offset, say) stays in one function.
func Database(seq int64) int64 { return seq }

// Node returns the node ID in GitHub's current format: the kind, an
// underscore, then URL-safe unpadded base64 of the MessagePack array
// [0, databaseID]. For example, database ID 362307611 as an organisation is
// "O_kgDOFZhgGw".
func Node(kind Kind, databaseID int64) string {
	// 0x92 is a two-element fixarray; the first element is the integer 0.
	buf := []byte{msgpack.Array2, 0x00}
	buf = msgpack.AppendUint(buf, uint64(databaseID)) //nolint:gosec // database IDs are positive sequence numbers
	return string(kind) + "_" + base64.RawURLEncoding.EncodeToString(buf)
}

// InvitationNode is the node ID of an organisation's invitation: "OI_" and
// URL-safe unpadded base64 of the MessagePack array [0, organisationID,
// invitationID] (observed 2026-11-29: "OI_kwDOFZhgG84E8dI_" is invitation
// 82956863 of the test org, 362307611; one invitation, so believed beyond it).
// It has no parser: nothing resolves an invitation by node ID.
func InvitationNode(orgID, invitationID int64) string {
	buf := []byte{msgpack.Array3, 0x00}
	buf = msgpack.AppendUint(buf, uint64(orgID))        //nolint:gosec // database IDs are positive sequence numbers
	buf = msgpack.AppendUint(buf, uint64(invitationID)) //nolint:gosec // database IDs are positive sequence numbers
	return "OI_" + base64.RawURLEncoding.EncodeToString(buf)
}

// ParseNode is the inverse of Node. It accepts only the current format.
func ParseNode(id string) (Kind, int64, error) {
	prefix, body, ok := strings.Cut(id, "_")
	if !ok || prefix == "" {
		return "", 0, fmt.Errorf("%w: %q has no kind prefix", ErrNodeID, id)
	}
	raw, err := base64.RawURLEncoding.DecodeString(body)
	if err != nil {
		return "", 0, fmt.Errorf("%w: %q: %w", ErrNodeID, id, err)
	}
	if len(raw) < 3 || raw[0] != msgpack.Array2 || raw[1] != 0x00 {
		return "", 0, fmt.Errorf("%w: %w: %q is not a [0, id] MessagePack array", ErrNodeID, ErrNodeTemplate, id)
	}
	n, rest, err := msgpack.ReadUint(raw[2:])
	if err != nil || len(rest) != 0 {
		return "", 0, fmt.Errorf("%w: %w: %q has a malformed integer", ErrNodeID, ErrNodeTemplate, id)
	}
	if n > math.MaxInt64 {
		return "", 0, fmt.Errorf("%w: %q is out of range", ErrNodeID, id)
	}
	return Kind(prefix), int64(n), nil
}

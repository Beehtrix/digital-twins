// Package ids derives the twin's identifiers deterministically.
//
// Database IDs come from the event sequence: the entity created by event N has
// database ID N, so ordering by ID is creation order (the tie-break GitHub
// uses). Node IDs are derived from a type and a database ID and never stored.
package ids

import (
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"strings"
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
	buf := []byte{0x92, 0x00}
	buf = appendUint(buf, uint64(databaseID)) //nolint:gosec // database IDs are positive sequence numbers
	return string(kind) + "_" + base64.RawURLEncoding.EncodeToString(buf)
}

// appendUint appends n as the shortest MessagePack unsigned integer.
func appendUint(buf []byte, n uint64) []byte {
	switch {
	case n < 1<<7:
		return append(buf, byte(n&0x7f))
	case n <= math.MaxUint8:
		return append(buf, 0xcc, byte(n&0xff))
	case n <= math.MaxUint16:
		return binary.BigEndian.AppendUint16(append(buf, 0xcd), uint16(n&math.MaxUint16))
	case n <= math.MaxUint32:
		return binary.BigEndian.AppendUint32(append(buf, 0xce), uint32(n&math.MaxUint32))
	default:
		return binary.BigEndian.AppendUint64(append(buf, 0xcf), n)
	}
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
	if len(raw) < 3 || raw[0] != 0x92 || raw[1] != 0x00 {
		return "", 0, fmt.Errorf("%w: %q is not a [0, id] MessagePack array", ErrNodeID, id)
	}
	n, rest, err := readUint(raw[2:])
	if err != nil || len(rest) != 0 {
		return "", 0, fmt.Errorf("%w: %q has a malformed integer", ErrNodeID, id)
	}
	if n > math.MaxInt64 {
		return "", 0, fmt.Errorf("%w: %q is out of range", ErrNodeID, id)
	}
	return Kind(prefix), int64(n), nil
}

func readUint(b []byte) (uint64, []byte, error) {
	widths := map[byte]int{0xcc: 1, 0xcd: 2, 0xce: 4, 0xcf: 8}
	if b[0] < 1<<7 {
		return uint64(b[0]), b[1:], nil
	}
	width, ok := widths[b[0]]
	if !ok || len(b) < 1+width {
		return 0, nil, ErrNodeID
	}
	var n uint64
	for _, c := range b[1 : 1+width] {
		n = n<<8 | uint64(c)
	}
	return n, b[1+width:], nil
}

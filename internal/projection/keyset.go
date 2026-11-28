package projection

import (
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ErrCursor means a cursor could not be decoded.
var ErrCursor = errors.New("invalid cursor")

// Cursor is an opaque keyset cursor: where a page ended, as the sort key and
// the row ID (AGENTS.md: not an offset, so pagination under change behaves
// like GitHub's and a consumer sees duplicates and gaps the same way). A
// listing orders by (Key, ID) and the next page continues strictly after (or,
// descending, before) the pair, so rows created or changed meanwhile move in
// and out of the pages that haven't been read yet.
type Cursor struct {
	// Sort names the ordering the cursor belongs to. A key is only meaningful
	// in its own ordering, so a listing rejects a cursor from another sort
	// (ErrCursor) instead of paging from a nonsense position.
	Sort string
	// Key is the sort key's value on the last row, as text. Timestamps are
	// stored as ISO 8601 with a Z, so they sort as text.
	Key string
	// ID is the last row's database ID, the tie-break.
	ID int64
}

// Encode returns the cursor as the string given to clients.
func (c Cursor) Encode() string {
	return base64.RawURLEncoding.EncodeToString([]byte(c.Sort + ":" + strconv.FormatInt(c.ID, 10) + ":" + c.Key))
}

// DecodeCursor parses what Encode made.
func DecodeCursor(s string) (Cursor, error) {
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return Cursor{}, fmt.Errorf("%w: %q", ErrCursor, s)
	}
	sort, rest, ok := strings.Cut(string(raw), ":")
	if !ok {
		return Cursor{}, fmt.Errorf("%w: %q", ErrCursor, s)
	}
	id, key, ok := strings.Cut(rest, ":")
	if !ok {
		return Cursor{}, fmt.Errorf("%w: %q", ErrCursor, s)
	}
	n, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return Cursor{}, fmt.Errorf("%w: %q", ErrCursor, s)
	}
	return Cursor{Sort: sort, Key: key, ID: n}, nil
}

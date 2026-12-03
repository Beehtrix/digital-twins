// Package agreement holds the metamorphic tests that the twin's GraphQL and
// REST APIs agree about the same world (card 012, docs/api-agreement.md).
//
// Both APIs render one projection, so for any viewer they must show the same
// entities with the same IDs, node IDs, URLs, timestamps, counts, order and
// permissions. The tests ask the real HTTP server (internal/server) over both
// APIs, as every kind of viewer, map each representation onto a common
// model (a fact per row), and compare. A difference nobody declared fails.
// The only non-test code is the format of the file the tests record for the
// mutation harness (cells.go, docs/mutation.md).
package agreement

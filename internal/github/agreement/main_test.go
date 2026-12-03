package agreement

import "testing"

// This package's own tests are the checks of the whole suite: coverage over
// every entity, which shard compares each entity, the viewer sample, the
// memo, each change step's own checks, and the tests that compare no entity.
// The entities are compared by the shards' packages (shards.go).
func TestMain(m *testing.M) { Main(m, "") }

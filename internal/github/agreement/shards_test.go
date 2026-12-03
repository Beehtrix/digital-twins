package agreement

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// TestEveryEntityIsInOneShard: each entity is compared by exactly one shard,
// every name a shard lists is an entity, and each shard has its package,
// shards/<name>, which runs it and nothing else. An entity in no shard would
// never be compared, and one in two would be compared twice and could pass
// in one and fail in the other.
func TestEveryEntityIsInOneShard(t *testing.T) {
	t.Parallel()
	in := map[string][]string{}
	for _, sh := range shards {
		if sh.name == "" || sh.name == packageName() {
			t.Errorf("shard %q: a shard needs a name of its own", sh.name)
		}
		for _, name := range sh.entities {
			in[name] = append(in[name], sh.name)
		}
	}
	for _, e := range allEntities() {
		switch got := in[e.name]; len(got) {
		case 0:
			t.Errorf("entity %q is in no shard, so nothing compares it: add it to one in shards.go", e.name)
		case 1:
		default:
			t.Errorf("entity %q is in %d shards (%s): it must be in one", e.name, len(got), strings.Join(got, ", "))
		}
		delete(in, e.name)
	}
	for name, sh := range in {
		t.Errorf("shard %s lists %q, which is no entity", strings.Join(sh, ", "), name)
	}

	// Each shard's package, and no package for a shard that isn't one.
	dirs, err := os.ReadDir("shards")
	if err != nil {
		t.Fatal(err)
	}
	var pkgs []string
	for _, d := range dirs {
		if d.IsDir() {
			pkgs = append(pkgs, d.Name())
		}
	}
	for _, sh := range shards {
		if !slices.Contains(pkgs, sh.name) {
			t.Errorf("shard %q has no package: add shards/%s (a copy of another shard's, naming it)", sh.name, sh.name)
			continue
		}
		src, err := os.ReadFile(filepath.Join("shards", sh.name, "agreement_test.go"))
		if err != nil {
			t.Error(err)
			continue
		}
		if want := "agreement.Main(m, " + strconv.Quote(sh.name) + ")"; !strings.Contains(string(src), want) {
			t.Errorf("shards/%s/agreement_test.go doesn't run its shard: want %s", sh.name, want)
		}
	}
	for _, p := range pkgs {
		if shardNamed(p) == nil {
			t.Errorf("shards/%s is a package for no shard in shards.go", p)
		}
	}
}

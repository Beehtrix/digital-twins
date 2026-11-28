package projection_test

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"testing"

	_ "modernc.org/sqlite" // the driver the projection uses

	"github.com/jay-aye-see-kay/digital-twins/internal/projection"
)

// items is ten rows, id 1 to 10, with a name that sorts backwards (j, i, ...).
func items(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	ctx := context.Background()
	if _, err := db.ExecContext(ctx, `CREATE TABLE items (id INTEGER PRIMARY KEY, name TEXT NOT NULL, grp TEXT NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 10; i++ {
		grp := "odd"
		if i%2 == 0 {
			grp = "even"
		}
		if _, err := db.ExecContext(ctx, `INSERT INTO items VALUES (?, ?, ?)`, i, string(rune('a'+10-i)), grp); err != nil {
			t.Fatal(err)
		}
	}
	return db
}

// spec lists the items, tagging each with the argument bound in the Select,
// so the count (which has no Select) must not receive it.
func spec(key string, page projection.PageArgs) projection.Spec[string] {
	return projection.Spec[string]{
		Select: "name || ?", SelectArgs: []any{"!"}, From: "FROM items",
		Where: []string{"grp = ?"}, Args: []any{"even"},
		Key: key, ID: "id", Page: page,
		Scan: func(scan func(dest ...any) error) (string, error) {
			var s string
			return s, scan(&s)
		},
	}
}

func TestPaginate(t *testing.T) {
	t.Parallel()

	ctx, db := context.Background(), items(t)
	run := func(s projection.Spec[string]) projection.Paged[string] {
		t.Helper()
		p, err := projection.Paginate(ctx, db, s)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	// Even IDs are 2, 4, 6, 8 and 10, whose names are i, g, e, c and a.
	all := run(spec("", projection.PageArgs{Size: 10}))
	if want := []string{"i!", "g!", "e!", "c!", "a!"}; !slices.Equal(all.Items, want) || all.Total != 5 || all.HasNext || all.HasPrevious {
		t.Errorf("by ID: %v total %d %+v", all.Items, all.Total, all.PageInfo)
	}
	// Ordered by name, the other way round from the ID.
	byName := run(spec("name", projection.PageArgs{Size: 2}))
	if want := []string{"a!", "c!"}; !slices.Equal(byName.Items, want) || !byName.HasNext || byName.Total != 5 {
		t.Errorf("by name: %v %+v", byName.Items, byName.PageInfo)
	}
	nextPage := spec("name", projection.PageArgs{Size: 2, After: byName.EndCursor})
	if next := run(nextPage); !slices.Equal(next.Items, []string{"e!", "g!"}) || !next.HasNext || !next.HasPrevious {
		t.Errorf("by name, next: %v %+v", next.Items, next.PageInfo)
	}
	d := spec("id", projection.PageArgs{Size: 2})
	d.Descending = true
	if got := run(d); !slices.Equal(got.Items, []string{"a!", "c!"}) {
		t.Errorf("descending by id: %v", got.Items)
	}

	// A cursor of the other shape is refused, and a size below zero.
	if _, err := projection.Paginate(ctx, db, spec("name", projection.PageArgs{Size: 1, After: all.EndCursor})); !errors.Is(err, projection.ErrCursor) {
		t.Errorf("an ID cursor for a keyed ordering: %v", err)
	}
	if _, err := projection.Paginate(ctx, db, spec("", projection.PageArgs{Size: 1, After: byName.EndCursor})); !errors.Is(err, projection.ErrCursor) {
		t.Errorf("a keyed cursor for the ID ordering: %v", err)
	}
	if _, err := projection.Paginate(ctx, db, spec("", projection.PageArgs{Size: -1})); !errors.Is(err, projection.ErrPageSize) {
		t.Errorf("negative size: %v", err)
	}
	checked := spec("name", projection.PageArgs{Size: 1, After: projection.Cursor{Key: "x", HasKey: true, ID: 1}.Encode()})
	checked.CheckKey = func(k string) bool { return k != "x" }
	if _, err := projection.Paginate(ctx, db, checked); !errors.Is(err, projection.ErrCursor) {
		t.Errorf("a key the ordering rejects: %v", err)
	}
	// The window is where the cursors say, whatever happened to their rows.
	gone := spec("", projection.PageArgs{Size: 10, After: projection.Cursor{ID: 5}.Encode()})
	if got := run(gone); !slices.Equal(got.Items, []string{"e!", "c!", "a!"}) {
		t.Errorf("after an ID with no row: %v", got.Items)
	}
}

func TestPaginateOffset(t *testing.T) {
	t.Parallel()

	ctx, db := context.Background(), items(t)
	run := func(s projection.Spec[string]) projection.Paged[string] {
		t.Helper()
		p, err := projection.Paginate(ctx, db, s)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	all := run(spec("", projection.PageArgs{Size: 10}))
	// REST pages: page 2 of 2 per page, and what it refuses.
	page2 := run(spec("", projection.PageArgs{Size: 2, Offset: 2}))
	if !slices.Equal(page2.Items, []string{"e!", "c!"}) || !page2.HasNext || !page2.HasPrevious || page2.Total != 5 {
		t.Errorf("offset page: %v %+v", page2.Items, page2.PageInfo)
	}
	if last := run(spec("", projection.PageArgs{Size: 2, Offset: 4})); !slices.Equal(last.Items, []string{"a!"}) || last.HasNext {
		t.Errorf("last offset page: %v %+v", last.Items, last.PageInfo)
	}
	for _, bad := range []projection.PageArgs{{Size: 1, Offset: -1}, {Size: 1, Offset: 1, Backward: true}, {Size: 1, Offset: 1, After: all.EndCursor}} {
		if _, err := projection.Paginate(ctx, db, spec("", bad)); !errors.Is(err, projection.ErrPageArgs) {
			t.Errorf("%+v: %v", bad, err)
		}
	}
}

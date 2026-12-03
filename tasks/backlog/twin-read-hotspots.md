# Twin read hotspots

Card 055 profiled the agreement tests and fixed the cheapest waste (a statement cache for reads, associations read once per read). What it left, by its share of the serial CPU of `go test -short ./internal/github/agreement/` (30 s at `-cpu 1`):

- **A review comment read again for every nested field** (about 11%). `reviewCommentResolver.comment` calls `ReviewCommentByID` for `reactions`, `pullRequest`, `pullRequestReview` and the rest, and each call finds the pull request, checks visibility, reads the comment's page and works out associations. A per-request memo (the gate already runs one field at a time) or a model that carries what the resolvers need would remove it.
- **gqlgen's goroutine per field** (most of the scheduler time once there is more than one P). The field gate runs fields one at a time anyway, so the goroutines only park and wake. gqlgen's `worker_limit`, or a dispatcher that runs fields in order, would need a regeneration (after card 054).
- **Ticks parse every statement** (about half of building a twin, so most of `twin.New`). The read side prepares once (`internal/projection/stmts.go`); the write side goes through `*sql.Tx`, so caching it needs a wrapping driver that keeps a connection's prepared statements, and must not reuse one that still has rows open.
- **REST's representation round trip** (`rest.decodeInto`, about 10%) checks every body against ogen's types. It is deliberate; if it stays this costly, a switch to run it only in tests is an option.
- **modernc's allocator lock**: every SQLite allocation takes one process-wide lock, which is why the agreement package runs best on about 6 Ps (`main_test.go`). Fewer statements per request is the lever; a newer modernc may also help.

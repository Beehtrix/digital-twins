# 015: Boundary story set

Depends on: 012, 013, 017

## Goal

Small targeted stories, layered on the base world, that put the twin (and its consumers) at the boundaries where syncs break.

## Context

See "Seeding" in [AGENTS.md](../../AGENTS.md) and the boundary list in the [initial brief](../../docs/initial-brief.md).

## In scope

- Page boundaries: exactly 100 and 101 items, top level and in nested connections.
- Sync window edges: PRs updated just either side of an edge; many updates in the same second.
- Backfill: PRs spread across hourly windows with empty windows between.
- Pagination under change: update an item on an earlier page mid-pagination.
- Commits with old author or committer dates.
- Each story with tests of the twin's behaviour through both APIs.

## Out of scope

- Running a real consumer against them (backlog: consumer end to end).

## Done when

- [x] Each story exists, is named, and has tests.
- [x] `mise run check` passes.

## Outcome

Built, described in [docs/base-world.md "Boundary stories"](../../docs/base-world.md#boundary-stories):

- **Six named stories** in `internal/world/stories.go`, each layered on the base world in a public `acme` repository of its own and dated after the one before, so `world.Tell(names...)` combines any of them: `page-edge-pulls` (`acme/pages`: 101 PRs, one closed, so exactly 100 open), `page-edge-nested` (`acme/nested`: PRs with exactly 100 and 101 commits, files, issue comments, reviews, threads, comments in a review and in a thread), `sync-window` (`acme/sync`: updates a second either side of an edge, five PRs bumped in one second out of ID order, five comments in one second), `backfill` (`acme/backfill`: PRs across hourly windows with three empty hours, a same-second pair at the start of an hour, and an update in an empty hour), `pagination-under-change` (`acme/churn`) and `old-commit-dates` (`acme/history`: author and committer dates from 2018 to 2021, one committed before it was authored, and a later push).
- **Generated seeds**: `mise run gen` now writes `internal/world/stories/<name>.jsonl` (the base world plus the story) beside `base.jsonl`. They are embedded as `world.StoryJSONL(name)` and checked by `TestStorySeedsAreCurrent`. The gen command now takes a directory.
- **Tests** (`internal/world/stories_test.go`): each story's seed is served over HTTP and read as a consumer reads it, through both APIs, following `rel="next"` and `endCursor`. They check page edges (no `Link` or `hasNextPage` on a page that is exactly full, a full page and one at 101, every nested connection, REST and GraphQL listing the same items in the same order), the 100 cap, `EXCESSIVE_PAGINATION`, `last: 100`, tie order in both directions with pages that split the tie, `since` at the edge, hourly buckets, pagination under change (control-plane appends between pages: keyed cursors and offset pages in PRs, comments and files), and commit dates, SHAs and `updatedAt` after old-dated pushes. Each assertion cites a capture or says "believed". Mutation checks: an off-by-one in `hasNextPage`, `rel="next"` on the last page, a cap of 30 and an ID tie-break that ignores the direction each fail the tests.

**New capture** (read-only, `scripts/capture/page-cap.sh`, `captures/20261129T125854Z-page-cap`, 6 files): `per_page` of 101 or 1000 is capped at 100, not the default 30, and the `Link` keeps `per_page` as sent. The twin already did this. `docs/raw-captures.md` records it, and corrects the `reads` note, which couldn't tell the two apart.

**Twin bugs found:** none at these boundaries. One thing in the story model: a commit with an author date and no committer takes the author's date as its committer date too (as `prdomain` documents). A story models a cherry-pick by setting `CommittedAt` explicitly.

**Believed, not captured:** the edge at exactly 100 (captured at page sizes 1 and 2, same arithmetic); REST pages being offsets under change (an earlier-page update makes a REST sync skip an item that GraphQL's keyed cursor doesn't); ID tie-break for `sort=created`. Both are listed in raw-captures' "Next captures".

**Not covered:** reactions at 100 and 101 (the base world's nine accounts allow at most 72 on one subject), labels and assignees at the edge.

**For later cards:** 020 can load a story's seed or `world.Tell` it, and reuse the HTTP helpers in `stories_helpers_test.go`. Its per-scenario stories can follow the same pattern: a named `world.Story` with its own repository, dated after the others. `page-cap` is a new capture for it to replay (read-only, outside the test org). 021 can use `pagination-under-change` to inject faults mid-pagination. 020 doesn't need to change and 021 is unaffected.

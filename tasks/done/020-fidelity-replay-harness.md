# 020: Fidelity replay harness

Depends on: 012, 013, 014

## Goal

Replay real GitHub's recorded answers against the twin and report where they differ, grouped by area, so the twin's fidelity score is a number we can produce rather than a claim.

## Context

AGENTS.md says the twin is judged by its fidelity score against real GitHub (see "Fidelity": record once, replay often, group divergences by root cause). Nothing measures that yet. The [raw captures](../../docs/raw-captures.md) in `captures/` are real GitHub exchanges from the test org, stored unnormalised for exactly this card. Building from them means the harness doesn't need the test org; recordings made with the org later go through the same pipeline.

The hard part is that a capture describes the `ghtwin-lab` world, not the base `acme` world. To replay it, the twin has to hold the same history: the scenario's notes say what each cause was, and its exchanges carry the logins, PR numbers and dates.

## In scope

- **Recording format.** A normalised, committed recording made from a capture: exchanges in order, with the cause (from the notes) attached to the reads that observe it. Write it down in a new doc and link it from AGENTS.md.
- **Normaliser.** Turns a capture into a recording. IDs, node IDs, ETags and timestamps are replaced by stable placeholders, so the replay compares formats (ISO 8601, `Z`, whole seconds), relations (`created_at` ≤ `updated_at`, "this cause bumped `updatedAt`") and order, not values. Headers that vary per request (request IDs, rate-limit counters, edge region) get their own rules. A capture is never edited; if one looks wrong, say so in the Outcome.
- **A story per replayed scenario.** A `internal/story` story that recreates the scenario's world and causes, with the clock stepped so the twin's times stand in the same relations as GitHub's.
- **Replay and compare.** Run each recording's requests against the twin (over HTTP, as a consumer would), compare the normalised responses, and report divergences with the scenario, the step and the path in the body or headers.
- **Report.** Per area (REST and GraphQL, then by domain or rule: visibility, bumps, ties, review decision, pagination, errors), how many comparisons agree, and the divergences grouped by likely root cause. A known divergence the twin can't fix yet (a "not implemented" field, a deferred rule) is declared with a reason, as the [agreement tests](../../docs/api-agreement.md) declare theirs, rather than hidden.
- **Start with `reads` and `ties`**, then `pr-bumps` and `review-decision`. Each scenario that passes its replay becomes a test in the suite; its rules move from "observed on the test org" to "known" in the domain docs.

## Out of scope

- Recording against GitHub, and the tool that applies a story to the test org (backlog: `scenario-recording-tool`, `first-fidelity-scenarios`).
- `bump-timing`, whose delayed path isn't modelled yet (backlog: `delayed-updatedat-bumps`). Declare it rather than replay it.
- Fixing every divergence found. Fix the cheap ones; put the rest in `backlog/` grouped by root cause.

## Done when

- [x] The recording format and normaliser are documented and tested.
- [x] At least `reads` and `ties` are recorded, replay as tests, and pass or declare each divergence with a reason.
- [x] A command (a `mise` task) prints the per-area report, needing no token.
- [x] `mise run check` passes.

## Outcome

Built, described in [docs/fidelity.md](../../docs/fidelity.md):

- **Normaliser and recordings** (`internal/fidelity`): captures become `recordings/<scenario>.jsonl`. IDs, node IDs and SHAs become numbered placeholders, timestamps become dense ranks (so ties stay ties), cursors are numbered, and per-request headers check only their format. The same placeholders go into requests, so a step that sends back GitHub's ID sends the twin's. `mise run gen` rewrites the recordings, and `TestRecordingsAreFresh` checks them.
- **Lab world** (`internal/fidelity/lab`): one story of `ghtwin-lab`, with a chapter per writing capture at GitHub's times. It is kept apart from `acme` rather than written as a `world.Story`, because it needs its own organisation, personas and dates. Writes the twin has no event for (deleting a label, editing a review body) are left out and declared.
- **Replay**: one fresh twin per recording, over HTTP, with a manual clock set to each step's `Date` through `/_twin/clock`. The binder enforces a bijection for IDs and keeps timestamps in GitHub's order. "Not implemented" (a REST 501, `X-Twin-Omitted-Fields`, GraphQL `NOT_IMPLEMENTED`) explains what lies under it. If GraphQL answers `NOT_IMPLEMENTED`, the replay asks again without the unimplemented fields, so a single non-null unimplemented field doesn't null out its whole parent.
- **Declarations** (`declarations.go`): 14 root causes, each with a reason and a backlog card. A declaration that explains nothing is stale and fails the test.
- **Commands**: `mise run fidelity` prints the report and fails on anything unexplained or stale. `go run ./cmd/fidelity diff SCENARIO [STEP]` is for diagnosis. `TestReplay` (about 2 s) runs the same check in `go test`.

**Scores**: reads 83.2%, ties 85.6%, pr-bumps 80.6%, review-decision 81.3%, edges 87.8%; 82.9% in total over 521 steps and 93,955 values, with 0 unexplained. Most of the remainder is not implemented (`issues/get`, `fields.txt` omissions) or headers that aren't modelled yet (rate limits, OAuth scopes, ETags).

**Twin fixes, each with a test**: GitHub's constant response headers (`internal/server/headers.go`: security headers, CORS, media type, `Vary`, a deterministic request ID); GraphQL `Int` variables decoded as numbers (they had failed with "float64 is not an int"); deleting the last comment of a body-less `COMMENTED` review now deletes the review (GitHub does this); `Organization.repositories` names itself in the `first`+`last` error (the recording corrects the doc); a cursor is ignored when no page is selected (`totalCount` alone).

**Backlog**, by root cause: conditional-requests, auto-init-commit-time, test-merge-commits, label-deletion-and-defaults, review-body-edits, spec-gaps (labels' `archived_at`), edge-error-headers and plan-derived-features are new. Existing cards (rate-limit-modelling, token-scopes, delayed-updatedat-bumps, mergeable-timing-toggles, graphql-validation-errors) now name their declarations.

**New capture** `edges` (`scripts/capture/edges.sh`, `sandbox-a` #6, closed, branch deleted): 101 comments, read at the 100 cap, with pagination under change. It settles three of 015's believed rules. The edge at exactly 100 behaves as the twin does. REST pages are offsets: a delete skips an item, and an edit under `sort=updated` skips one item and repeats another. GraphQL cursors are keysets with no gap. The third contradicts 015: on the repository-wide `issues/comments` list sorted by `created` or `updated`, same-second ties follow no rule (not ID order, not reversed by `direction`). This is declared, with nothing to copy. The per-PR list and GraphQL do break ties by ID.

**Captures**: none looked wrong. The `ties` capture's lagging sort key (steps 18 and 19) is real GitHub behaviour and is declared. `bump-timing` (out of scope) and `page-cap` (it reads `cli/cli`; `edges` covers the cap) are not replayed.

**Self-review by mutation**: an ID tie-break that ignores the direction gave 2,716 unexplained values (in reads, ties and pr-bumps), and a 404 turned into a 403 gave 26 status divergences. Both fail `TestReplay`.

**For later cards**: 021 can reuse the replay's comparison for fault shapes. A scenario can script a fault for a step and compare the twin's error with the captured one; the anonymous GraphQL 403 rate limit in `reads` is the first such shape. Once the delayed-bump and `mergeable` toggles exist, the replay can turn them on, and their declarations should then go stale. Later recordings made with the org go through the same normaliser.

**After review**: the declarations were too broad. One explained every timestamp order in `pr-bumps` and `review-decision`, and a reaction-bump mutant passed. Another explained every body divergence on the tie pages. Now a moment read again is a repeat, explained only when its first divergence is, so each lag is declared once, at the steps where it first shows. Lists reordered only among equal timestamps are compared item by item, after counting just the moves (`tie-order`). The reaction mutant now gives 21 unexplained values. A dropped item gives 1,618 and a wrong `author_association` 4 on the tie pages. The scores went from 82.9% to 84.3% (ties 86.7%, edges 93.5%), because reordered items are no longer counted as wrong in every field. 015's test and `docs/base-world.md` now call ID order on the repository-wide comment list the twin's choice.

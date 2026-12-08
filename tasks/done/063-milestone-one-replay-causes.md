# 063: Milestone 1's cross-cutting replay causes

Depends on: none

Needs test org: only to confirm the GraphQL error-column rule (a capture with a gated field on each of several lines, and two on one line). The rest is offline.

## Goal

The causes in `org-users` that aren't one operation's gap, and that `nothingToFix` doesn't allow, are fixed: a small number in a request no longer breaks the replay, the edge's error headers and GitHub's fields beyond its REST description are served, invitation timestamps have GitHub's format, and GraphQL error columns follow GitHub's rule. With this card done, what is left of milestone 1 in `mise run fidelity` is per operation.

## Context

Milestone 1 is at 100% when its block in `mise run fidelity` reads MET ([milestones-scope](../../docs/milestones-scope.md#how-a-milestone-is-scored)). Only the causes in `nothingToFix` (`internal/fidelity/milestones.go`) may remain; every other declared cause is work. `org-users` (`captures/20261203T131638Z-org-users`, [raw captures](../../docs/raw-captures.md#card-049-progress)) has five such causes that cut across operations, declared in `internal/fidelity/declarations_049_milestone1.go` and `declarations.go`:

| Cause | Values in `org-users` | What it is |
| --- | --- | --- |
| `causeSmallNumber` | 82 steps, 5,524 values | `per_page=1`, `per_page=3` and the like are normalised as database IDs because GitHub's first users have IDs 1 to 3, so the replay can't bind them |
| `causeEdge` | 35 | 401s, unknown routes, anonymous GraphQL and anonymous `/rate_limit` are answered by GitHub's edge with other headers (also in `reads`, `limits`, `media-types`, `root`) |
| `causeSpecGap` | 2 steps | an owner's `GET /orgs/{org}` has `secret_scanning_validity_checks_enabled`, which the pinned description lacks (also labels' `archived_at`, in pull request scenarios) |
| `causeInviteTime` | 3 steps (and `scopes`) | an invitation's `created_at` is `2026-11-28T23:54:52.000+11:00`: milliseconds and a local offset |
| `causeColumn` | 6 steps | an `INSUFFICIENT_SCOPES` error on a later line of a query has a column that looks like an offset from line 2, not the column on its line |

Backlog ideas folded in here (deleted): `capture-small-numbers`, `edge-error-headers`, `spec-gaps`, `graphql-error-columns`, and the invitation timestamp and `Link`-companion items of `rest-organisation-extras`.

## In scope

- **Small numbers.** The normaliser (`internal/fidelity/normalise.go`, `placeholder.go`) leaves the query parameters `per_page`, `page` and `since` alone, as the backlog idea preferred: they are never IDs. Path segments that really are IDs (`/user/1`, `organization-roles/1`, `/user/keys/1`) stay IDs: they bind once the lab tells the account or object (card 067 tells GitHub's first users; a key or role that doesn't exist is a 404 either way). Re-record the steps afterwards (`mise run gen`) and remove the 82-step declaration, or narrow it to the steps that are still unbound, each with its reason.
- **Edge headers.** The twin's 401s (missing or bad token), its unknown-route 404s, anonymous GraphQL's 403, and anonymous `GET /rate_limit` carry the headers the recordings show for each (`reads`, `limits`, `root`, `org-users`, `media-types`), not the API's constants. Remove the `causeEdge` declarations this fixes.
- **Fields beyond the description.** A small overlay on the trimmed REST description before ogen runs, each entry citing the capture that shows it: `secret_scanning_validity_checks_enabled` on an owner's organisation (false), `archived_at` on labels (null). See [REST codegen](../../docs/rest-codegen.md). Serve them, and remove `causeSpecGap` where it's fixed.
- **Invitation timestamps.** `created_at` on organisation and repository invitations in GitHub's format (milliseconds and the organisation's offset, as recorded). Decide where the offset comes from (the recordings show `+11:00`, Melbourne in summer: the inviter's or org's time zone, believed), write it down in [rest-organisation](../../docs/rest-organisation.md), and remove `causeInviteTime`.
- **GraphQL error columns**, believed from the six recorded errors: work out the rule that gives column 420 on line 5 from the recorded query text, apply it to `INSUFFICIENT_SCOPES` and validation errors alike, and say in [graphql-codegen](../../docs/graphql-codegen.md) or [graphql-organisation](../../docs/graphql-organisation.md) that it is believed. If no rule fits all six, leave the declaration and say so in the Outcome.
- `X-GitHub-Request-Id` and the other `Link`-header companions `rest-organisation-extras` listed: check what the replay says of them, and fix or declare.

## Out of scope

- Operation gaps (the other milestone 1 cards). `X-Accepted-GitHub-Permissions` (card 081, with the Apps).
- The flagged account, budgets and weak ETags: `nothingToFix` causes.

## Done when

- [x] `causeSmallNumber`, `causeEdge`, `causeSpecGap` and `causeInviteTime` have no declarations left in milestone 1's scenarios, or each that is left names why it can't be fixed.
- [x] `causeColumn` is fixed (believed), or left with its reason; the confirming capture is named under Needs test org.
- [x] No new unexplained divergence in any scenario, and `mise run verify` passes.

## Outcome

Done 2026-12-08, offline from `captures/` and the specs.

- **Small numbers.** The normaliser keeps `per_page` and `page` values, and a `since` that is a timestamp, as written, in paths and `Link` headers alike (`RecordingVersion` 5; recordings regenerated). A **numeric `since` is still an ID**, which departs from the card: on `/users?since=` and `/organizations?since=` it is a GitHub ID and has to bind like one. The declaration shrank from 82 steps to 32. Each of those 32 sends `1` in a path that really is an ID: `/user/1` (mojombo), `organization-roles/1`, `/user/keys/1` and `/user/ssh_signing_keys/1`. They bind once card 067 tells GitHub's first users. A key or role 1 that doesn't exist is a 404 either way.
- **Edge headers.** `internal/github/edge` marks a response as answered by one of GitHub's front ends, and `internal/server/headers.go` then sends that front's constants. The edge answers every `Bad credentials` 401, every `Requires authentication` 401 except anonymous `GET /user/repos`'s (the API answers that one), and unknown-route 404s. Varnish answers anonymous GraphQL's 403, and fasthttp answers anonymous `GET /rate_limit`. Every `causeEdge` declaration is gone, along with the cause, and so is `causeBudgets`' anonymous-GraphQL declaration in `issues-graphql`, which this fixed. The fronts are documented in [server](../../docs/server.md).
- **Fields beyond the description.** `internal/github/rest/overlay.txt`, read by `gen` (`gen/overlay.go`, and in mise's `gen:rest` sources), adds properties to every version's description before anything reads it, each entry citing its captures. `gen` fails if GitHub's description gains a property itself, so an entry can't outlive the gap. Two fields are now served:
  - `secret_scanning_validity_checks_enabled`, sent only to an owner, as `false`: a documented constant, since there is no secret scanning;
  - `archived_at` on an issue's or pull request's labels. The `label` component already had `archived_at`, so it now serves `archived_at` and `archived_by`, both null. `causeSpecGap` is gone. [REST codegen](../../docs/rest-codegen.md#overlay) documents the overlay.
- **Invitation timestamps.** An organisation invitation's `created_at` has milliseconds and `Australia/Melbourne`'s offset. `time/tzdata` is embedded, so this holds on any host. The offset rule is believed: the zone is the viewer's or the inviter's profile zone, which were the same person in every capture. Repository invitations stay `Z`, as captured (`org-reads` 057). That narrows the card, which named both. `causeInviteTime` is gone. The confirming capture: an invitations list read by a second owner whose profile time zone differs. Documented in [REST organisation](../../docs/rest-organisation.md).
- **GraphQL error columns.** No rule fits, so the declaration stays, with a new reason.
  - In the six steps, the wrong columns are the field's 1-based offset from the start of the query: 420, 301 and 296.
  - In the same responses, the line-2 error has its true column 3.
  - In `org-reads` 052–054, fields on line 3 have their true columns. The confirming capture, written in [GraphQL organisation](../../docs/graphql-organisation.md#what-is-observed-what-is-believed): one query with a scope-gated field on each of lines 2 to 5, the same field twice on one line, and a `FORBIDDEN` field on line 3 with and without an error before it, each at two and at eight spaces of indent.
- **`Link` companions.** `X-GitHub-Request-Id` and `X-OAuth-Scopes` already matched. The only `X-Accepted-OAuth-Scopes` divergences are on unimplemented operations. No recording has `X-Accepted-GitHub-Permissions`; that goes to card 081, as the card said.
- **Tests.** I added tests for the fronts' headers (`TestGitHubHeaders`) and the normaliser's page parameters (`TestNormalise`). Agreement: the new label and organisation fields are declared REST-only, as documented constants. The suite's selection, sampling and skips are unchanged, so no mutants run.
- **Fidelity, milestone 1:**
  - before: 157,035 compared, 40,598 matched, 110,277 not implemented, 5,694 fixable, 466 nothing to fix, 0 unexplained;
  - after: 156,998 compared, 43,680 matched, 111,594 not implemented, 1,258 fixable, 466 nothing to fix, 0 unexplained;
  - not MET.
- **Checks.** `MISE_DISABLE_TOOLS=gh mise run check` fails only in `TestGhCLI` and `TestGhDifferential` (gh 2.106.0 against the pinned 2.105.0, known). Run by hand: gen, `golangci-lint fmt`, `go mod tidy`, golangci-lint (0 issues) and oxfmt all pass, and `mise run fidelity` exits 0.

For later cards:

- **067** says this card stops `since` being an ID. A numeric `since` still is one, and it binds once the lab tells GitHub's first users.
- **081**: an App installation's `created_at` and `updated_at` are local timestamps too (`org-users` 023). `localTimestamp` in `rep_account.go` does this.
- **064**: anonymous `/rate_limit` now carries fasthttp's headers.

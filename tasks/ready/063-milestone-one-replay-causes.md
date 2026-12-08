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

- [ ] `causeSmallNumber`, `causeEdge`, `causeSpecGap` and `causeInviteTime` have no declarations left in milestone 1's scenarios, or each that is left names why it can't be fixed.
- [ ] `causeColumn` is fixed (believed), or left with its reason; the confirming capture is named under Needs test org.
- [ ] No new unexplained divergence in any scenario, and `mise run verify` passes.

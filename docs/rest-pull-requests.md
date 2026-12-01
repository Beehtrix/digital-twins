# REST pull requests

> How the twin serves the pull request domain over REST: the 17 operations, where each field comes from, the query parameters and their quirks, `Link` headers, the 404s, what was observed on real GitHub, and what is deferred (card 019).

The operations are in [`service_pr.go`](../internal/github/rest/service_pr.go) and the bodies in [`rep_pr.go`](../internal/github/rest/rep_pr.go). They follow the [organisation domain's REST](rest-organisation.md) in everything (ogen for the operations in `operations.txt`, `fields.txt` cutting each schema, bodies built as ordered objects and decoded as the fit check, `X-Twin-Omitted-Fields`, errors through `exchange.fail`, 501 `not implemented: <parameter>`), and read through [`prproj.Reader`](pull-request-events.md), the same reads GraphQL resolves from, so database IDs, node IDs and URLs are the same thing on both sides. The [agreement tests](api-agreement.md) check that for every entity, viewer and pull request.

"Observed" means seen by hand on 2026-11-29 against `ghtwin-lab` (and public repositories such as `cli/cli`), read-only, not yet a recording. Everything else is believed, from the spec and docs.

## What responds

| Operation | Notes |
| --- | --- |
| `GET /repos/{o}/{r}/pulls` | `pull-request-simple`. `state`, `head`, `base`, `sort`, `direction` (below) |
| `GET /repos/{o}/{r}/pulls/{n}` | `pull-request`: the simple fields plus `merged`, `mergeable`, `merged_by`, the counts and `maintainer_can_modify` |
| `.../pulls/{n}/files` | `diff-entry` in path order, capped at 3000 (believed, from the docs) |
| `.../pulls/{n}/commits` | Oldest first, capped at 250 (believed) |
| `.../pulls/{n}/requested_reviewers` | Users asked and not yet reviewed; `teams: []`. Not paginated (observed: no `Link`) |
| `.../pulls/{n}/reviews`, `.../reviews/{id}` | In submission order. A review of another pull request is a 404 (observed) |
| `.../pulls/{n}/reviews/{id}/comments` | `review-comment`: no line or side fields (observed) |
| `.../pulls/{n}/comments`, `.../pulls/comments`, `.../pulls/comments/{id}` | `pull-request-review-comment`, replies and outdated comments included. `sort`, `direction`, `since` |
| `.../issues/{n}/comments`, `.../issues/comments`, `.../issues/comments/{id}` | Issue comments on pull requests (the twin has no issues, so `{n}` must be a pull request). `sort`, `direction`, `since` |
| `.../issues/{n}/reactions`, `.../issues/comments/{id}/reactions`, `.../pulls/comments/{id}/reactions` | Oldest first. `content` |

Everything under a pull request is visible exactly when its repository is: a hidden repository, a missing one and a missing number are all the same 404 with the operation's `documentation_url` (observed, also for `pulls/abc`, `pulls/0` and a number too large for 64 bits). A comment or review ID that exists but isn't under the path's repository or pull request is a 404 too (observed: a review comment through another repository, a review through another pull request, a review comment's ID as an issue comment's).

## Where each field comes from

Modelled or derived from identity, except the constants in [`constants.go`](../internal/github/rest/constants.go), each with the limit that makes it true (`TestConstantsNameTheirLimit` makes a new event type reconsider them):

| Constant | Value | True because |
| --- | --- | --- |
| `maintainer_can_modify` | `false` | only a fork's pull request can allow it; the twin has none (observed `false` on a same-repository one) |
| `requested_teams`, `teams` | `[]` | no teams |
| `auto_merge` | `null` | nothing enables auto-merge |
| label `default`, `archived_by` | `false`, `null` | no default or archived labels |
| `is_copilot_code_review`, `copilot_code_review_*` | `false`, `null`, `[]` | no Copilot reviews (observed on a human's) |
| commit `comment_count` | `0` | no commit comments |
| commit `verification` | unsigned: `verified: false`, `reason: "unsigned"`, the rest `null` | nothing signs (observed for an unsigned commit) |

Derived and modelled fields worth knowing:

- **`head` and `base`**: `label` is `owner:ref`, `user` the repository's owner, `repo` the repository **without `permissions`** (observed), `sha` GraphQL's `headRefOid` and `baseRefOid` (a closed or merged pull request keeps the head it had).
- **`merge_commit_sha`** (2022-11-28 only, as `assignee`) is the merge commit once merged and `null` otherwise. **A known divergence**: GitHub gives an open pull request the SHA of its test merge (observed); the twin makes no test merge. Backlog.
- **`mergeable`** is the projection's (null until computed or once merged: observed `null` on a merged one). **`mergeable_state` is not served** (listed in `X-Twin-Omitted-Fields`): it needs the review decision (card 014 computes it) and mergeability modelled beyond the seeded event (draft, behind, checks), and the twin never guesses. `rebaseable` and `stack` are not served either.
- **Labels** are in creation order (believed; GraphQL's default). **Milestone** `open_issues` and `closed_issues` count its pull requests (merged counts as closed), as the twin has no issues.
- **Files**: `blob_url`, `raw_url` and `contents_url` name the head commit, or the base for a removed file, with the path escaped as **one segment** (`docs%2Foncall.md`, observed); `sha` is the blob there (the old blob for a removed file, observed); `patch` is absent when there is none to show (a binary file, an unchanged rename, an empty file, or a file over GitHub's caps of 3000 changes and 100 KiB of patch); a renamed file has `previous_filename`, last ([diffs](diffs.md)).
- **Commits**: `author` and `committer` are the accounts the emails map to, `null` for none; `commit.tree` and `parents` are git's.
- **Review comments**: `line` and `start_line` are `null` once outdated (so `line` is marked nullable in `fields.txt`, where the spec says it can't be); a one-line comment has `null` start fields; `in_reply_to_id` is present only on a reply; `subject_type` is always `line` (no file-level threads in the model). The `review-comment` schema of a review's list has the line fields in GitHub's description but GitHub doesn't send them (observed), so the twin doesn't, and the omitted-fields header names them.
- **`reactions`** on a comment is the rollup: every content's count and the URL of its list.
- **A bot** (the App's) is `slug[bot]` with `html_url` `https://github.com/apps/<slug>`, `avatar_url` `https://avatars.githubusercontent.com/in/<app id>?v=4` and a `url` with the brackets escaped (observed on `copilot-pull-request-reviewer[bot]`). This changed `simpleUser` for every domain, and GraphQL's `Bot.avatarUrl`, which is the same `/in/` URL on GitHub (observed). On GitHub the App's ID and the bot's user ID differ (946600 and 175728472 for Copilot's reviewer); the twin gives the bot its App's ID, so one number serves both.

## Query parameters

Observed unless marked. As for the organisation domain, GitHub ignores what it doesn't understand, and the twin answers 501 only for what it can't honour.

| Operation | Rules |
| --- | --- |
| `pulls` | `state`: `open` (also anything unknown), `closed` (closed and merged), `all`. `sort`: `created` (default, newest first), `updated` (oldest first by default), an unknown value meaning `created` oldest first; `popularity` and `long-running` are 501. `direction`: `asc` ascending, anything else (`bogus` included) descending. `head`: `owner:branch`, the owner ignoring case; another owner keeps nothing (the twin has no forks); a value without a colon is ignored. `base`: a branch name |
| `issues/comments`, `issues/{n}/comments` | By ID. `sort`: `created` (also anything unknown) or `updated` (then ID). `direction` alone reverses; `asc` ascending, anything else descending |
| `pulls/comments`, `pulls/{n}/comments` | By ID. `sort` as above, and **`direction` without a `sort` is ignored** |
| every comment list with `since` | `updated_at` at or after it. A whole second is inclusive; a fraction rounds up (`…:20.5Z` leaves out a comment at `…:20`). A date alone is midnight UTC. Anything else is a 422 "Time values must be in ISO 8601 format: YYYY-MM-DDTHH:MM:SSZ" |
| reactions | `content` keeps one content; an unknown one is ignored (observed: `content=bogus` lists all) |

`page` and `per_page` are the organisation domain's (offsets over the same order as GraphQL's keyset pages, via `PageArgs.Offset`, which `PaginatePositions` now honours too for files and commits). Within a cap, `last` counts only the rows the cap allows.

## `Link` headers

Every paginated list links with the `/repositories/{id}/...` form, the request's query kept: `pulls`, `pulls/{n}/{files,commits,reviews,comments}`, `pulls/{n}/reviews/{id}/comments`, `pulls/comments`, `issues/{n}/comments`, `issues/comments` and the reactions (observed for all but the reactions, which are believed), and the alias routes serve them. `requested_reviewers` has no `Link`.

`issues/comments` on a large repository reported `last` as page 30000 at `per_page=1`: a deep-page cap, not modelled (backlog).

## Believed, not observed

The caps of 250 commits and 3000 files; label order; the reactions lists' `Link` form; `since` on the per-pull-request lists beyond the repository-wide ones.

## Decisions

- **One read per list, shared with GraphQL.** `prproj.Reader` grew `PullIssueComments`, `RepoIssueComments`, `PullReviewComments` and `RepoReviewComments` (with `CommentQuery`: sort, direction, `since`), and the GraphQL connections use the same queries keyed on `created_at`; nothing is queried twice.
- **`mergeable_state` waits for mergeability** (backlog) rather than being computed from half its inputs; the review decision it needs exists since card 014.
- **`merge_commit_sha` is null for an unmerged pull request** until a test merge is modelled.
- **A path ID that isn't under the path is a 404**, checked after the read, so a review or comment can't be reached through another pull request or repository.

## Deferred

In [`tasks/backlog/rest-pull-request-extras.md`](../tasks/backlog/rest-pull-request-extras.md): `GET /issues/{n}` for a pull request (and its `reactions` rollup, which GraphQL's `reactionGroups` would compare with), the test merge's `merge_commit_sha`, `mergeable_state`, `rebaseable`, `stack`, the `popularity` and `long-running` sorts, `performed_via_github_app` and `minimized`, label `archived_at` (sent by GitHub, absent from its description), and the deep-page cap.

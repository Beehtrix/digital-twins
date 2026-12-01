# Raw captures

> Real GitHub exchanges captured from the test org and stored unnormalised: evidence for the twin's rules, and the input for building the recording format and the replay harness without access to the test org.

A capture is what real GitHub said, saved exactly as it arrived (apart from the [redactions](#redactions)). It is not a recording in the sense of [AGENTS.md](../AGENTS.md#fidelity) and not a fidelity test: it isn't normalised, and nothing replays it yet. It sits one step before a recording. Captures exist so that work which needs real GitHub's answers can go ahead on a machine that can't reach the [test org](test-org.md): designing the recording format, writing the normaliser and the [replay harness](../tasks/ready/020-fidelity-replay-harness.md), and settling rules that cards [013](../tasks/done/013-updatedat-bump-rules.md), [014](../tasks/done/014-review-decision-rules.md) and [015](../tasks/done/015-boundary-story-set.md) build on.

**Evidence level.** A rule a capture shows is **observed on the test org**, citing the capture file. That is stronger than "observed" elsewhere (a sample of other people's repositories, read by hand), because the cause is isolated and the exchange is kept. It becomes **known** when a recording made from the capture passes a replay. Don't edit a capture to make the twin pass; capture again.

## Layout

```
captures/<run>-<scenario>/NNN-<label>.json
scripts/capture/lib.sh          the capture library
scripts/capture/pr.sh           pull request helpers (the probe)
scripts/capture/redact.jq       redactions applied to every file
scripts/capture/<scenario>.sh   one script per scenario
```

`<run>` is the UTC start time (`20261129T034738Z`). Files are numbered in the order things happened. Each is one of:

- **A note** (`{"kind": "note", "text", "captured_at"}`), marking a step: the cause the following exchanges observe.
- **An exchange**: `kind: "exchange"`, `captured_at` (the capturing machine's wall clock, whole seconds), `persona`, `request` (`method`, `url`, `headers` as ordered `[name, value]` pairs, `body` parsed as JSON where it is JSON) and `response` (`status`, `headers` in the order GitHub sent them, lower-cased names, and `body`). The token is never saved: the request's `authorization` header names the persona (`Bearer <alpha token>`).

A scenario's PR number, branch names and IDs are in its files; nothing outside them is needed to read a run.

## Scenarios

| Script | What it captures | Writes to the test org |
| --- | --- | --- |
| `pr-bumps.sh` | One PR on `sandbox-a` taken through every cause in the [bump table](domain-pull-requests.md#updatedat), with a probe after each: P1, P2 (reactions), P5 (review times, replies), P7 (resolve), P8 (`mergeable` right after open, push and reopen), P15 (commits with old dates), and reviews with no rule (P4 rule 4) | A branch (deleted), a PR (squash-merged), a label and a milestone (deleted) |
| `review-decision.sh` | `reviewDecision` on `sandbox-b` under branch protection: the [eight rules](domain-pull-requests.md#review-decision), stale dismissal on and off, one then two required approvals (P4) | Branch protection on `sandbox-b`'s `main` (removed), a branch (deleted), a PR (closed) |
| `bump-timing.sh` | The delayed path `pr-bumps.sh` found: each slow cause after 30 s of quiet, then reviews at 3, 6, 9 and 12 s gaps, polling `updatedAt` on both APIs about every second | A branch (deleted), a PR (closed) |
| `ties.sh` | Same-second ties (P3): three PRs bumped in one second, five comments in one second, and the orders, cursors and `Link` headers a sync pages through | Three branches (deleted), three PRs (closed) |
| `reads.sh` | Read-only shapes: 404 against 403 on private repositories for each viewer, bad credentials, unknown routes, page-size edges, rate-limit headers, REST version headers, GraphQL validation errors | Nothing |
| `edges.sh` | Page edges and pagination under change (card 020): 101 issue comments on one PR, in same-second batches of ten, read at the 100 cap on both APIs; the repository-wide list sorted by `created` both ways; an edit between REST pages sorted by `updated`; a delete between pages of the PR's list, by page number and by cursor | A branch (deleted), a PR (closed), 101 comments (one edited, one deleted) |
| `diffs.sh` | A pull request's changed files (docs/diffs.md): two branches of one commit each, written through the Git Data API from `go run ./cmd/fidelity trees`, then the file list on both APIs and three review comments' `diff_hunk`. `diffs.sh diff-lines` does the same around the line cap, with no review | Blobs, two commits, two branches, a PR (closed) and a review, per run |
| `limits.sh` | Rate limits and conditional requests (card 025): what each REST request and GraphQL query spends (`/rate_limit` before and after), GraphQL `rateLimit` for flat, nested, sibling, fragment, dry-run and erroring queries, the 500,000-node limit both ways, `If-None-Match` and `If-Modified-Since` variants on a pull request, its files and lists, another viewer's ETag, and anonymous reads. `HEADER=` sends the conditional headers | Nothing (it reads the closed PR #7 of `diffs`) |
| `issues.sh` | Pull requests read through the issues API (card 026), on `sandbox-a`'s existing PRs: `state`, each `sort` and `direction`, `since`, the filters (`creator`, `assignee`, `labels`, `milestone`, `mentioned`), pages and the `after`/`before` cursors its `Link` gives (followed next, next, prev), each viewer, the 2026-03-10 version, and `issues/{n}` | Nothing |
| `scopes.sh` | Token scopes as the persona tokens show them (card 028): every implemented REST operation but the App's, as alpha, admin and charlie, with a 404 where one is easy to reach, and five reads anonymously; then GraphQL as alpha and admin: every implemented field of `User`, `Organization` and `Repository`, and the scope-gated fields alone, mixed, twice, aliased and behind fragments | Nothing |
| `page-cap.sh` | The REST page-size cap, on a public listing of more than 200 rows outside the test org (`cli/cli`'s tags): `per_page` 100, 101 and 1000, and GraphQL `first: 100` on its tags (card 015) | Nothing |

The **probe** (`probe` in `pr.sh`) reads one PR the ways a sync does: REST `pulls/{n}`, `issues/{n}`, `issues/{n}/comments`, `pulls/{n}/comments`, `pulls/{n}/reviews`, and one GraphQL query for the PR with its reviews, comments, threads, reaction groups, `reviewDecision` and `mergeable`. Scenarios pause two seconds before each cause, so a bump shows as a change of second.

## Running

Capturing needs the test org: the persona gh logins in `~/.config/gh-ghtwin/<persona>` ([test-org.md](test-org.md#credentials)), `jq`, `curl` and bash 4 or later. Without them, read and build from the captures already committed.

```sh
scripts/capture/reads.sh             # read-only, about 30 s
scripts/capture/pr-bumps.sh          # writes, about 7 min; bump-timing about 6 min
```

Each run writes a new `captures/<run>-<scenario>/` and refuses to overwrite one. The writing scenarios notify the personas (emails to the plus-addresses) and leave closed PRs behind, which is what the test org is for. To add a scenario, copy one: `capture_start`, then `note` before each cause, `rest`, `gql` or `rest_bg` (parallel, for ties) to act and read, `expect` after each write, and `last` to read the response. Write a note per step that says what the cause is, because the replay harness will read those notes.

## Redactions

`redact.jq` runs on every exchange before it is saved. It removes what identifies the capturing machine, and nothing GitHub-shaped:

- IPv4 addresses in any string become `<client ip>` (the anonymous rate-limit message names the caller's address).
- `x-github-edge-region` becomes `<redacted>`.

Tokens never reach a file. If a new kind of identifying value turns up, add it to `redact.jq` and run the filter over existing captures (`jq -f scripts/capture/redact.jq`): that is the only edit a capture may get.

## What the captures show

The runs of 2026-11-29, all as the personas with gh OAuth tokens and `X-GitHub-Api-Version: 2022-11-28` unless the note says otherwise:

| Run                                | PRs                             | Files |
| ---------------------------------- | ------------------------------- | ----- |
| `20261129T034738Z-pr-bumps`        | `sandbox-a` #1 (squash-merged)  | 412   |
| `20261129T034940Z-reads`           | none                            | 65    |
| `20261129T035127Z-review-decision` | `sandbox-b` #1 (closed)         | 138   |
| `20261129T035539Z-bump-timing`     | `sandbox-a` #2 (closed)         | 364   |
| `20261129T040123Z-ties`            | `sandbox-a` #3, #4, #5 (closed) | 72    |
| `20261129T125854Z-page-cap`        | none                            | 6     |
| `20261129T135213Z-edges`           | `sandbox-a` #6 (closed)         | 135   |
| `20261201T082010Z-diffs`           | `sandbox-a` #7 (closed)         | 65    |
| `20261201T082222Z-diff-lines`      | `sandbox-a` #8 (closed)         | 44    |
| `20261201T131250Z-scopes`          | none                            | 184   |

The rules they settle are written into the domain docs, each row marked **captured**:

- **`updatedAt`**: [the bump table](domain-pull-requests.md#updatedat). Two paths: most causes bump at once; reviews, replies, review body edits, review comment deletes, dismissals and repository label deletes bump **about 10 s late, and a second delayed bump while one is pending is dropped**. Never bumped: reactions (all four subjects), review comment edits, thread resolve and unresolve, label renames, branch protection changes. Pushes bump at the push's time, whatever the commit dates (2020 and 2021 dates captured).
- **`reviewDecision`**: [the rules](domain-pull-requests.md#review-decision), including a correction: without a rule requiring reviews, an approval does give `APPROVED`. The author's own approval is a 422. Stale dismissal, required counts and rule changes behave as documented, at once.
- **`mergeable`**: [unknown first](domain-pull-requests.md#mergeability), about 2 s after opening, a push and a reopen; `null` after a merge.
- **Ties**: [by ID in the sort's direction](domain-pull-requests.md#pagination-and-ordering), and a sort key that lags `updatedAt` for a few seconds (but see `edges` below for the repository-wide comment lists).
- **Reactions**: adding the same reaction again answers 200 with the existing reaction (the first answers 201).

From `reads` (organisation domain and transport; not yet written into [domain.md](domain.md), whose observed rules these mostly confirm):

- A private repository is 404 `Not Found` to anonymous callers and to `charlie` (an authenticated non-member) on REST, and GraphQL `NOT_FOUND` "Could not resolve to a Repository with the name 'ghtwin-lab/private-sandbox'." with `data.a: null`, exactly as for a repository that doesn't exist. A well-formed unknown token is 401 `Bad credentials` on REST and GraphQL alike.
- **Anonymous GraphQL** answered 403 "API rate limit exceeded for &lt;client ip&gt;. (But here's the good news: Authenticated requests get a higher rate limit. ...)", not a 401 "requires authentication". Whether that is the shared IP's anonymous quota or GitHub's answer to every anonymous GraphQL call needs a capture from another network.
- REST `per_page` of 101, 0, -1 or `abc`, and `page` of 0 or -1, all answer 200 with the first page (five rows, so the size used didn't show: `page-cap` settles it below); `page=999` answers 200 `[]` with a `Link` of `prev`, `last` and `first` (no `next`). The `Link` URLs use `/organizations/{id}/repos`.
- GraphQL `first: 101` is `EXCESSIVE_PAGINATION`; `first` with `last` is an error with no `type`; a connection with neither, asking only `totalCount`, is allowed; an `after` that isn't a cursor gave no error (the query asked only `totalCount`, so whether it is ignored is open). Validation errors (unknown field, argument or type, missing argument, wrong type, parse error, bad variable) come back as 200 with `errors` that have no `type` but an `extensions.code` (`undefinedField` and so on) and a `path` starting with the operation (`query UnknownField`); the bodies are in the files, for [graphql-validation-errors](../tasks/backlog/graphql-validation-errors.md).
- REST versions: no header selects `2022-11-28` (`x-github-api-version-selected`); `2026-03-10` is accepted; an unknown version is 400 with `errors` as a **string** naming the supported versions. `PATCH /issues/{n}` under `2022-11-28` carried `Deprecation: Tue, 10 Mar 2026`, `Sunset: Fri, 10 Mar 2028` and a `Link` with `rel="deprecation"`; no read did.
- `/rate_limit` and every authenticated response carry `x-ratelimit-limit` 5000 for an OAuth token, `-remaining`, `-reset`, `-used` and `-resource` (`core`; `graphql` on `/graphql`).

From `page-cap`: `per_page` over 100 (101 and 1000) is **capped at 100**, not the default 30: 100 rows and a `Link` whose `last` page is the one for 100 a page. The `Link` URLs keep `per_page` as the request sent it (`per_page=101&page=2`). GraphQL `first: 100` on 213 tags gave `hasNextPage: true`.

From `edges` (replayed as the `edges` scenario of the [fidelity replay](fidelity.md); the comment bodies are numbered in the order they were sent, and IDs follow arrival, so "Edge comment 10, edited." is the tenth by `updated_at`, whose body had said 8):

- **The nested page edge at 100**: 101 comments read with `per_page=100` gave 100 and a `Link` of `next` and `last` (page 2), and page 2 the one left with `prev` and `first`; GraphQL `comments(first: 100)` gave 100 with `hasNextPage: true` and `totalCount` 101, and `after` its `endCursor` the last one with `hasNextPage: false`, `hasPreviousPage: true`. The `Link` URLs use `/repositories/{id}/`.
- **REST pages are offsets.** Deleting the fifth comment between reading page 1 and page 2 (50 a page) **skipped** the comment that was 51st: page 2 started at the old 52nd, and had no `next` (100 left). Editing the tenth comment between pages of the repository list sorted by `updated` moved it to the end: page 2 skipped the old 51st, and page 3 held only the edited comment, **a duplicate**. GraphQL `after` the page-1 cursor, after the delete, gave the old 51st onwards: **keyset, no gap**, `totalCount` 100.
- **Ties on the repository-wide lists follow no rule.** On `GET /repos/{o}/{r}/issues/comments?sort=created` (both directions) and `sort=updated`, comments created in the same second came back in an order that isn't by ID, isn't reversed by `direction`, and differs between seconds (13:52:30 by descending ID in `asc` and ascending in `desc`; 13:53:44 ascending in both, bar one). The per-PR list and GraphQL broke the same ties by ID. So the ID tie-break holds for the per-PR list, not the repository-wide sorted ones.

From `diffs` and `diff-lines` (2026-12-01, replayed as scenarios of the same names):

- **Every patch GitHub showed is the twin's, byte for byte**, headings and inter-hunk joins included, and so are the review comments' `diff_hunk`s, CRLF lines with their `\r`, a last line without a newline, and control characters (literal `\u0000` text and real ESC and SOH bytes all came back as written).
- **Renames** as git finds them: unchanged, edited (different basename), 60% similar (renamed) and 40% (a removal and an addition), and two identical sources (the first in path order taken).
- **Two caps on the patch**, both strict: under 3000 changes (additions plus deletions: 2999 added lines and 1499 rewritten shown, 3000 of either not) and under 102,400 bytes (102,399 shown, 102,400 not). Past either, the file keeps its counts.
- A binary file (added or modified) and an empty file have no patch.

From `limits` (2026-12-01, replayed as the `limits` scenario; the rules are in [rate limits](rate-limits.md)):

- **REST**: every request costs 1 on `core`, 404s and 400s too; `/rate_limit` costs 0; a 304 costs 0 for a token and 1 anonymous. A window opens at the first spend and resets an hour later. The counts interleave between two counters with different resets.
- **GraphQL cost** is requests / 100, rounded half up, at least 1 (probes at 150 and 149 requests); `nodeCount` is the sum of the page-size products; fragments count per spread. `rateLimit` alone and `dryRun: true` spend nothing; a dry run answers only `rateLimit`. Parse, validation and `EXCESSIVE_PAGINATION` errors cost 1.
- **The node limit** (500,000) has two messages, one naming the first connection over by itself (with its location), one the total; neither has data.
- **Conditional requests**: `If-None-Match` is exact (`W/` on a strong tag is a 200, a list or `*` matches); `If-Modified-Since` is a 304 for the same second or later. A 304 keeps `ETag`, `Last-Modified`, `Cache-Control` and `Vary`, drops `Link`, and drops `Content-Type` except anonymous. ETags differ per viewer; an ETag is weak exactly when the response had no `Content-Length`.
- **Anonymous**: `public` caching, `Accept-Ranges: bytes`, and `authorAssociation` `COLLABORATOR` for `alpha`, a concealed member with a grant (`MEMBER` to members).

From `scopes` (`20261201T131250Z-scopes`, 2026-12-01, 184 files, replayed as the `scopes` scenario; the rules are in [server](server.md#token-scopes)):

- **OAuth headers**: `X-OAuth-Scopes` is the token's scopes; `X-Accepted-OAuth-Scopes` is per operation (and per 404 for a few); `X-OAuth-Client-Id` is gh's app. A 302, a 304 and an anonymous caller get none; GraphQL always accepts `repo`.
- **`INSUFFICIENT_SCOPES`**: one error for each selection of `User.email` (without `user:email` or `read:user`) or the two `admin:org` fields, no data and no path; a fragment narrowing an interface or union skips the check, and alpha then got `pendingMembers` (an empty connection, as GitHub hides flagged charlie's invitation even from the owner).
- **Profiles and counts**: the personas' bio, the org's description, real account times, `Last-Modified` on accounts, `Organization.name` defaulting to the login in GraphQL, `filled_seats` counting a pending invitation, and charlie asking about its own membership getting the 404, not the 302. Charlie's lower rate limits on the minor resources come from the flag.

From `issues` (2026-12-01, replayed as the `issues` scenario; the rules are in [REST pull requests](rest-pull-requests.md#issues)):

- **A pull request read as an issue** has its own `id` (another kind), the pull request's `node_id`, `state_reason` `null` even when closed or merged, and `closed_by` the closer or merger, `null` again after a reopen. The list item equals the single GET; only `issues/get` sends `Last-Modified`. 2026-03-10 drops `assignee`.
- **The list pages by cursor**: `next` carries `after`, `prev` `before`, each the boundary row's, as standard base64 of `cursor:v2:` and MessagePack `[sort key, issue id]` (milliseconds, or the comment count); no `first` or `last`.
- **Validation**: an unknown `state` or a `milestone` with no milestone is a 422 naming the field; an unknown `sort` or `direction` is ignored; an unknown `creator` is an empty list; `since` that isn't ISO 8601 is a 422 with its own message.
- **`sort=comments`** is `totalCommentsCount`; ties within a count came in an order with no rule.

**Next captures**, in order of value: the finer timing run in [push visibility lag](../tasks/backlog/push-visibility-lag.md); the rest of P1, P4, P5 and P8 listed under [open questions](domain-pull-requests.md#open-questions); whether the repository-wide tie order is stable between two reads; the reader App's view of the same PRs.

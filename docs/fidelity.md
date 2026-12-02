# Fidelity replay

> How the twin is scored against real GitHub with no token: captures normalised into recordings, replayed over HTTP against a lab world, compared value by value, and every divergence explained by "not implemented" or a declared root cause (card 020).

The [raw captures](raw-captures.md) hold what real GitHub answered the test org. The replay asks the twin the same questions, in the same order, at the same simulated moments, and compares every value. It needs no GitHub and no token: the captures are in the repository.

```mermaid
flowchart LR
  c[captures/run-scenario] -- normalise --> r[recordings/scenario.jsonl]
  l[lab story] -- seed --> t[twin, manual clock]
  r -- each read step --> t
  t -- response --> m[match against placeholders]
  r --> m
  m --> d[divergences]
  d --> x[not implemented, or a declaration]
  x --> s[fidelity per area, causes, unexplained]
```

## Running it

    mise run fidelity                         # the report; fails on anything unexplained or stale
    go run ./cmd/fidelity diff SCENARIO       # every divergence of a scenario, explained or not
    go run ./cmd/fidelity diff SCENARIO STEP  # one step's, with the twin's body
    go run ./cmd/fidelity record              # rewrite the recordings (part of mise run gen)

`go test ./internal/fidelity/` does the same as `mise run fidelity` (`TestReplay`, about 2 s) and checks that every recording is what its capture normalises to now (`TestRecordingsAreFresh`). So `mise run check` fails on an unexplained divergence.

## Recordings

A recording, `recordings/<scenario>.jsonl`, is one capture normalised. Its first line is a header (`recording`, `capture`, `version`), then one step per exchange: the capture file's number and name, the **cause** (the text of the last `note` before it), the persona, whether it's a `read` or a `write` (any method but GET, or a GraphQL mutation), `at` (GitHub's `Date`, the moment it answered), the request and the response.

Recordings are generated, never edited. A capture that looks wrong is re-captured, or raised with the human. `RecordingVersion` changes when the normaliser does.

## Normalising

Values GitHub chose become placeholders `{{class:key:tag}}`, numbered by first appearance across the whole capture:

| Class | What |
| --- | --- |
| `id` | A number under `id`, `*_id`, `databaseId`, `*DatabaseId`; also each known ID's digits inside a string (URLs, `Link`) |
| `node` | A string under `id`, `node_id`, `*_node_id` that looks like a node ID; the tag is its prefix (`PR`, `IC`) |
| `sha` | Any 40-hex string, whole or inside a string |
| `time` | A timestamp; the key is its **dense rank** among every moment in the capture (ties share a rank), the tag its format (`iso`, `iso-ms`, `http`) |
| `cursor` | A `cursor`, `startCursor` or `endCursor` |
| `date`, `request-id`, `int` | Format-only headers: `Date`, `X-GitHub-Request-Id`, the changing rate-limit numbers |
| `etag` | An `ETag`, keyed by its tag without `W/`, tagged weak or strong; in a recorded `If-None-Match`, the tag the twin last gave for it ([rate limits](rate-limits.md#replay)) |
| `ip` | The capture library's `<client ip>` redaction (any address matches) |

Requests get the same placeholders, so a request that sends back a GitHub ID, SHA, cursor, ETag or `Last-Modified` sends the twin's. `content-length` and `x-github-edge-region` are dropped. A capture that already contains `{{` fails loudly.

## Replaying

Each recording replays against **one fresh twin**, seeded with the [lab world](#the-lab-world), with a manual clock. Before each step the replay sets the clock to the step's `at` through `POST /_twin/clock` (it never moves back). Writes are skipped: the lab story holds each as an event at GitHub's time, so the twin's state at a read is GitHub's. Each persona sends its lab token, with the persona's real scopes and gh's client ID; `anon` sends none, `invalid` a token the twin doesn't know. The replay never follows a redirect (a 302 is compared as the twin's answer) and refuses any host but the twin's, so it can't call GitHub through a URL the twin wrote.

**Matching.** A shared binder carries what each placeholder stood for through the recording:

- `id`, `node` and `sha` must be a **bijection**: one of GitHub's IDs is always the same twin value, and two never share one (`identity`).
- `time` must keep GitHub's **order**: equal ranks equal times, lower ranks earlier times (`order`). Exact values are never compared, so same-second ties and "this bumped `updatedAt`" are checked, but not the second it landed.
- A moment that didn't fit, read again later with the same twin time, is a **repeat**: it still counts, but is explained exactly when its first divergence is. So a declaration names the step where a lag first shows, not every later read that shows the same moment.
- A list with the same items (by IDs already bound) in another order, where each moved item shares a created or updated moment with the one in its place, is put in GitHub's order first: each move is one `tie-order` divergence, and every field is then compared item by item. A declared tie order can't hide a missing item or a wrong field.
- Format placeholders check the format only (`format`).
- Everything else is compared exactly (`value`, `type`), with fields `missing` from or `extra` in the twin's answer, and every recorded header. Comma-separated header values compare with their whitespace normalised.

Each recorded value counts as one comparison, and a missing object counts every value in it. **Fidelity** is the share of compared values that matched.

**Not implemented.** A divergence under something the twin says it doesn't implement is explained by it:

- REST: a 501 names the operation; `X-Twin-Omitted-Fields` names top-level fields the twin leaves out (`fields.txt`).
- GraphQL: each `NOT_IMPLEMENTED` error explains divergences under its path (and above it, when a non-null field bubbled up). The replay then asks again **without** those fields, removing any selection left empty and unused variables, and compares that answer, so one unimplemented non-null field (`PullRequest.mergeStateStatus`) doesn't hide the implemented fields beside it. When nothing would be left to ask (every root field unimplemented), it doesn't ask again.

## Declared divergences

`internal/fidelity/declarations.go` and the `declarations_*.go` beside it list the divergences accepted for now, each with a **root cause**, a reason, and where the fix is tracked. A declaration matches by scenario, steps (or from a step on), a glob on where (`|` separates alternatives), and kind. Declarations are kept narrow: each names the steps and kinds its cause produces, so a new bug at other steps fails (checked by mutation: making reactions bump the PR's `updatedAt` gives 21 unexplained values). Explained divergences still count against fidelity; they just don't fail. A declaration that explains nothing is **stale** and fails, so the list can't outlive the twin's bugs. Root causes now:

| Cause | Tracked in |
| --- | --- |
| GitHub repeats `X-OAuth-Client-Id` on pull request reads, inconsistently | [server](server.md#token-scopes) (nothing to fix: no rule fits) |
| `ghtwin-charlie` is flagged: lower limits on the minor rate-limit resources, its invitation hidden from `pendingMembers` | [test org](test-org.md) (nothing to fix: no new accounts can be made) |
| A commit with an old date gets a legacy node ID | [graphql-legacy-node-ids](../tasks/backlog/graphql-legacy-node-ids.md) |
| An invitation's `created_at` has milliseconds and a local offset | [REST organisation](rest-organisation.md) |
| GitHub's rate-limit counts include traffic outside the capture, in two sharded counters | [rate limits](rate-limits.md#windows-observed) (nothing to fix: the twin counts its own requests) |
| Weak ETags on streamed bodies; `Last-Modified` lagging `updated_at`; Go drops `Content-Type` from a 304 | [rate limits](rate-limits.md#conditional-requests-observed) |
| Edge errors' headers (401, unknown route, Varnish, fasthttp) | [edge-error-headers](../tasks/backlog/edge-error-headers.md) |
| Nested repository fields `fields.txt` leaves out | [REST organisation](rest-organisation.md) |
| GitHub sends `archived_at` on labels and `secret_scanning_validity_checks_enabled` on an owner's organisation; the spec lacks them | [spec-gaps](../tasks/backlog/spec-gaps.md) |
| `auto_init`'s commit 2 s after the repository | [auto-init-commit-time](../tasks/backlog/auto-init-commit-time.md) |
| No test merge commit | [test-merge-commits](../tasks/backlog/test-merge-commits.md) |
| Label deletion, default labels; review body edits | [label-deletion-and-defaults](../tasks/backlog/label-deletion-and-defaults.md), [review-body-edits](../tasks/ready/027-graphql-pull-extras.md) |
| Asynchronous writes beyond the modelled delays: a push reaching the PR about 1 s late, writes straddling a second; the lagging sort key | [push-visibility-lag](../tasks/backlog/push-visibility-lag.md), [consistency](consistency.md#evidence-and-what-isnt-modelled) |
| GitHub's `mergeable` window after a push varies (one of four known at 5 s) | [consistency](consistency.md#evidence-and-what-isnt-modelled) (nothing to fix: the lab's 7 s fits the rest) |
| gqlgen's validation errors | [graphql-validation-errors](../tasks/backlog/graphql-validation-errors.md) |
| Same-second order on repository-wide comment lists follows no rule on GitHub | [pull request domain](domain-pull-requests.md#pagination-and-ordering) (nothing to fix: no order to copy) |
| Issues that aren't pull requests (`new-repos` reads issue #1) | [issues-domain](../tasks/backlog/issues-domain.md) |

The 2026-12-02 captures' causes are in one file per card that will model them, `declarations_0NN_*.go`, so those cards can work in parallel and each delete its own file (and its line in `Declarations()`) when it is done. Causes they share with the earlier captures (weak ETags, the `mergeable` window, spec gaps) are in `declarations_dec02.go`; `causeTestMerge`, `causeValidation`, `causeAutoInit` and `causeLabels` moved to their card's file, with the earlier declarations that use them left where they were.

| Card | Causes (declarations) |
| --- | --- |
| [030](../tasks/ready/030-graphql-validation-errors.md) | gqlgen's validation errors (2 new, beside the earlier one in `reads`) |
| [031](../tasks/ready/031-merges-and-mergeability.md) | no test merge commit (the earlier declarations); GitHub keeps `base.sha` when the base moves (2); mergeability retested on base moves and kept through a head push (1); the merge moves the base a second before `merged_at` (1) |
| [032](../tasks/ready/032-push-visibility-lag.md) | a push reaches the PR a second or two late (7); `pushed_at` is the commit's time (2) |
| [033](../tasks/ready/033-repository-lifecycle.md) | `auto_init`'s commit time (3 new); default labels and label deletion (1 new); empty repository reads (4); repository deletion (4); deleting a branch moves `pushed_at` (1); `contents/` with an empty path isn't routed (2) |
| [034](../tasks/ready/034-review-extras.md) | pending reviews (3); file-level comments (1) |
| [035](../tasks/ready/035-pull-request-orders.md) | orders the twin doesn't implement give no cursor for the next page (1) |
| [036](../tasks/ready/036-outside-collaborators.md) | a read member's collaborators 404 has an empty `X-Accepted-OAuth-Scopes` (1); `users/{u}/repos?type=all` lists direct grants (1); the normaliser takes `user/repos`' `before` for a cursor (1); `permissionSources` needs `admin:org` (1) |
| [037](../tasks/ready/037-pull-request-forks.md) | a PR whose head is in a fork (2); a fork's own fields (2) |

## The lab world

`internal/fidelity/lab` tells the `ghtwin-lab` organisation as [test-org.md](test-org.md) describes it, with the [story builder](base-world.md): the personas, the organisation and its settings, the four repositories, invitations and collaborators, then one chapter per writing capture (`pr-bumps`, `review-decision`, `bump-timing`, `ties`, `edges`, `diffs`, `diff-lines`, and from 2026-12-02 `merge-gate`, `push-lag`, `new-repos`, `merge-ok`, `review-extras`, `org-reads` and `forks`, one file each), each act at the time GitHub's response gave. A contents API push is told at the response's `Date`, its commit dated as the response's commit. Two writes stand in for what the twin can't tell: bravo's pending review then submitted is one review at the submission, and the PR from the fork has its head on a branch of the same name in `sandbox-a` (`RepoForked` makes the fork, but a PR can't take a head in it yet). `limits` and `scopes` only read, so they have no chapter; the setup carries the profile edits and plan `scopes` shows (bios, the org's description, real account times). It turns on GitHub's captured delays first (`updated_at_delay` 10 s, `mergeable_delay` 2 s, `mergeable_push_delay` 7 s: [consistency](consistency.md)), so a read right after a review sees the stale `updatedAt` GitHub showed. It is separate from the curated `acme` base world. A write the twin has no event for is left out, with a comment, and its effect declared.

## Scenarios and scores

`internal/fidelity/scenarios.go` maps each scenario to its capture. `bump-timing` is not replayed yet (the delays it measured are what `updated_at_delay` models: [consistency](consistency.md)), nor `page-cap` (it reads `cli/cli`, which the lab doesn't hold; `edges` covers the cap). A scenario's `SkipPaths` leave out reads under a path the same way, step by step: `pr-orders` replays its sandbox reads and skips its 11 `cli/cli` reads, and the report says so.

| Scenario          | Fidelity | Unexplained |
| ----------------- | -------- | ----------- |
| `reads`           | 92.0%    | 0           |
| `ties`            | 96.9%    | 0           |
| `pr-bumps`        | 96.9%    | 0           |
| `review-decision` | 97.4%    | 0           |
| `edges`           | 98.7%    | 0           |
| `diffs`           | 92.1%    | 0           |
| `diff-lines`      | 89.4%    | 0           |
| `limits`          | 94.6%    | 0           |
| `issues`          | 99.4%    | 0           |
| `scopes`          | 96.5%    | 0           |
| `merge-gate`      | 94.6%    | 0           |
| `push-lag`        | 90.7%    | 0           |
| `new-repos`       | 57.1%    | 0           |
| `merge-ok`        | 76.6%    | 0           |
| `pr-orders`       | 45.9%    | 0           |
| `review-extras`   | 80.9%    | 0           |
| `org-reads`       | 53.0%    | 0           |
| `forks`           | 72.4%    | 0           |
| `validation`      | 79.4%    | 0           |
| total             | 87.8%    | 0           |

The earlier ten total 97.0%. The 2026-12-02 scenarios score lower because most of what they show is cards 030 to 037: `pr-orders` is mostly the unimplemented `pulls/list` sorts, `org-reads` the unimplemented repository lists, `new-repos` empty and deleted repositories, labels and issues. The rest is mostly nested repository fields, `auto_init`'s commit time, fields not implemented, and the other declared causes; `mise run fidelity` prints it by area and cause.

## Adding a scenario

1. Write a capture script ([raw captures](raw-captures.md)), with a `note` before each cause, and run it.
2. Add the scenario to `Scenarios()`, and a lab chapter that tells its writes at GitHub's times.
3. `mise run gen`, then `mise run fidelity`. Fix the twin where it's wrong, with a test; declare the rest with a root cause and a backlog card.
4. Rules the replay confirms move from "believed" to "known" in the domain docs.

## Faults

Error shapes are recorded like everything else, and the replay compares status, headers and body. `World.Faults` scripts [fault rules](faults.md) through `/_twin/faults` before the first step, so a step can compare a scripted fault with a captured error. `TestReplayScriptedFault` does it for the anonymous GraphQL rate limit in `reads` (steps 6 and 65): the fault replays exactly as the twin's own answer does, and misplaced onto the next call it diverges there.

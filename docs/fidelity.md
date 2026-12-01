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

Each recording replays against **one fresh twin**, seeded with the [lab world](#the-lab-world), with a manual clock. Before each step the replay sets the clock to the step's `at` through `POST /_twin/clock` (it never moves back). Writes are skipped: the lab story holds each as an event at GitHub's time, so the twin's state at a read is GitHub's. Each persona sends its lab token; `anon` sends none, `invalid` a token the twin doesn't know.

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
- GraphQL: each `NOT_IMPLEMENTED` error explains divergences under its path (and above it, when a non-null field bubbled up). The replay then asks again **without** those fields, removing any selection left empty and unused variables, and compares that answer, so one unimplemented non-null field (`PullRequest.mergeStateStatus`) doesn't hide the implemented fields beside it.

## Declared divergences

`internal/fidelity/declarations.go` lists the divergences accepted for now, each with a **root cause**, a reason, and where the fix is tracked. A declaration matches by scenario, steps (or from a step on), a glob on where (`|` separates alternatives), and kind. Declarations are kept narrow: each names the steps and kinds its cause produces, so a new bug at other steps fails (checked by mutation: making reactions bump the PR's `updatedAt` gives 21 unexplained values). Explained divergences still count against fidelity; they just don't fail. A declaration that explains nothing is **stale** and fails, so the list can't outlive the twin's bugs. Root causes now:

| Cause | Tracked in |
| --- | --- |
| Token scopes | [token-scopes](../tasks/backlog/token-scopes.md) |
| GitHub's rate-limit counts include traffic outside the capture, in two sharded counters | [rate limits](rate-limits.md#windows-observed) (nothing to fix: the twin counts its own requests) |
| Weak ETags on streamed bodies; `Last-Modified` lagging `updated_at`; Go drops `Content-Type` from a 304 | [rate limits](rate-limits.md#conditional-requests-observed) |
| Edge errors' headers (401, unknown route, Varnish, fasthttp) | [edge-error-headers](../tasks/backlog/edge-error-headers.md) |
| Nested repository fields `fields.txt` leaves out | [REST organisation](rest-organisation.md) |
| GitHub sends `archived_at` on labels; the spec lacks it | [spec-gaps](../tasks/backlog/spec-gaps.md) |
| `auto_init`'s commit 2 s after the repository | [auto-init-commit-time](../tasks/backlog/auto-init-commit-time.md) |
| No test merge commit | [test-merge-commits](../tasks/backlog/test-merge-commits.md) |
| Label deletion, default labels; review body edits | [label-deletion-and-defaults](../tasks/backlog/label-deletion-and-defaults.md), [review-body-edits](../tasks/ready/027-graphql-pull-extras.md) |
| Asynchronous writes beyond the modelled delays: a push reaching the PR about 1 s late, writes straddling a second; the lagging sort key | [push-visibility-lag](../tasks/backlog/push-visibility-lag.md), [consistency](consistency.md#evidence-and-what-isnt-modelled) |
| GitHub's `mergeable` window after a push varies (one of four known at 5 s) | [consistency](consistency.md#evidence-and-what-isnt-modelled) (nothing to fix: the lab's 7 s fits the rest) |
| gqlgen's validation errors | [graphql-validation-errors](../tasks/backlog/graphql-validation-errors.md) |
| Same-second order on repository-wide comment lists follows no rule on GitHub | [pull request domain](domain-pull-requests.md#pagination-and-ordering) (nothing to fix: no order to copy) |

## The lab world

`internal/fidelity/lab` tells the `ghtwin-lab` organisation as [test-org.md](test-org.md) describes it, with the [story builder](base-world.md): the personas, the organisation and its settings, the four repositories, invitations and collaborators, then one chapter per writing capture (`pr-bumps`, `review-decision`, `bump-timing`, `ties`, `edges`, `diffs`, `diff-lines`), each act at the time GitHub's response gave. `limits` only reads, so it has no chapter. It turns on GitHub's captured delays first (`updated_at_delay` 10 s, `mergeable_delay` 2 s, `mergeable_push_delay` 7 s: [consistency](consistency.md)), so a read right after a review sees the stale `updatedAt` GitHub showed. It is separate from the curated `acme` base world. A write the twin has no event for is left out, with a comment, and its effect declared.

## Scenarios and scores

`internal/fidelity/scenarios.go` maps each scenario to its capture. `bump-timing` is not replayed yet (the delays it measured are what `updated_at_delay` models: [consistency](consistency.md)), nor `page-cap` (it reads `cli/cli`, which the lab doesn't hold; `edges` covers the cap).

| Scenario          | Fidelity | Unexplained |
| ----------------- | -------- | ----------- |
| `reads`           | 89.7%    | 0           |
| `ties`            | 94.7%    | 0           |
| `pr-bumps`        | 93.3%    | 0           |
| `review-decision` | 93.6%    | 0           |
| `edges`           | 98.5%    | 0           |
| `diffs`           | 90.9%    | 0           |
| `diff-lines`      | 88.0%    | 0           |
| `limits`          | 92.9%    | 0           |
| `issues`          | 98.2%    | 0           |
| total             | 94.7%    | 0           |

The rest is mostly token scopes, nested repository fields, GraphQL pull request fields not implemented yet (card 027) and declared causes; `mise run fidelity` prints it by area and cause.

## Adding a scenario

1. Write a capture script ([raw captures](raw-captures.md)), with a `note` before each cause, and run it.
2. Add the scenario to `Scenarios()`, and a lab chapter that tells its writes at GitHub's times.
3. `mise run gen`, then `mise run fidelity`. Fix the twin where it's wrong, with a test; declare the rest with a root cause and a backlog card.
4. Rules the replay confirms move from "believed" to "known" in the domain docs.

## Faults

Error shapes are recorded like everything else, and the replay compares status, headers and body. `World.Faults` scripts [fault rules](faults.md) through `/_twin/faults` before the first step, so a step can compare a scripted fault with a captured error. `TestReplayScriptedFault` does it for the anonymous GraphQL rate limit in `reads` (steps 6 and 65): the fault replays exactly as the twin's own answer does, and misplaced onto the next call it diverges there.

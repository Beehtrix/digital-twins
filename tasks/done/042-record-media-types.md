# 042: Record the pull request diff and patch

Depends on: 038

Needs test org: yes, all of it. Run the capture script that card 038 wrote (`scripts/capture/`) as a persona with the lab's tokens.

## Goal

The `.diff` and `.patch` bodies the twin serves for a pull request (card 038, "believed") are checked against real GitHub's, byte for byte, and replay in `mise run fidelity`.

## Context

Card 038 built the `Accept` gate and served `GET /pulls/{n}` with `application/vnd.github.v3.diff` and `.patch` from the git model, following GitHub's docs and git's formats, without a recording. Card 038's Outcome says what it believes and where the script is.

Card 038 wrote `scripts/capture/media-types.sh` (read-only, alpha and anonymous; it reads `sandbox-a` #7, #8 and #9 and `sandbox-b` #3 and #4, so it needs no lab chapter). It already matched GitHub byte for byte on public cli/cli pull requests, anonymously. Things for the recording to settle (see 038's Outcome):

- The abbreviated blob IDs in `index` lines: the twin writes 7 characters, GitHub uses git's automatic length for the repository.
- What GitHub answers for the media types the twin answers 501 for (JSON, 406 or 415), and the `X-GitHub-Media-Type` for a preview.
- `diff-lines` (#8) against the 300-file and 20,000-line limits, where the twin answers 501 from those sizes on.
- 304s on the diff's ETag, and whether one ETag works across representations.

## In scope

- Run the script on the `diffs` and `diff-lines` pull requests: status, `Content-Type`, body, a binary file, a rename, the size cap, the ETag, and how the body relates to the per-file `patch` ([diffs](../../docs/diffs.md)).
- Commit the capture, add the scenario to `internal/fidelity/scenarios.go`, `mise run gen` the recording, and fix or declare every divergence with a root cause.
- Move what's confirmed from believed to captured in [rest-pull-requests.md](../../docs/rest-pull-requests.md).

## Done when

- [ ] The capture replays with nothing unexplained.
- [ ] The docs say what is captured.

## Outcome

Done 2026-12-03 on a machine with the persona tokens (alpha and anonymous, read-only, 74 exchanges, no lab chapter needed). Capture: `captures/20261203T115514Z-media-types`; scenario `media-types` in `internal/fidelity/scenarios.go`; recording generated. `mise run fidelity`: 0 unexplained; the scenario scores 79.3% (the rest is declared not implemented: a commit's or compare's text, the body media types, and the 501s the twin still gives), total 95.4% across 20 scenarios (96.1% before the scenario was added).

**Settled by the recording** ([rest-pull-requests.md](../../docs/rest-pull-requests.md#media-types)):

- The diff and patch were byte for byte GitHub's on `sandbox-a` #7 and #8 (1.2 MB and 66,598 lines), with the 7-character `index` abbreviation matching. Patches differ only in `Date:` lines: GitHub-made commits carry a +11:00 offset, the twin writes UTC (declared; [commit-date-offsets](../backlog/commit-date-offsets.md)).
- **There is no 20,000-line limit** (#8 served whole), so the twin's 501 for it is gone. The 300-file limit stays believed, still 501 ([diff-file-limit](../backlog/diff-file-limit.md)).
- GitHub never answers 406 or 415 for a GitHub media type: previews, `v4`, `+xml`, `sha`, and a diff on an operation with none are all JSON, with `X-GitHub-Media-Type` built from the whole `Accept` (version, dotted params, format; also on errors, not on 302s or a token's 304). `text/html` alone is a 415. A diff anywhere in the header wins, and the text's `Content-Type` is the ranges as asked. `negotiate` was rewritten to this (`mediaChoice`, `mediaWriter`), with tests; `raw`, `text`, `html` and `full` stay 501 because `body_html` and `body_text` aren't modelled.
- ETags: one per representation; `If-None-Match` and `If-Modified-Since` on the diff are 304s.

**Declared** (`declarations_042_media.go`): commit date offsets; `GET /pulls/abc` 500 against 404 ([rest-malformed-path-params](../backlog/rest-malformed-path-params.md)); GitHub's bare 400 body for a bad API version under a diff Accept; X-OAuth-Client-Id on a diff's 304; a weak list ETag, budgets and the edge's 401 headers, with their existing causes.

**For a later card:** the 400 under a diff Accept differs from the reads capture's (`Bad Request` plus `errors`), so GitHub's version error has two shapes, unresolved. New backlog: commit-date-offsets, diff-file-limit.

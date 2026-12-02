# 038: REST media types

Depends on: none

Needs test org: no. Recording the diff and patch is card 042, with the script this card wrote.

## Goal

A REST request that asks for a media type the twin doesn't serve gets "not implemented", never the default JSON. Then the pull request diff and patch, which `gh pr diff` reads, are served as GitHub serves them.

## Context

Found 2026-12-02, pointing the `gh` CLI at the twin (card 041). `gh pr diff 1 -R acme/api` printed the pull request's JSON instead of a diff. gh asks for `GET /repos/{o}/{r}/pulls/{n}` with `Accept: application/vnd.github.v3.diff` (`.patch` for `--patch`), and the twin ignores `Accept` and answers 200 `application/json` (confirmed with curl). That is the plausible-but-wrong answer AGENTS.md rules out, and nothing in the fidelity replay catches it, because no capture asks for a media type.

It isn't only diffs. The REST layer never reads `Accept` except in the ETag key (`internal/github/rest/conditional.go`) and `Vary`. So the other media types GitHub documents get the same silent JSON: `.raw`, `.text`, `.html` and `.full` (which change `body`, or add `body_text` and `body_html`; [domain-pull-requests.md](../../docs/domain-pull-requests.md) lists those fields as not implemented), and `.sha`, `.diff` and `.patch` on commits and compares. See GitHub's [media types](https://docs.github.com/rest/using-the-rest-api/getting-started-with-the-rest-api#media-types) and each operation's page.

## In scope

- **The gate.** Parse `Accept` on every REST request. The default (`application/vnd.github+json`, `application/vnd.github.v3+json`, `application/json`, `*/*`, none) is served as now. A GitHub media type the twin doesn't implement for that operation answers the twin's 501 in the not-implemented shape ([REST codegen](../../docs/rest-codegen.md)), naming the media type. Preview media types (`*-preview`, which gh still sends) are believed to be ignored by GitHub now: keep serving them, and say in the doc that this is believed. A test for each class.
- **Diff and patch for a pull request.** Record `GET /pulls/{n}` with `.diff` and `.patch` on the `diffs` and `diff-lines` pull requests: status, `Content-Type`, the body, how it relates to the per-file `patch` the twin already computes ([diffs](../../docs/diffs.md)), what a binary file or a rename shows, the size cap, and the ETag. Then serve them. The patch is `git format-patch` for each commit; check the commit headers byte for byte against the recording.
- Docs: a media types section in [rest-pull-requests.md](../../docs/rest-pull-requests.md), and what's believed against captured.

## Out of scope

The other media types (`.raw`, `.html`, `.full`, commit `.sha`): the gate turns them into 501, and they become backlog ideas.

## Done when

- [x] No REST request with a non-default GitHub media type gets the default JSON. Each one is either served or a 501.
- [ ] `gh pr diff` and `gh pr diff --patch` against the twin print what they print against GitHub for the same pull request, checked against a recording.
- [ ] The new captures replay in `mise run fidelity` with nothing unexplained.

## Outcome

Offline part done, 2026-12-02, on a machine without the test org's persona tokens. Closed at believed: the recording, and the two boxes above that need it, are card 042.

**Built:**

- **The gate** ([media types](../../docs/rest-pull-requests.md#media-types), `internal/github/rest/media.go`). Every served REST operation parses `Accept`. The defaults, types that aren't GitHub's and previews (believed ignored) get the JSON as before; `diff` and `patch` on `pulls/get` are served; every other GitHub media type (another param, a diff elsewhere, two params, `v4`, `+xml`, one the twin can't read) is the twin's 501 `not implemented: media type <type>`, `GET /rate_limit` included. `TestNegotiate` covers each class; `TestMediaTypeNotImplemented` goes through the handler.
- **Diff and patch for a pull request**, served (not 501) since `gh pr diff` reads them and git's output can be matched exactly. `gitmodel` writes `git diff` and `git format-patch --always --no-signature` from the model (`internal/gitmodel/text.go`; renames now carry their similarity score), for the same merge base, head and commits as the files and commit lists (`prproj.Reader.PullGit`). `TestDiffAndPatchMatchGit` compares both byte for byte with the git binary on 80 random histories and fails if they stop covering a case; the REST tests check headers, ETag and 304, the counts against the pull request's, the commit order, and the binary file. Against a twin seeded with the base world, all twelve pull requests' diff and patch equal git's on a clone, and `gh pr diff` / `gh pr diff --patch` print them.
- **Evidence without the org:** GitHub's diff and patch were observed byte for byte, read-only and anonymously, on 35 public cli/cli pull requests: exactly those two git commands with git's default inter-hunk context (not the files' `--inter-hunk-context=1`), IDs abbreviated by git's automatic rule, and the `Content-Type`, `X-GitHub-Media-Type` and `Last-Modified` the twin sends ([diffs](../../docs/diffs.md#the-whole-diff-and-patch)). Still believed for the test org until recorded.
- **501 rather than guessed:** the patch of a commit that changes a binary file (GitHub's `GIT binary patch` is deflated by its zlib; observed on cli/cli #12866 to differ from local git's), and a diff or patch of 300 files or 20,000 lines or more (GitHub's 406 limits are believed).
- **The recording step:** `scripts/capture/media-types.sh` (read-only, alpha and anonymous, about 90 requests; `lib.sh` gained `ACCEPT=`). Dry-run against a local twin with the paths swapped; not run against GitHub. The replay compares a text body as one string (`internal/fidelity/compare.go`).

**Left for card 042 (needs the test org):**

1. Run `scripts/capture/media-types.sh`. It reads existing pull requests, so it needs no lab chapter.
2. Add the scenario to `internal/fidelity/scenarios.go`, `mise run gen`, `mise run fidelity`, and explain or fix what diverges. Likely: the abbreviation length (GitHub's automatic length for `sandbox-a` may be more than 7), what GitHub answers for the types the twin 501s (415, 406 or JSON), the `X-GitHub-Media-Type` for previews, `diff-lines`' size against the diff limits, and 304s of the diff. Then check `gh pr diff` and `--patch` against the test org and the twin on the same pull request.
3. Move the rules the replay confirms from believed to captured in the docs.

**Found:** `GET /pulls/abc` is a 500 on the twin with or without a media type (ogen's parameter decoding), where GitHub answers 404: [rest-malformed-path-params](../backlog/rest-malformed-path-params.md). The other media types are [rest-media-type-extras](../backlog/rest-media-type-extras.md). Card 041's `gh pr diff` row is now served.

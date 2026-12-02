# 038: REST media types

Depends on: none

Needs test org: for the diff and patch bodies only (record first). The 501 needs nothing.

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

- [ ] No REST request with a non-default GitHub media type gets the default JSON. Each one is either served or a 501.
- [ ] `gh pr diff` and `gh pr diff --patch` against the twin print what they print against GitHub for the same pull request, checked against a recording.
- [ ] The new captures replay in `mise run fidelity` with nothing unexplained.

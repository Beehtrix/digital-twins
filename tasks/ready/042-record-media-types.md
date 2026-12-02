# 042: Record the pull request diff and patch

Depends on: 038

Needs test org: yes, all of it. Run the capture script that card 038 wrote (`scripts/capture/`) as a persona with the lab's tokens.

## Goal

The `.diff` and `.patch` bodies the twin serves for a pull request (card 038, "believed") are checked against real GitHub's, byte for byte, and replay in `mise run fidelity`.

## Context

Card 038 built the `Accept` gate and served `GET /pulls/{n}` with `application/vnd.github.v3.diff` and `.patch` from the git model, following GitHub's docs and git's formats, without a recording. Card 038's Outcome says what it believes and where the script is.

## In scope

- Run the script on the `diffs` and `diff-lines` pull requests: status, `Content-Type`, body, a binary file, a rename, the size cap, the ETag, and how the body relates to the per-file `patch` ([diffs](../../docs/diffs.md)).
- Commit the capture, add the scenario to `internal/fidelity/scenarios.go`, `mise run gen` the recording, and fix or declare every divergence with a root cause.
- Move what's confirmed from believed to captured in [rest-pull-requests.md](../../docs/rest-pull-requests.md).

## Done when

- [ ] The capture replays with nothing unexplained.
- [ ] The docs say what is captured.

# 045: gh CLI against the test org and the twin

Depends on: 041

Needs test org: yes, for the GitHub half. Run the script that card 041 wrote.

## Goal

The gh read commands in card 041 give the same `--json` output against the `ghtwin-lab` repositories as against the twin's lab world, for each persona: differential testing with a real consumer.

## In scope

- Run card 041's script as alpha, bravo, admin and charlie against the lab, and as the same viewers against the twin with the lab world loaded. Normalise as the fidelity replay normalises (IDs, node IDs, timestamps by format and order).
- Save gh's output from GitHub as a recording, so the twin's side reruns with no token, and either add it to `mise run fidelity` or a test in `mise run check`.
- Fix or declare each divergence by root cause; new work beyond a small fix goes to `backlog/`.

## Done when

- [ ] Every command in card 041's table agrees with GitHub, or its difference is declared with a root cause.

## Outcome

Done 2026-12-03, with the test org. `scripts/gh-differential.sh` (card 041's) ran gh 2.105.0 as alpha, bravo, admin and charlie against `ghtwin-lab` (their gh logins, read-only) and against a twin serving the lab world with the same commands, 20 per persona.

**Result: 80 commands, 48 agree and 32 are declared.** Every successful `--json` and text output (`repo list`, `repo view --json`, `repo view` of the private repository, `repo clone`, `ls-remote`, `pr list` in both forms, `pr view --json` of #1 and #11 with commits, comments, files, reviews, `mergeStateStatus`, reactions and the rest, `pr diff`, `auth status` with its scopes) is identical after normalising. That includes the card 041 follow-ups (`messageBody`, `Commit.authors`, `includesCreatedEdit`, the merge methods). charlie gets the same "Could not resolve to a Repository" for `private-sandbox`. The 32 declared are 8 per persona: `repo view` (default, `repos/get-readme`: backlog repository-contents-api), `pr status` (search, checks and `baseRef`), `pr view` and `pr view --comments` for both PRs, and `pr checks` for both (`Commit.statusCheckRollup`: checks aren't a domain, backlog checks-domain). No small fix was needed, and no new backlog card.

**Recording and test.** GitHub's raw output is `cmd/github-twin/testdata/gh-differential/<persona>/NN-name.{out,err,exit}`; it holds only the test accounts' noreply emails. `TestGhDifferential` (`cmd/github-twin/gh_differential_test.go`, in `mise run check` and `verify` with the pinned gh, about 9 s) runs the script's twin side and compares file by file after normalising timestamps (by format, not order), SHAs, node IDs, noreply numbers and comment fragment IDs, with JSON by value. A declaration also fails if the twin starts succeeding or GitHub's recorded message changes. It is a test, not a `mise run fidelity` scenario, because it compares gh's text output, not request and response steps. Recipe, table and re-recording steps are in [server.md](../../docs/server.md#gh-against-the-lab-github-and-the-twin).

**Not compared, and found.**

- Commit SHAs differ (the lab world's commits are the twin's own); diffs and blob hashes agree.
- `pushedAt` differs by a second.
- On the twin only, git prints `warning: redirecting to .../sandbox-a.git/` for the clone. curl sees a 200, so it isn't the twin: believed to be the harness's token-bearing `insteadOf` URL, not traced.

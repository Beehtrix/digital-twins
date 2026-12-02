# 041: The gh CLI as a consumer

Depends on: 037, 038, 039, 040

Needs test org: no. Comparing gh's output against the test org is card 045.

## Goal

The everyday read commands of the `gh` CLI work against the twin with no change to gh: `auth status`, `repo list`, `repo view`, `repo clone`, `pr list`, `pr view`, `pr diff`, `pr checks` and `pr status`. Where one can't work yet, it fails with the twin's "not implemented", naming the field.

## Context

gh is a widely used consumer that switches between GraphQL and REST, so it is a good check on the "consumers can't tell the difference" goal. On 2026-12-02 it was run against the twin, built from `04f4d7c` and seeded with the base world.

**Pointing gh at the twin.** gh treats the host `github.localhost` as plain HTTP to `api.github.localhost` on port 80 (REST at `/`, GraphQL at `/graphql`). macOS refuses an unprivileged bind to port 80. Go's HTTP client sends `api.github.localhost` through `HTTP_PROXY`, because Go bypasses the proxy only for a literal `localhost` or a loopback IP. So with the twin on any port, these settings work, with no root access and no `/etc/hosts` change:

```sh
github-twin -addr 127.0.0.1:8090 -seed-file internal/world/base.jsonl
export HTTP_PROXY=http://127.0.0.1:8090 GH_HOST=github.localhost GH_TOKEN=fake-token-alice \
       GH_CONFIG_DIR="$(mktemp -d)" GH_NO_UPDATE_NOTIFIER=1 GH_PROMPT_DISABLED=1
```

The twin gets absolute-form proxy requests with `Host: api.github.localhost`, so the URLs it writes are rooted there, which is what gh expects. Without `--hostname github.localhost`, `gh auth status` also sends `GH_TOKEN` to api.github.com: harmless for a fake token, but never do it with a real one. git clones go to `http://127.0.0.1:8090/<owner>/<repo>.git`, with the token as Basic's password ([git](../../docs/git.md)).

**What worked:** `gh api` against implemented REST, with `--paginate` following `Link`; `gh repo list` for an org and a user; `gh pr list --json` (number, title, author, state, updatedAt, reviewDecision, mergeable, labels, refs, draft, mergedAt, mergedBy, `--state all/merged`); `gh pr view --json` for core fields, files, reviews, latestReviews, assignees, milestone and reactionGroups; `gh api graphql`; visibility (erin can't see `acme/ops`); `git clone` of a public and a private repository, with `refs/pull/1/head` equal to the API's `head.sha`.

**What failed**, and why:

| Command | Cause | Where |
| --- | --- | --- |
| `gh auth status` | `GET /` not implemented | 040 |
| `gh pr view` (default), `--json reviewRequests` | Validation stricter than GitHub's | 039 |
| `gh pr diff` | `Accept` ignored, JSON printed as the diff | 038 |
| `gh pr list`, `gh pr status` (default) | `PullRequest.headRepositoryOwner` | 037 |
| `gh repo view` (default) | `repos/get-readme` (REST) | backlog: repository-contents-api |
| `gh repo view --json …stargazerCount` | `Repository.stargazerCount` | here |
| `gh repo clone` | `Repository.mergeCommitAllowed`, `rebaseMergeAllowed`, `squashMergeAllowed` | here (031 may model them) |
| `gh pr view --json commits` | `Commit.authors`, `Commit.messageBody`, and the like | here |
| `gh pr view --json comments`, `--comments` | `IssueComment.includesCreatedEdit`, `isMinimized`, `minimizedReason`, `viewerDidAuthor` | here |
| `gh pr view` (default, after 039) | `PullRequest.autoMergeRequest`, `maintainerCanModify`, `headRepositoryOwner` (037), the `IssueComment` fields above, `Commit.statusCheckRollup` | here, except checks |
| `gh pr checks`, `--json statusCheckRollup` | `Commit.statusCheckRollup`: checks aren't a domain yet | stays not implemented, a backlog idea |
| `gh pr list --search/--author`, `gh search prs`, `gh issue list` | `Query.search`, `search/issues`, `Repository.issues`: outside the domains | stays not implemented |

gh prints `Token scopes` only for tokens that start `ghp_` or `gho_` (found by card 040). The base world's `fake-token-*` tokens log in but show no scopes, so the test should issue a `gho_`-style token through `POST /_twin/events` (`token_issued`), or the base world should give its personas such tokens.

Card 039 saved the 243 queries gh 2.105.0 sends to `internal/github/graphql/testdata/gh-queries.json` (`scripts/gh-queries.sh` makes them) and checks they fail only with "not implemented". Start from that set.

## In scope

- A test that runs a pinned gh (add it to `mise.toml`) against a twin on a free port with the settings above, runs each command in the table as each base-world viewer, and checks the outcome: the command succeeds, or it fails with "not implemented" naming a field the table expects. A new failure of any other kind fails the test. gh's own output (`--json`) gives the assertions.
- Implement the fields marked "here", each in both APIs where both have it ([API agreement](../../docs/api-agreement.md)), from captures where a rule is involved.
- Document the recipe in [server.md](../../docs/server.md) ("Pointing gh at the twin"), and maybe a `mise run gh-twin` task that starts the twin and prints the exports.
- A script for card 045 that runs the same commands as the personas against the lab repositories and as the same viewers against the twin's lab world, saving gh's `--json` output; only the GitHub half needs the org.

## Out of scope

Write commands (`pr create`, `pr review`, `pr merge`, `pr comment`), which wait for [writes and webhooks](../backlog/writes-and-webhooks.md). `gh pr checkout` beyond the clone itself.

## Done when

- [ ] The test runs in `mise run check` and passes.
- [ ] Every row marked "here" or with a card number succeeds against the twin. The rest fail with "not implemented".
- [ ] server.md documents the recipe.

## Outcome

Done 2026-12-02, offline (no test org). gh 2.105.0 is pinned in `mise.toml`, and `cmd/github-twin/gh_test.go` (`TestGhCLI`) runs it against the binary's own `run`, serving the base world on a free port, as every viewer but anonymous, in about 5 s.

**The test.**

- Each viewer runs 24 commands: card 041's table plus the private repository (`repo clone acme/ops`, `pr list -R acme/ops`), `pr diff --patch` and `repo list` with no owner.
- A command must succeed and agree with the twin's REST API (the repository and pull request lists, `repo view`'s fields, PR 9's commits and comments, the diff and patch byte for byte, and `refs/pull/1/head` in the clone against `head.sha`), or fail with GitHub's own error for that viewer (the bot's `Resource not accessible by integration`, a hidden repository's `Could not resolve to a Repository`), or fail with "not implemented" naming only the fields the table expects. Anything else fails.
- **Runs only with the pinned gh.** Outside mise, a missing gh or another version skips the test. `mise run check` and `verify` set `TWIN_GH_REQUIRED`, which makes it fail instead. It is in `go test ./...`, not a task of its own.
- **Hermetic.** Each gh and git gets an environment built from scratch: `PATH`, a fresh `HOME`, `XDG_*`, `GH_CONFIG_DIR` and `GIT_CONFIG_GLOBAL`, `GIT_CONFIG_NOSYSTEM`, `GH_HOST=github.localhost`, a twin token, `HTTP_PROXY` to the twin, and `HTTPS_PROXY` and `ALL_PROXY` on closed port 9. There is no `GITHUB_TOKEN` or `GH_ENTERPRISE_TOKEN`, and `run` refuses an unsafe `GH_HOST` and `auth status` without `--hostname`. Anonymous is left out: gh has no anonymous mode, and with no token it sends an empty `Authorization` header.
- **Tokens.** The test issues each user a `gho_twin_<login>` token through `POST /_twin/events`, with `world.Scopes`, so `auth status` shows `Token scopes`. The bot keeps its base-world token. The base world is unchanged.
- **Private clones.** gh's credential helper answers only `https`, and gh clones `github.localhost` over `http`, so git gets the token through an `insteadOf` URL (in server.md's recipe). This is gh's quirk, not the twin's.

**Implemented (GraphQL; believed unless said):**

| Field | Value | REST counterpart |
| --- | --- | --- |
| `Repository.stargazerCount` | 0, a documented constant | `stargazers_count`, now an agreement column |
| `mergeCommitAllowed`, `rebaseMergeAllowed`, `squashMergeAllowed` | true, from `orgproj.Repo.MergeMethods`. GitHub's defaults are captured on REST; that GraphQL shows them to every reader is believed, since gh's `repo clone` reads them and works for anyone | `allow_merge_commit`, `allow_squash_merge`, `allow_rebase_merge`, now served on `GET /repos/{o}/{r}` to a viewer with push (captured), as agreement columns with a declared difference below push |
| `PullRequest.autoMergeRequest` | null | `auto_merge`, an agreement column |
| `IssueComment.isMinimized`, `minimizedReason` | false, null | `minimized`, agreement columns |
| `IssueComment.includesCreatedEdit` | whether the comment was edited | none |
| `IssueComment.viewerDidAuthor` | a resolver | none |
| `Commit.messageBody` | the rest after the headline; `…` and the cut tail when the headline was cut | none |
| `Commit.authors` | a positional connection: the git author, then each distinct `Co-authored-by` trailer of the last paragraph, mapped to accounts by email (`prproj.Reader.Authors`, `Commit.CoAuthors`) | none |

`TestNoMergeMethodCause` guards the constants. `gh_fields_test.go` covers each field. `TestFieldsOutsideTheDomainAreNotImplemented` now uses `diskUsage`.

**gh against the twin now** (the same for every viewer except where noted):

| Command | Result |
| --- | --- |
| `auth status --hostname github.localhost` | works; the bot gets GitHub's refusal |
| `repo list acme`, `repo list` | work; the bot can't list its own (`viewer`) |
| `repo view --json …` | works |
| `repo view` | not implemented: `repos/get-readme` (REST) |
| `repo clone` (public and private) | works |
| `pr list`, `--state`, `--json …` | works |
| `pr view --json …` (commits, comments, reviewRequests, autoMergeRequest, …) | works |
| `pr view`, `--comments`, `--json statusCheckRollup`, `pr checks` | not implemented: `Commit.statusCheckRollup` |
| `pr diff`, `--patch` | works |
| `pr status` | not implemented: `Query.search`, `Commit.statusCheckRollup`, `PullRequest.baseRef` |
| `pr list --author`, `search prs` | not implemented: `Query.search`, `/search/issues` |
| `issue list` | not implemented: `Repository.issues` |

**Where this differs from the card.**

- `gh pr status`'s row is wrong: gh's `PullRequestStatus` query always reads `search` and `statusCheckRollup`, so it can't work until search and checks are domains. `PullRequest.baseRef { branchProtectionRule }` is left too.
- The default `gh pr view` needs the checks too.
- The rows marked "here" all work.

**REST's merge methods.** `full-repository` now serves `allow_merge_commit`, `allow_squash_merge` and `allow_rebase_merge` to a viewer with push, as captured (alpha and admin got them, charlie with read and anonymous didn't). `TestRepresentationFields` pins the keys for push, read and anonymous. The rest of that group (auto-merge, delete branch on merge, the squash and merge commit titles) is [rest-merge-settings](../backlog/rest-merge-settings.md). Fetching the pinned REST descriptions (`specs/github/refresh.sh`) was refused on this machine, so to regenerate REST they were copied from a sibling worktree and checked against `pins.env`'s checksums.

**Verify and fidelity.** `mise run verify` passes, with the copied REST descriptions and `TWIN_GH_REQUIRED=1` (so `TestGhCLI` ran with the pinned gh). `mise run fidelity` passes: total 96.1% before and after, 1405 steps and 219441 values, diverged 8511 → 8460 (the three REST merge methods now scored), 0 unexplained.

**Also built.**

- server.md "Pointing gh at the twin": the recipe, the safety settings, tokens, clones, the bot, and the table.
- `mise run gh-twin` (`scripts/gh-twin.sh`) serves the base world and prints the exports.
- **Card 045:** `scripts/gh-differential.sh github|twin OUT_DIR` runs the same commands as alpha, bravo, admin and charlie against `ghtwin-lab` (the personas' gh logins) or against a twin serving the lab world (`go run ./cmd/fidelity lab-seed FILE` is new). It saves each command's out, err and exit status. Not run, as asked, beyond shellcheck. `lab-seed` and the lab world through gh were checked by hand.

**Backlog:** [rest-merge-settings](../backlog/rest-merge-settings.md), [squash-co-authors](../backlog/squash-co-authors.md) (also the unconfirmed `Commit.authors` details) and [checks-domain](../backlog/checks-domain.md).

**For card 045:** check `messageBody`'s cut, the co-author rules, `includesCreatedEdit` and the merge methods for a reader against GitHub.

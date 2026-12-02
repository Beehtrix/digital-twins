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

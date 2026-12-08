# 086: Milestone 1's fixable values

Depends on: 083

Needs test org: no for the fixes; settling which user-search rule is right needs `scripts/capture/search.sh` (card 049's run).

## Goal

Milestone 1's block in `mise run fidelity` reads 0 fixable: every remaining declared cause is fixed in the twin or the replay, or shown to be GitHub's own nondeterminism and moved to `nothingToFix` with its evidence.

## Context

After card 083, milestone 1 has 420 fixable values, all in `org-users` (`internal/fidelity/declarations_049_milestone1.go`, `declarations_071_search.go`; `nothingToFix` in `milestones.go`):

- **282, `causeLegacyAccountNode`**: GitHub's first organisations and users (`GET /organizations`, `GET /users`, `GET /user/1`) keep legacy node IDs (`MDQ6VXNlcjE=` is `04:User1`), and the normaliser replaced small database IDs inside the recorded base64, so the recorded value isn't a template. Two halves: the twin gives the lab's first users and organisations legacy IDs (in both APIs, as GitHub does; `X-Github-Next-Global-ID: 1` gives the new form over REST, see docs/domain-pull-requests.md), and the normaliser stops mangling node IDs (a recording version bump, regenerate every recording). Backlog: `graphql-legacy-node-ids`.
- **108, `causeSmallNumber`**: `organization-roles/1` is sent before any answer gave user 1, so the replay can't bind the 1. A replay fix: a path number that no earlier answer gave and that the capture's own later answers give to a different kind of thing shouldn't be bound to that later ID (or: bind path numbers only to IDs of the kind the path's segment names).
- **24, `causeUserSearchOrder`**: four users with equal scores, and more than one rule fits GitHub's order. Implement the rule that fits (and that fits the repository searches' best-match ties, if one does), label it believed, and keep the note that `search.sh` tells them apart.
- **6, `causeColumn`**: GitHub's GraphQL error column. The declaration says no one rule fits every capture; look again across every capture with GraphQL errors (`org-users`, `org-reads`, `graphql-shape`, `scopes`) for a rule (for example: the offset is from the start of the query when the field is inside a selection set opened on an earlier line). If there is one, implement it; if there truly isn't, say why with the evidence, and move the cause to `nothingToFix` only with the orchestrator's agreement.

## Out of scope

- Causes outside milestone 1's scenarios.

## Done when

- [x] Milestone 1's values line reads 0 fixable (or only a cause the orchestrator agreed to move, with evidence in the card).
- [x] `mise run verify` and `mise run fidelity` pass, with 0 unexplained across every milestone.

## Outcome

Done 2026-12-09, offline from `captures/`. All four causes are fixed in the twin or the normaliser; none moved to `nothingToFix`. Recording version 8 to 9, every recording regenerated (`go run ./cmd/fidelity record`).

- **282, `causeLegacyAccountNode`: fixed.**
  - Normaliser: a string under a node key that decodes as a legacy ID (`0`, the type name's length, `:`, the type; `MDQ6VXNlcjE=` is `04:User1`) is a node placeholder tagged `legacy-<Type>` (`{{node:41:legacy-User}}`), and its insides are no longer searched for IDs. The match needs the twin's value to be a legacy ID of the same type. This renumbers later node placeholders in recordings that hold legacy IDs (web-flow in the git commit answers, `cli/cli`'s comments in `pr-orders`, the scopes capture's old commit); nothing else changes.
  - Twin: `orgproj.Actor.Legacy` (from the account's `created_at`, on every scan of an account, a repository's owner, a team's, an App's and a key's owner) makes `Actor.NodeID` give `ids.LegacyNode`. The cutoff `orgproj.LegacyNodesBefore` is 2021-01-01, **believed**: the captures show every account up to ID 59,704,711 (`cli`, 2020) legacy and every one from 228,642,342 (2025) new. In the lab that is mojombo, defunkt, pjhyett and the first organisations (card 067); the personas, strangers and the acme world (2025) are after it. REST gives the new form with `X-Github-Next-Global-ID: 1` (`exchange.accountNode`, observed per docs/domain-pull-requests.md). GraphQL's `id` is the legacy one too, and `ids.ParseNode` reads an account's legacy ID, so `node(id:)`, `nodes(ids:)` and every mutation's ID argument take either form (believed; no deprecation warning). Tests: `ids` (observed IDs round-trip, other legacy shapes refused), REST and GraphQL `TestOldAccountsKeepLegacyNodeIDs`.
  - Left (backlog `graphql-legacy-node-ids`, updated): other types' legacy IDs on input, the warning, GraphQL's `X-Github-Next-Global-ID`, and commits. The scopes capture's 2020 commit is still declared (`causeLegacyNode`), now as a `format` divergence (3 values, milestone 0).
- **108, `causeSmallNumber`: fixed in the normaliser.** A number in a request's path is bound to an ID only once an earlier answer gave it. Across every capture this changes only `org-users` 022, 054, 086 and 118 (`organization-roles/1` before `GET /users` gives user 1, now sent as 1, and matching GitHub's 404 exactly) and `issues-rest` 062 (`PATCH .../issues/6`, an issue number that is also some ID; still a 501).
- **24, `causeUserSearchOrder`: fixed, believed.** User search's best match is public repositories, then ID, both descending (`search.bestMatchUsers`, the same order as `sort=repositories`). It fits the one captured order (`ghtwin-lab` with 2 public repositories, then bravo, alpha and admin, newest first). "Organisations first, then users newest first" fits it too. The repository searches' ties fit no rule (`causeBestMatch`, unchanged), so no one rule covers both. `scripts/capture/search.sh` settles it (with a persona owning a public repository). The flagged charlie is still the declared extra item, now with no tie moves.
- **6, `causeColumn`: fixed, a rule found.** On the **last line of a query of more than one line**, GitHub's column is the field's 1-based offset from the start of the query. On any other line it is the true column. This fits every error location in every capture: 1219's `pendingMembers` on line 5 of 5 at 420 against `requiresTwoFactorAuthentication` on line 2 of 5 at 3; 1224 and 1250's `collaborators` on line 3 of 3 at 301 and 296; `org-reads` 052 to 054's errors on line 3 of 5 at their true 9 and 29; and every one-line query, where the two agree. `graphql.githubLocations` applies it to every error the twin writes. A parse error's `at [l, c]` message is left alone (no capture shows one on a later line). Why GitHub counts so is unknown, so the rule is believed beyond these captures.
- **Docs**: `docs/fidelity.md` (the node class, the path rule, the causes table), `docs/graphql-organisation.md` (error columns, legacy IDs), `docs/rest-organisation.md` (legacy node IDs, the user search order), `docs/domain-pull-requests.md`.
- **Agreement**: selection, sampling and skips are unchanged. The acme world has no account before 2021, so its comparisons see no legacy ID. mutants: run by the orchestrator at the end.
- **Fidelity** (`mise run fidelity`, exit 0), milestone 1's values:
  - before: 155,492 compared, 154,221 matched, 0 not implemented, 420 fixable, 851 nothing to fix, 0 unexplained;
  - after: 155,468 compared, 154,617 matched, 0 not implemented, 0 fixable, 851 nothing to fix, 0 unexplained;
  - 24 fewer values are compared because the tie moves no longer count;
  - `org-users` went from 99.2% to 99.5%, and the total from 78.2% to 78.3%, with 0 unexplained in every milestone;
  - still not MET: 44 GraphQL fields remain, which is card 085's work.
- **Checks.** `mise run check` ran once and found four lint issues (a non-canonical header name and three unchecked type assertions in the tests), which were fixed. `mise run verify` passes and changed nothing.

### Addendum (review fixes)

The first bullet's "nothing else changes" undercounts: version 9 tags every legacy ID the normaliser meets, and the recordings hold more than web-flow, `cli/cli`'s comments and the scopes commit. The other `legacy-<Type>` placeholders are:

- `merge-ok` (steps 5, 30, 55, 73), `new-repos` (19, 42) and `forks` (one step): web-flow as a merge's or a web commit's committer, `legacy-User`;
- `pr-bumps` 165 and 174: the commits created with 2021 and 2020 dates ("Old dates, same tree", "Rewritten with old dates"), `legacy-Commit`;
- `pr-orders`: beyond `cli/cli`'s comments (`legacy-IssueComment`), their authors and other legacy users (probablycorey, mislav, vilmibm, tierninho, ampinsk and ten more), the `cli` organisation and repository (`legacy-Organization`, `legacy-Repository`), and the repository's MIT license (`legacy-License`);
- `org-users` and `git-rest`: the first users and organisations (card 067), and git-rest's old commits.

`pr-bumps`' values didn't regress: `mise run fidelity` gives the same line on this branch as on main (91.7%, 48,813 values, 4,032 diverged, 0 unexplained). The `legacy-<Type>` placeholder checks the ID's type, not the database ID inside it against the bound `{{id:N}}`: that number is dropped when the ID becomes a placeholder, so checking it would need the recording to keep it (a version bump and every recording regenerated), left for now.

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

- [ ] Milestone 1's values line reads 0 fixable (or only a cause the orchestrator agreed to move, with evidence in the card).
- [ ] `mise run verify` and `mise run fidelity` pass, with 0 unexplained across every milestone.

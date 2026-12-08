# 072: Repository create and delete, the first writes

Depends on: 063

Needs test org: to record `repos/create-for-authenticated-user` and `createRepository`, and every write in `2026-03-10` (the earlier scenarios recorded creates and deletes in `2022-11-28` only). `org-writes.sh` has them, blocked until the invitation-limit window and a run as `admin`.

## Goal

The twin takes its first writes: creating a repository in an organisation or for the viewer, and deleting one, over REST and GraphQL, through the command handler pattern. The replay sends the recorded writes instead of telling them in the lab, and the pattern is in place for every later write card.

## Context

- [Event log: writes](../../docs/event-log.md#writes): authenticate; check permission (404 if the viewer can't see the resource, 403 if it can see but may not change it); validate (422 in GitHub's `errors[]` shape); append one event stamped with the clock's now through the one append function; answer from the projection. No write is implemented yet.
- [Fidelity: writes](../../docs/fidelity.md#writes): a card that implements a write adds a line to `WriteEffects` (`internal/fidelity/writes.go`) mapping the operation to the event types its handler appends; `lab.NewPlan` and `Plan.Without` drop the lab acts that told those events, and the replay sends the recorded request. `TestWriteEffects` checks the lines.
- Recorded in `2022-11-28` only: `repos/create-in-org` in `new-repos`, `git-rest`, `issues`, `issues-rest` and `issues-graphql`; `repos/delete` in `new-repos` and `forks`. The issues scenarios' repository creation moves into the replay too, so check milestone 2's scenarios still replay.
- Events exist: `RepoCreated`, `RepoDeleted` (`internal/eventlog/orgdomain`). [Server](../../docs/server.md) serialises every request under one mutex.
- `docs/raw-captures.md` (what the captures show): GitHub's 422 for a duplicate name, its messages for an invalid name, what a member may create per `members_can_create_repositories`.

## In scope

- `repos/create-in-org` (`POST /orgs/{org}/repos`), `repos/create-for-authenticated-user` (`POST /user/repos`), `repos/delete` (`DELETE /repos/{o}/{r}`): permission rules from the organisation's settings and the viewer's role and token scopes (`repo`, `delete_repo`), validation and its error shapes as recorded, `auto_init` (an initial commit written through `gitmodel`, the README as GitHub makes it, believed), `gitignore_template` and `license_template` as "not implemented" unless recorded, the 201 body and `Location` header from the projection.
- GraphQL `createRepository`, with its errors in GitHub's shape (recorded in `org-writes.sh`'s GraphQL block, not yet run: believed from the schema until then). The mutation gate in `fields.txt` lets it through.
- The write path's shared pieces, written once for later cards: a handler helper (authenticate, permission, validate, append, answer), the 422 `errors[]` builder, the GraphQL mutation error shape, how a write takes the clock's now, and a test helper for "this write appended exactly these events". Document them in [event log](../../docs/event-log.md#writes) and [server](../../docs/server.md).
- `WriteEffects` lines for the three operations; the lab drops its repository-creation and deletion acts where the replay now sends the write.
- Deleting a repository removes it from every list, read and clone; a second delete is 404, as recorded.
- Agreement: a write made through REST is read back through GraphQL and the other way, in the base world ([api-agreement](../../docs/api-agreement.md)).

## Out of scope

- Repository settings, archive and visibility writes (card 073). Templates, generating from a template, and transfers (out of milestone 1).

## Done when

- [ ] The three REST operations and `createRepository` are implemented; their recorded steps replay as writes and match.
- [ ] Milestone 2's scenarios that create repositories still replay with no new divergence.
- [ ] The write helpers are documented, and `TestWriteEffects` covers the new lines.
- [ ] This card's share of milestone 1's divergences is fixed or declared, no new unexplained divergence appears, and `mise run verify` passes.

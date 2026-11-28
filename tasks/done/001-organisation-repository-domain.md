# 001: Organisation and repository domain

Depends on: none

## Goal

A written model of GitHub's organisation domain (organisations, repositories, actors, membership and repository permissions), taken from GitHub's own specs and docs, that the rest of the twin is built against. It describes GitHub, not what any one consumer calls.

## Context

The twin is scoped by GitHub domains, and each domain in scope is served over both GraphQL and REST from one projection (see [AGENTS.md](../../AGENTS.md)). The organisation domain comes first (see [the decision](../../docs/organisation-domain-first.md)). Every other domain hangs off it, consumers start every sync with it, and the [test org](../../docs/test-org.md) can record all of it today. Pull requests follow in card 016.

The hard part is that what you see depends on who you are. An owner, a member, an outside collaborator, a non-member, an anonymous caller and an App installation all get different answers from the same endpoint: 404 rather than 403 for a private repo, hidden private memberships, a `permissions` object that depends on the viewer, and App access that depends on the App's permissions.

Sources: GitHub's [GraphQL public schema](https://docs.github.com/en/graphql/overview/public-schema), the [REST OpenAPI description](https://github.com/github/rest-api-description), and GitHub's REST and GraphQL docs.

## In scope

- Vendor the specs into `specs/github/`, pinned to a version, with a script that refreshes them reproducibly. If a spec is too large to commit sensibly, commit the script and a checksum instead, and say why.
- `docs/domain.md`, laid out so later domains (pull requests first) add sections to it, covering:
  - **Organisations.** Profile fields, plan, base repository permission, member privileges as far as they affect reads.
  - **Repositories.** Owner, visibility (public and private; `internal` is a known gap), default branch, fork flag, feature flags (`has_issues` and so on), timestamps (`created_at`, `updated_at`, `pushed_at`).
  - **Actors.** Users, bots and Apps, and the viewer: who a token acts as.
  - **Membership.** Roles (owner, member), state (active, pending), public and private membership.
  - **Repository permissions.** Base permission, direct collaborators, outside collaborators, the permission levels (read, triage, write, maintain, admin), and the viewer's effective permission.
- For each entity:
  - Its relationships.
  - The causes that change it: the events, and which actor can cause them.
  - Its derived state (e.g. effective permission, counts, timestamps) and the rules we know or believe, marked as known or believed.
  - Its core fields: the ones v1 models. Every other field on the type is "not implemented" (see AGENTS.md).
  - Its GraphQL type and connections, and its REST endpoints and representation, side by side, with where they differ: IDs (database IDs vs node IDs, and the node ID format), pagination (cursors vs `Link` headers and page numbers), ordering, and fields that exist on only one side.
- **A visibility matrix.** For each read, what each kind of viewer gets: owner, member, outside collaborator, non-member, anonymous, and App installation (with and without the relevant permission). Include status codes and error shapes.
- A list of open questions for fidelity testing to settle. The test org can answer them now (see test-org.md), so say which viewer settles each one.

## Out of scope

- Any Go code.
- Teams (note them only where they shape the model), and enterprise features (see the known gaps in test-org.md).
- Writes, webhooks, and the pull request domain (card 016).

## Done when

- [x] Specs are vendored or fetchable at a pinned version.
- [x] `docs/domain.md` covers every entity above with relationships, causes, derived state, core fields, and the GraphQL and REST mapping.
- [x] The visibility matrix covers every read in the core.
- [x] Known vs believed rules are distinguished, and open questions are listed.
- [x] Linked from the Docs section of AGENTS.md.

## Outcome

Done 2026-11-28.

- **Specs pinned in `specs/github/`.** The GraphQL public schema (fpt) is committed as `schema.docs.graphql` (1.6 MB). docs.github.com serves it at an unversioned URL, so the committed copy is the pin, guarded by a checksum. The REST OpenAPI description is 14 MB and changes daily, so it isn't committed: `pins.env` records the `github/rest-api-description` commit (`d560905`) and sha256, `refresh.sh` fetches it (gitignored) and verifies both specs, and `refresh.sh update` moves the pins. Public, unauthenticated downloads only.
- **`docs/domain.md`** covers organisation, repository, actor, membership and repository permissions: relationships, causes, derived state, core fields, and GraphQL and REST side by side. It has a visibility matrix (seven viewer kinds), error shapes, pagination, and 35 open questions grouped by the viewer whose recording settles each. Linked from AGENTS.md.
- **Nothing is "known".** test-org.md records setup observations, not recordings, so every rule is believed and cites the spec or doc it comes from.
- **Facts found in the specs that later cards should know:**
  - GraphQL `Organization` has no plan and no base repository permission; these are REST only (so card 010 can't serve them).
  - GraphQL `Repository.viewerPermission` is null for an App, per the schema.
  - GraphQL `viewer` is typed `User!`, which is awkward for installation tokens.
  - GraphQL has no outside-collaborator list on `Organization`, only `Repository.collaborators(affiliation: OUTSIDE)`.
  - REST field names for permission levels differ between `pull`/`push` and `read`/`write`.
- **Needs test org setup before recording:** an outside collaborator (`ghtwin-outsider` invited to `private-sandbox`), a read-only member, a pending invitation (`bravo` or `charlie`), and a narrower App for the "not permitted" cells.
- **Decisions left open for cards 004, 011 and 010:** how a REST object represents unimplemented fields the OpenAPI schema requires; the REST status for "not implemented" (501 proposed); the App's `viewer` in GraphQL. Listed in domain.md.
- **`mise run verify`** wasn't available while this card was written (card 002 added it in parallel). After rebasing onto card 002, `mise run verify` passes; oxfmt reformatted three tables in `domain.md`.
- **Possibly out of date:** card 003's "Risk" note on spec size can now use the real figures (76,600 lines, 14 MB OpenAPI). Cards 010 and 011 should treat domain.md's core fields as the scope, and its open questions as the first fidelity scenarios.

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

- [ ] Specs are vendored or fetchable at a pinned version.
- [ ] `docs/domain.md` covers every entity above with relationships, causes, derived state, core fields, and the GraphQL and REST mapping.
- [ ] The visibility matrix covers every read in the core.
- [ ] Known vs believed rules are distinguished, and open questions are listed.
- [ ] Linked from the Docs section of AGENTS.md.

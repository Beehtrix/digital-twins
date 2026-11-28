# 001: Pull request domain

Depends on: none

## Goal

A written model of GitHub's pull request domain, taken from GitHub's own specs and docs, that the rest of the twin is built against. It describes GitHub, not what any one consumer calls.

## Context

The twin is scoped by GitHub domains, and each domain in scope is served over both GraphQL and REST from one projection (see [AGENTS.md](../../AGENTS.md)). Consumers may switch between GraphQL and REST, so the twin must not be shaped by one consumer's queries. A consumer's sync shows which areas matter, but it isn't the spec: use it to sanity check coverage, not to decide fields.

Sources: GitHub's [GraphQL public schema](https://docs.github.com/en/graphql/overview/public-schema), the [REST OpenAPI description](https://github.com/github/rest-api-description), and GitHub's REST and GraphQL docs.

## In scope

- Vendor the specs into `specs/github/`, pinned to a version, with a script that refreshes them reproducibly. If a spec is too large to commit sensibly, commit the script and a checksum instead, and say why.
- `docs/domain.md` covering these areas: organisations and repositories; users, bots and Apps as actors; pull requests (state, labels, milestones, merge information); changed files; issue comments on PRs; reviews; review threads and review comments; reactions; commits on a PR. For each entity:
  - Its relationships (e.g. a review comment belongs to a thread, which belongs to a PR).
  - The causes that change it: the events, and which actor can cause them.
  - Its derived state (e.g. `updatedAt`, counts, `reviewDecision`, `isOutdated`) and the rules we know or believe, marked as known or believed.
  - Its core fields: the ones v1 models. Every other field on the type is "not implemented" (see AGENTS.md).
  - Its GraphQL type and connections, and its REST endpoints and representation, side by side, with where they differ: IDs (database IDs vs node IDs, and the node ID format), pagination (cursors vs `Link` headers and page numbers), ordering, and fields that exist on only one side.
- A list of open questions for fidelity testing to settle.

## Out of scope

- Any Go code.
- Write operations, webhooks, Copilot, git clones: note them only where they shape the model.

## Done when

- [ ] Specs are vendored or fetchable at a pinned version.
- [ ] `docs/domain.md` covers every entity above with relationships, causes, derived state, core fields, and the GraphQL and REST mapping.
- [ ] Known vs believed rules are distinguished, and open questions are listed.
- [ ] Linked from the Docs section of AGENTS.md.

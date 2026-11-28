# 016: Pull request domain

Depends on: 001

## Goal

Extend `docs/domain.md` with GitHub's pull request domain, built on the organisation domain from card 001. It describes GitHub, not what any one consumer calls.

## Context

The pull request domain is the second domain (see [the decision](../../docs/organisation-domain-first.md)). Organisations, repositories, actors and permissions are already modelled, so this card adds the pull request entities on top of them. It inherits the visibility rules: who can see a PR follows from who can see its repo.

A consumer's sync shows which areas matter, but it isn't the spec: use it to sanity check coverage, not to decide fields. Sources: the specs vendored in card 001, and GitHub's REST and GraphQL docs.

## In scope

- `docs/domain.md` sections for:
  - pull requests (state, labels, milestones, merge information)
  - changed files
  - issue comments on PRs
  - reviews
  - review threads and review comments
  - reactions
  - commits on a PR
- For each entity, the same as card 001:
  - relationships (e.g. a review comment belongs to a thread, which belongs to a PR)
  - causes and actors
  - derived state (e.g. `updatedAt`, counts, `reviewDecision`, `isOutdated`), with rules marked known or believed
  - core fields
  - the GraphQL and REST mapping side by side, with where they differ
- `authorAssociation` and how it follows from the organisation domain.
- Open questions for fidelity testing, saying which personas each needs. Several need reviewers other than the author (see [test-org.md](../../docs/test-org.md)).

## Out of scope

- Any Go code.
- Write operations, webhooks, Copilot, git clones: note them only where they shape the model.

## Done when

- [ ] `docs/domain.md` covers every entity above with relationships, causes, derived state, core fields, and the GraphQL and REST mapping.
- [ ] Known vs believed rules are distinguished, and open questions are listed.

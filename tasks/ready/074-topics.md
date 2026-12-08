# 074: Topics

Depends on: 072

Needs test org: to record `replace-all-topics` and `updateTopics` (in `org-writes.sh`) and a repository with topics read back.

## Goal

A repository's topics are modelled and served: `GET` and `PUT /repos/{o}/{r}/topics`, `topics` on repository bodies, GraphQL's `repositoryTopics`, `Topic` and `Query.topic`, and `updateTopics`.

## Context

- Recorded in `org-users`, both versions: `repos/get-all-topics` (`{"names": []}` for the lab's repositories).
- `topics` is already on REST repository bodies (as an empty list); check where it comes from now and make it derived.
- GitHub's topic rules (lowercase, letters, digits and hyphens, at most 50 characters, at most 20 per repository) are in the docs: believed until `org-writes.sh` records an invalid topic refused.

## In scope

- An event `repo_topics_replaced` (the whole list, as both APIs replace it), validated on load.
- `repos/get-all-topics`, `repos/replace-all-topics` (push permission, believed; 422 shapes for invalid topics), and `topics` on every repository body.
- GraphQL: `Repository.repositoryTopics`, `RepositoryTopic*`, `Topic` (`name`, `id`, `relatedTopics` and `stargazers` as not implemented unless in scope), `Query.topic`, `viewerCanUpdateTopics`, and `updateTopics` (with its `invalidTopicNames`).
- `WriteEffects` lines, the agreement suite, and [domain](../../docs/domain.md#repository).

## Out of scope

- Topic search and featured topics.

## Done when

- [ ] Both REST operations and `updateTopics` are implemented; `get-all-topics` matches `org-users`.
- [ ] This card's share of milestone 1's divergences is fixed or declared, no new unexplained divergence appears, and `mise run verify` passes.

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

## Outcome

Done 2026-12-08, offline from `captures/` and the specs. An interrupted agent's WIP (on 066) was rebased onto 073 and the tech-health write core, reworked and finished, then rebased onto 069 (stars). Nothing new was recorded: every answer but `get-all-topics` and `topics` on the bodies is believed, and is labelled `believed:` in the code.

- **Domain.** `repo_topics_replaced` (`orgdomain.RepoTopicsReplaced`, `events_topics.go`) holds the whole list, as both APIs replace it. It is validated on load: maintain or above (believed, from GitHub's role table), not on an archived repository (`ErrNotAllowed`), each name lowercase letters, digits and hyphens, not starting with a hyphen, at most 50 characters, at most 20, and stored as GitHub saves them (`TopicNames`: lowercased, each once). REST and GraphQL share `TopicNames` and `InvalidTopicNames`. The rules are in [domain](../../docs/domain.md#repository).
- **Projection.** There are two tables: `topics` is GitHub's, by name, created by the first event that names one and never deleted (believed); `repo_topics` is a repository's, by position. A topic the repository still has keeps its `RepositoryTopic` ID. Every repository read carries `Topics`, and REST's `topics` is now derived, not the old empty constant. The event bumps `updated_at` (believed, like the settings) and not `pushed_at`.
- **REST** (`service_topics.go`). `GET /repos/{o}/{r}/topics` is captured (`org-users`). `PUT` goes through `s.writeGate` and `command`. It needs maintain (below that: 403 "Must have admin rights to Repository."). The token needs `repo`, or `public_repo` for a public repository (`repoScopes`, now shared with 073's PATCH), and a token without it gets a 404. An archived repository is pre-checked for GitHub's archived 403. An invalid name, or more than 20, is a 422 "Validation Failed" with an `invalid` error on `names` for each bad name. [REST organisation: topics](../../docs/rest-organisation.md#topics).
- **GraphQL** (`resolver_topics.go`). Served: `Repository.repositoryTopics` (paged by position), `RepositoryTopic` (`RT_`, in its repository) and `Topic` (`TO_`, `id`, `name`), both resolving through `node(id:)`. Also `Query.topic` (lowercased; null for an unknown name, believed), `viewerCanUpdateTopics` and `updateTopics`. `updateTopics` uses the new `writableRepo(ctx, id, mutation, least)`: 073's `adminRepo` is now `writableRepo(..., Admin)`. Invalid names append nothing and come back in `invalidTopicNames` with the repository as it is. More than 20 is `UNPROCESSABLE`. Below maintain is `FORBIDDEN`, and so is an archived repository, with REST's message. Its scopes are `repoScopes`. `node` lost the user/organisation branch to `accountNode` to stay under `funlen`. [GraphQL organisation: topics](../../docs/graphql-organisation.md#topics).
- **Base world.** frank gives `frank/dotfiles` the topics `dotfiles` and `shell`, and `frank/notes` the topic `notes`, told last (`tellLast` groups the told-last stories). The WIP gave them to `acme/api` and `acme/ops`, but that bump reordered the organisation's `updated_at` lists that the connection tests pin. Tests that need acme topics append them. The seeds were regenerated.
- **Agreement.**
  - Every repository representation has a `topics` column: REST `topics` against `repositoryTopics(first: 20).nodes.topic.name`. Column paths now look into a list item by item (`lookupIn`).
  - A new `repository topics` entity (shard `org`) compares `get-all-topics`.
  - `viewerCanUpdateTopics` and `Query.topic` are in `gqlUnmatched` with reasons.
  - There is a bump case for `repo_topics_replaced`.
  - `writes_topics_test.go` sends the PUT and `updateTopics` and runs `entityAgrees` after each. It adds no coverage lines.
  - The write gate test has a `bodies` entry for the PUT.
  - The card changes what the suite selects: one new entity and one new column on the repository entities. Sampling and skips are unchanged. Mutants: run by the orchestrator after merge.
- **Replay.** `WriteEffects` maps `repos/replace-all-topics` and `Mutation.updateTopics` to `repo_topics_replaced`; no scenario records them. New declaration `causeOutsideTopics` (nothing to fix: GitHub's world beyond the test org): `org-users` 1214, 1228, 1242 and 1256 ask `topic(name: "github")`. GitHub finds its own topic, but no lab repository has it, so the twin answers null.
- **Not implemented** (gate errors): `Topic.relatedTopics` (GitHub's curation, not modelled), `Topic.repositories`, and `Topic.stargazers`, `stargazerCount` and `viewerHasStarred` (card 069 starred repositories only). All five are in milestone 1's scope list.
- **For the test org.** `org-writes.sh` already had the topics blocks. Added:
  - 21 topics;
  - a mixed-case duplicate (`Capture`, `capture`);
  - `topic(name:)` for a lab topic, its case-folded form and a name never used.

  Once it runs, it confirms or corrects:
  - every refusal's status and wording, REST and GraphQL;
  - maintain against admin;
  - the scopes and the 200's headers;
  - whether a duplicate is dropped or refused;
  - whether replacing topics bumps `updated_at`;
  - `invalidTopicNames` against an error;
  - whether `Query.topic` is null for an unknown name;
  - the `Topic` and `RepositoryTopic` node ID prefixes and `url`;
  - `2026-03-10`.

- **Checks** (after rebasing onto 069). `mise run verify` passes, including the gh tests. `mise run fidelity`: 0 unexplained, total 76.9%, `org-users` 94.7%. Milestone 1:
  - REST 96 of 139 implemented, recorded 93 (`2022-11-28`) and 84 (`2026-03-10`);
  - GraphQL 321 of 501 fields, 8 of 19 mutations;
  - values 147,818 of 156,044 matched, 7,095 not implemented, 396 fixable, 735 nothing to fix, 0 unexplained;
  - not MET.
  - Before the rebase onto 069, the same run gave REST 86, GraphQL 299 fields, and values 146,880 of 156,216 matched.

For later cards:

- **Card 079 (social writes):** `Topic` is a `Node` now (`TO_`), so `addStar` and `removeStar` on a topic, and `Topic.stargazers`, `stargazerCount` and `viewerHasStarred`, can build on `orgproj.Topic` and 069's stars. 069 stars repositories only.
- **Card 082:** `Topic.repositories` is still unserved; the repositories with a topic are `repo_topics` joined to `repos`.
- **Write cards:** `writableRepo` takes the permission a mutation needs, and REST's `repoScopes(r)` is the repository write's scope rule.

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

## Outcome

Built, as a split: the pull request domain is in [docs/domain-pull-requests.md](../../docs/domain-pull-requests.md), because domain.md was already 528 lines. domain.md keeps a "Pull request domain" section (same anchor) with a table that points to each entity's section, so cards 013 to 019 can keep saying "domain.md". AGENTS.md links the new doc.

The doc covers every entity in the card: pull requests (state, labels, milestones, merge information), changed files, issue comments, reviews, review threads and comments, reactions and commits. Each has relationships, causes with proposed event names and who may do them, derived state with rules marked known, observed or believed, core fields, and the GraphQL and REST mapping side by side. Also: identifiers, `authorAssociation` (a rule built on membership and permission), the `updatedAt` bump table (013's input), mergeability timing, `reviewDecision` rules (014's input), a visibility matrix, cursors and ordering, a table of where REST and GraphQL disagree (for 012's agreement tests), what is not modelled, and open questions `P1` to `P23` grouped by the personas and setup each needs.

Observed on real GitHub on 2026-11-29 (read-only, `ghtwin-alpha`, public repositories; recorded as "observed, not yet a recording") and what it changes:

- **No reaction bumps `updatedAt`**, including one on the PR itself (`facebook/react#38395`). AGENTS.md and the brief say only "reactions on comments". Also not the comment's own `updatedAt`, and not a cross-reference from another issue. A head-branch deletion and a comment on a merged PR do bump.
- **Node IDs carry the repository's ID** (`PR_`, `PRR_`, `PRRC_`, `PRRT_`, `IC_`, `LA_`, `MI_` are `[0, repoID, ID]`; reactions `[kind, repoID, subjectID, reactionID]`; commits include the SHA). `internal/ids` only has `[0, ID]`.
- **A PR has two database IDs** (the REST issue `id` differs from the pull `id`; the issue's `node_id` is the PR's).
- **A reply in a thread is a one-comment `COMMENTED` review**, so reply is `review_submitted`.
- **Cursors**: `files`, `commits` and `labels` are positions, `reviews` carry three keys, `pullRequests` with no `orderBy` is oldest first, `COMMENTS` order has a null key. REST `sort=updated` defaults to ascending.
- **`reviewDecision` is null where the base branch requires no review, even with an approval**; `isCollapsed` equals `isResolved`; `isOutdated` is not "commit is not the head"; an outdated comment reads `position: 1`; `mergeable` is unknown on every merged PR.
- **A bot's GraphQL `login` has no `[bot]`** (REST does). domain.md's Actor table said `<slug>[bot]` was believed for both; corrected there.

Later cards this affects, which I have not edited:

- 013: the bump table has an observed exception wider than the card's context says (all reactions, not only on comments), and cross-references and `head_ref_deleted` rows.
- 017: `commits_pushed` needs commit content and carries the file changes, which belongs in this card, and `internal/ids` needs the longer node ID shapes; the card's example "no review on a closed PR" is believed allowed, not forbidden (P5).
- 018: it needs the bot login without `[bot]`, the cursor shapes in the pagination table, and the positional cursors on `files`, `commits` and `labels`.
- 019: list items are `pull-request-simple`; every PR route's `Link` needs an alias route.

Deferred: pending reviews (a review's `createdAt` and `submittedAt` are equal in the twin; observed to differ), the timeline, `latestReviews` (observed unexplained), the label and milestone events beyond creation, and anything needing a recording. New backlog ideas: none.

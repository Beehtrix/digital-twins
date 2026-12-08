# 088: Card the issues milestone

Depends on: 047, 053, and card 050's part 1 recordings (`issues-rest`, `issues-graphql`, which are in)

## Goal

Milestone 2 (issues at 100%) is split into numbered `ready/` cards from 089 on, each a good size for one subagent, ordered so independent ones can run two at a time.

## Context

Jack asked on 2026-12-09 for milestone 2 to be planned and implemented as far as this machine can, before the remaining captures are taken on the personal machine. As with card 056, this card's agent writes the milestone's cards into `ready/`. Card 047 (`docs/milestones-scope.md#milestone-2-issues`) says what's in scope: 65 REST operations, 563 GraphQL fields, 38 mutations; `docs/scope/` lists them. Card 050's recordings (61 of 65 REST operations in both versions, all 38 mutations) say what GitHub did; the rest of card 050 needs the test org.

Milestone 1 is the model for how the work was split and built (cards 063 to 087): one write core, `writeGate` in both APIs, `orgdomain.RefusalOf`, `botWrites`/`mutationWrites`, accepted scopes and permissions, viewer-scoped SQL reads binding `AccessKey`, agreement read-back tests per write domain, `WriteEffects`, and "believed" labels for anything no capture shows. The twin already serves a pull request's issue facet (labels, milestones, assignees, comments, reactions, lock on pull requests); plain issues are a 404 ([issues-domain](../backlog/issues-domain.md)). Issues and pull requests share a number counter per repository.

## In scope

- Read the milestone's scope and its replay divergences (`go run ./cmd/fidelity diff issues-rest`, `issues-graphql`, and the other scenarios milestone 2's operations appear in), and group them by root cause.
- Decide the domain shape first and write it as the first card: where plain issues live (the event log domain, the projection tables, how the pull request issue facet and plain issues share one model and one number counter), so the later cards build on it rather than each inventing a piece.
- One card per coherent piece after that (for example: issue reads; issue create, update, close, reopen, lock; comments; labels and milestones; assignees; events and the timeline; reactions; sub-issues and dependencies; issue types; issue and label search; the GraphQL fields per type), each with `Depends on` lines showing what can run in parallel, and with the shared files (`operations.txt`, `fields.txt`, `accepted_scopes.txt`, `accepted_permissions.txt`, `botWrites`, `mutationWrites`) called out so two cards in parallel touch them in separate blocks.
- Each card ends with its share of the milestone's divergences fixed or declared, and says which operations still need card 050's remaining recordings (a `Needs test org:` line).
- A last card that checks the milestone as card 047 defines it, as card 084 does for milestone 1.
- Fold in the backlog cards that belong to this milestone (`issues-domain`, `issue-sort-comments`, any other), moving or deleting them, and list the cards in [milestones.md](../milestones.md)'s milestone 2 row.

## Out of scope

- Doing the work. Calling GitHub or the test org.

## Done when

- [ ] Milestone 2's cards are in `ready/` and [milestones.md](../milestones.md) lists them.

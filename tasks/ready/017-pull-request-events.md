# 017: Pull request events

Depends on: 007, 009, 016

## Goal

Pull requests in the engine: their event types, their projection tables, builder support, and PRs in the base world.

## Context

Cards 005, 007 and 009 built the event log, projection and builder for the organisation domain, with a pattern for adding domains. This card adds the pull request domain from card 016 the same way. See "Architecture rules" in [AGENTS.md](../../AGENTS.md).

## In scope

- Event types for the causes in domain.md's pull request sections (PR opened, commits pushed, comment posted, review submitted, review dismissed, reaction added, and so on), with validation against the log so far. For example, no review on a closed PR, if GitHub forbids it, and no comment from an actor who can't see the repo.
- Projection tables and the simplest systems (counts, `updatedAt` from the event's own entity). Leave the full bump rules (013) and `reviewDecision` (014) to their cards.
- The builder extended to PRs, e.g. `w.Repo("acme/api").PR(42).By("alice").At(t0).Review(...)`.
- PRs in the base world: about 20 across its repos, with reviews, comments, threads and reactions spread realistically, by members, collaborators and the bot.

## Out of scope

- Serving PRs over HTTP (018, 019).

## Done when

- [ ] Every cause in domain.md's PR sections has an event type, or the Outcome lists what's deferred.
- [ ] Incremental apply and rebuild still agree, with PRs in the world.
- [ ] The committed base world seed is regenerated and current.
- [ ] `mise run check` passes.

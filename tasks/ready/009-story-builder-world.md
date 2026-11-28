# 009: Story builder world

Depends on: 005, 007

## Goal

A Go fluent builder for writing event stories, and the curated base world of organisations, repos and people built with it. Card 017 adds pull requests to the same world.

## Context

See "Seeding" in [AGENTS.md](../../AGENTS.md). Tests should talk about a small world you can name ("acme/api, the fifth PR"), with boundary stories layered on top later (card 015).

## In scope

- A builder, e.g. `w.Org("acme").Member("alice").Repo("api").Private().Collaborator("carol", Write)`, that produces events through the same validation as the append function and serialises to JSONL. Design it so card 017 can extend it to `...PR(42).By("alice").Review(...)`.
- The base world, at fixed dates:
  - an org with an owner, members (one with a public membership), a pending invitation, an outside collaborator and a non-member
  - an App installation
  - 2–3 small repos, public and private, with permissions given in different ways
  - a second owner of repos: a user account with its own repos

  Shape it like the [test org](../../docs/test-org.md), so that recordings and the twin cover the same kinds of viewer, but use the twin's own names.

- The base world committed as a JSONL seed, regenerated from the builder, with a test that it's current.

## Out of scope

- A random generator for volume (backlog).
- Boundary stories (015).

## Done when

- [ ] The base world loads into the server and the projection.
- [ ] The builder is documented by example in tests.
- [ ] `mise run check` passes.

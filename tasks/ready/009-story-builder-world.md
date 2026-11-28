# 009: Story builder world

Depends on: 005, 007

## Goal

A Go fluent builder for writing event stories, and the curated base world built with it.

## Context

See "Seeding" in [AGENTS.md](../../AGENTS.md). Tests should talk about a small world you can name ("acme/api, the fifth PR"), with boundary stories layered on top later (card 015).

## In scope

- A builder, e.g. `w.Repo("acme/api").PR(42).By("alice").At(t0).Review(...)`, that produces events through the same validation as the append function and serialises to JSONL.
- The base world: 2–3 small repos, about 20 PRs, a few named users (and a bot), with reviews, comments, threads and reactions spread realistically, at fixed dates.
- The base world committed as a JSONL seed, regenerated from the builder, with a test that it's current.

## Out of scope

- A random generator for volume (backlog).
- Boundary stories (015).

## Done when

- [ ] The base world loads into the server and the projection.
- [ ] The builder is documented by example in tests.
- [ ] `devbox run check` passes.

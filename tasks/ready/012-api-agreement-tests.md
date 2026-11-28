# 012: API agreement tests

Depends on: 010, 011

## Goal

Metamorphic tests that GraphQL and REST agree about the same world.

## Context

Both APIs render one projection, so they must agree: the same PRs, comments, reviews and reactions, with the same IDs, timestamps and counts, in compatible orders. This catches rendering bugs without needing real GitHub.

## In scope

- For the base world (and later stories), fetch every entity both ways and compare after mapping the representations, using the differences listed in domain.md.
- Agreement under change: append events, and check both APIs see the change at the same clock time.

## Out of scope

- Comparing against real GitHub (backlog: fidelity).

## Done when

- [ ] Every entity in domain.md is compared, or the Outcome lists what's deferred.
- [ ] `devbox run check` passes.

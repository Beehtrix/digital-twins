# 006: Simulated clock modes

Depends on: 005

## Goal

The simulated clock and the seeded random source that every part of the twin uses instead of the wall clock and global `rand`.

## Context

See "Ticks, sequence and clock" and "Determinism" in [AGENTS.md](../../AGENTS.md). The packages must match the exceptions allowed by the lint rules from card 002.

## In scope

- Clock modes: manual (advanced by the harness), fixed step per write (including 0 for same-second ties; 1 s by default), and wall clock. The clock only moves forward; setting it backwards is an error.
- Timestamps at GitHub's precision (whole seconds, UTC).
- A seeded random source, passed in.
- Wire the event log's append function to the clock.
- Visibility: a way to ask for "events visible at now", so seeded future events appear when the clock reaches them.

## Out of scope

- HTTP control endpoints (card 008).

## Done when

- [ ] Tests cover each mode, moving backwards being rejected, same-second ties with step 0, and future events becoming visible.
- [ ] No other package reads the wall clock or global random (lint enforces it).
- [ ] `devbox run check` passes.

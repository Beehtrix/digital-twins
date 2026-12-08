# 056: Card the organisations and users milestone

Depends on: 047, 052, 053 (and card 049's part 1 recordings, which are in)

## Goal

Milestone 1 (organisations and users at 100%) is split into numbered `ready/` cards, each a good size for one subagent, ordered so independent ones can run in parallel.

## Context

Jack approved on 2026-12-03 that this card's agent writes the milestone's cards into `ready/`, an exception to the [tasks README](../README.md)'s rule that only the human adds them. Card 047 says what's in scope and what 100% means; card 049's recordings say what GitHub did; cards 052 and 053 say how writes work and how the replay scores them.

## Without the rest of card 049 (2026-12-08)

Card 049 is part done and its remaining captures need the test org, which the machine doing this work may not reach. Card from what is recorded: `org-users`, and the earlier scenarios the milestone's operations appear in. An operation with no recording yet still gets a card, implemented from GitHub's spec and docs as "believed", with a `Needs test org:` line for the capture that will confirm it; the writes `org-writes.sh` would record are the main case. Order cards so the recorded reads come first.

## In scope

- Read the milestone's scope and its replay divergences (`go run ./cmd/fidelity diff SCENARIO`), and group them by root cause.
- Write one card per coherent piece (for example: membership and invitation writes, repository create, update and delete, user reads, App installation reads), each with `Depends on` lines that show what can run in parallel, and each ending with its share of the milestone's divergences fixed or declared.
- A last card that checks the milestone is at 100% as card 047 defines it, and updates [milestones.md](../milestones.md).
- Fold in the backlog cards that belong to this milestone ([record-rest-organisation](../backlog/record-rest-organisation.md), [rest-organisation-extras](../backlog/rest-organisation-extras.md), [user-repos-since-before](../backlog/user-repos-since-before.md), [github-app-auth](../backlog/github-app-auth.md) as far as the milestone needs), moving or deleting them.

## Out of scope

- Doing the work.
- Carding the later milestones: each gets its own carding card when its captures are in.

## Done when

- [ ] Milestone 1's cards are in `ready/` and [milestones.md](../milestones.md) lists them.

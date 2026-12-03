# 053: The replay sends writes

Depends on: 052

## Goal

The fidelity replay sends every recorded write to the twin at its recorded time and scores the answer, and the lab world stops telling the writes the twin can do itself, so implementing a write operation removes lab code instead of adding it.

## Context

[Fidelity replay](../../docs/fidelity.md): writes are skipped and the lab story holds each as an event at GitHub's time. Card 052 records why that changes. No write is implemented yet, so this card builds the mechanism; the milestone cards then switch operations over one at a time.

## In scope

- Send each write step and compare its answer like a read's (placeholders bind IDs, node IDs and SHAs the twin creates, so later reads that use them match).
- For an operation the twin doesn't implement, its 501 explains the step as "not implemented", and the lab still tells the event, so state is unchanged. For one it does, the lab's act for that step must not also be told. Design how a lab act names the step or operation it stands for, so the switch is automatic and a double write or a missing one fails loudly.
- Report write fidelity separately from read fidelity as well as in the total, so the drop when writes start counting is visible and explained.
- Update [fidelity.md](../../docs/fidelity.md).

## Out of scope

- Implementing write operations.

## Done when

- [ ] Write steps are sent, compared and counted, with `mise run fidelity` green.
- [ ] A test shows that implementing an operation (a test-only stub is enough) moves its steps from the lab to the replay with no other change, and that telling it in both places fails.

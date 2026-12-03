# Milestones

> Where the twin is heading, one GitHub domain at a time, each taken to 100% fidelity for reads and writes over REST (both API versions), GraphQL and git before the next starts.

Decided by Jack on 2026-12-03. A milestone's scope and what "100%" means for it are written down by card [047](ready/047-domain-scopes.md). When a card finishes, its agent updates its milestone's row: the cards, and the score from `mise run fidelity`.

| # | Milestone | Status | Captures | Cards | Fidelity |
| --- | --- | --- | --- | --- | --- |
| 0 | Foundations: engine, codegen, replay, read-only organisations and pull requests | Done (cards 001 to 041) | 20 scenarios | 001–041 | 95.4% over all scenarios (2026-12-03; card 042 added the media-types scenario) |
| 1 | Organisations and users | Capturing | [049](ready/049-capture-organisations.md) | 056, then its own | — |
| 2 | Issues | Capturing | [050](ready/050-capture-issues.md) | carded after 050 | — |
| 3 | Git database (REST blobs, trees, commits, refs, tags; git over HTTP) | Capturing | [051](ready/051-capture-git-database.md) | carded after 051 | — |
| 4 | Pull requests, to 100% | Later | existing, plus gaps | — | — |

Later, not planned yet: Actions, packages, checks, webhooks, Copilot data, the Buildkite twin.

## Shared work

These cards serve every milestone:

| Card                                        | What                                            |
| ------------------------------------------- | ----------------------------------------------- |
| [046](ready/046-test-org-personas.md)       | New personas and the writer App (Jack, by hand) |
| [047](ready/047-domain-scopes.md)           | Domain scopes and what 100% means               |
| [048](ready/048-capture-as-apps.md)         | Capturing as the Apps and the new personas      |
| [052](ready/052-writes-decision.md)         | The twin takes writes                           |
| [053](ready/053-replay-sends-writes.md)     | The replay sends writes                         |
| [054](done/054-cache-codegen.md)            | Skip codegen when nothing changed               |
| [055](done/055-faster-agreement-suite.md)   | A faster agreement suite                        |
| [057](done/057-agreement-mutation-gate.md)  | Agreement meters and a mutation gate            |
| [058](done/058-agreement-free-wins.md)      | Agreement waste and the step-actor sample       |
| [059](done/059-agreement-process-shards.md) | Agreement in several processes                  |
| [060](done/060-verified-read-traces.md)     | Verified read traces for change steps           |
| [061](done/061-agreement-coverage-gaps.md)  | Agreement coverage gaps                         |
| [062](done/062-faster-check-loop.md)        | The rest of the check loop                      |

## Where the work happens

Captures need the test org's credentials, which only Jack's personal machine has. So each milestone's captures are made as one batch, ahead of its implementation, and everything else can run on any machine. Cards that need the org say so in a `Needs test org:` line.

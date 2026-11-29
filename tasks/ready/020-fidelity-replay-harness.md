# 020: Fidelity replay harness

Depends on: 012, 013, 014

## Goal

Replay real GitHub's recorded answers against the twin and report where they differ, grouped by area, so the twin's fidelity score is a number we can produce rather than a claim.

## Context

AGENTS.md says the twin is judged by its fidelity score against real GitHub (see "Fidelity": record once, replay often, group divergences by root cause). Nothing measures that yet. The [raw captures](../../docs/raw-captures.md) in `captures/` are real GitHub exchanges from the test org, stored unnormalised for exactly this card. Building from them means the harness doesn't need the test org; recordings made with the org later go through the same pipeline.

The hard part is that a capture describes the `ghtwin-lab` world, not the base `acme` world. To replay it, the twin has to hold the same history: the scenario's notes say what each cause was, and its exchanges carry the logins, PR numbers and dates.

## In scope

- **Recording format.** A normalised, committed recording made from a capture: exchanges in order, with the cause (from the notes) attached to the reads that observe it. Write it down in a new doc and link it from AGENTS.md.
- **Normaliser.** Turns a capture into a recording. IDs, node IDs, ETags and timestamps are replaced by stable placeholders, so the replay compares formats (ISO 8601, `Z`, whole seconds), relations (`created_at` ≤ `updated_at`, "this cause bumped `updatedAt`") and order, not values. Headers that vary per request (request IDs, rate-limit counters, edge region) get their own rules. A capture is never edited; if one looks wrong, say so in the Outcome.
- **A story per replayed scenario.** A `internal/story` story that recreates the scenario's world and causes, with the clock stepped so the twin's times stand in the same relations as GitHub's.
- **Replay and compare.** Run each recording's requests against the twin (over HTTP, as a consumer would), compare the normalised responses, and report divergences with the scenario, the step and the path in the body or headers.
- **Report.** Per area (REST and GraphQL, then by domain or rule: visibility, bumps, ties, review decision, pagination, errors), how many comparisons agree, and the divergences grouped by likely root cause. A known divergence the twin can't fix yet (a "not implemented" field, a deferred rule) is declared with a reason, as the [agreement tests](../../docs/api-agreement.md) declare theirs, rather than hidden.
- **Start with `reads` and `ties`**, then `pr-bumps` and `review-decision`. Each scenario that passes its replay becomes a test in the suite; its rules move from "observed on the test org" to "known" in the domain docs.

## Out of scope

- Recording against GitHub, and the tool that applies a story to the test org (backlog: `scenario-recording-tool`, `first-fidelity-scenarios`).
- `bump-timing`, whose delayed path isn't modelled yet (backlog: `delayed-updatedat-bumps`). Declare it rather than replay it.
- Fixing every divergence found. Fix the cheap ones; put the rest in `backlog/` grouped by root cause.

## Done when

- [ ] The recording format and normaliser are documented and tested.
- [ ] At least `reads` and `ties` are recorded, replay as tests, and pass or declare each divergence with a reason.
- [ ] A command (a `mise` task) prints the per-area report, needing no token.
- [ ] `mise run check` passes.

# 060: Verified read traces for change steps

Depends on: 059

## Goal

After a change step, the agreement suite re-runs only the comparisons whose inputs changed. It knows this soundly from traces of what each comparison read, and `verify` proves that every comparison it skipped would have given byte-identical responses. The change tests' cost then follows what a change really affects, instead of growing as domains².

## Context

See [agreement scaling](../../docs/agreement-scaling.md). Prototype: branch `inv-deps` (commits 42dd553, 5227349), report in `/Users/jack.rose/repos/jay-aye-see-kay/digital-twins/notes/agreement-suite-plan/inv-deps.md`. Read the report in full first. What it established:

- **Every read goes through one place.** That's `Projection.Read`, which returns `stmtCache` (`internal/projection/stmts.go`). A comparison's trace is the statements it ran (text and arguments), each with a hash of the rows they returned.
- **Verifying a trace.** After a step, re-run the trace's statements. If every one returns the same rows, the comparison's answer is unchanged.
  - That holds when a missing row appears, too: re-running sees the new row.
  - Measured on all 59,370 comparisons of `TestAgreementUnderChange`: 84% skippable, 0 wrong skips, identical across 3 runs.
  - Skipping by table would save only 5%, because `repo_permissions` changes in most steps.
- **Cost.** Re-running every trace costs about 44% of the comparisons. The suite runs 784k statements, but only about 4–5k are distinct per step, so a shared per-step record of verified statements (all twins at one step hold the same data) cuts that to about 2–3%.
- **The hole.** Some inputs aren't SQL: REST version selection reads the clock in Go, and so do rate-limit budgets, the fault injector, and the anonymous GraphQL refusal's reset time. `TestTraceMissesTheGoClock` shows a 400 turning into a 200 with every SQL row the same.
  - The fix: a recording wrapper on the clock and limiter that the server reads through. An access is recorded as a condition that is re-checked at verification ("now is before the release date", "budget left ≥ cost", "no fault rule matched").
  - Lint keeps the wrapper the only way in, as it already does for `time.Now`.
- **Fail safe.** Never skip when:
  - a fault rule matched;
  - a statement ran unprepared or untraced;
  - a read wrote something;
  - the trace is incomplete for any reason;
  - the subject is new.

  The base world always runs in full.

## In scope

- Traces in the projection's read path, test-only or behind an option that costs nothing when off. Plus the Go-side input recording (clock, rate limits, faults), with lint or a test that stops a handler reading them any other way.
- The harness carries each comparison's trace and response hashes from one step to the next. It verifies traces with a shared per-step record and skips comparisons whose traces hold.
- **`check` (`-short`):** use traces after each change step, plus a seeded canary of a few percent of the skipped comparisons, run anyway. Decide with 057's gate whether the viewer sample is still needed on top of traces, or whether traces alone make every viewer affordable. Prefer every viewer if it fits under the time budget.
- **`verify`:** the full matrix as now, plus the cross-check. For every comparison the traces would have skipped, the responses (status, `Link`, body) must be byte-identical to the previous step's. A failure names the comparison, the step and the trace input that missed it.
- A test that shows the cross-check catching an untraced input, for example by temporarily bypassing the clock wrapper, as `TestTraceMissesTheGoClock` does.
- **Docs:** how traces work, what makes a trace incomplete, and how a new non-SQL input must be added. Put it in [api-agreement.md](../../docs/api-agreement.md) and [projection.md](../../docs/projection.md).
- **Writes later:** a sentence on how the same machinery serves API writes ([writes-and-webhooks](../backlog/writes-and-webhooks.md)).

## Out of scope

- Using traces anywhere but the agreement tests, and tracing git on disk. Refs should live in SQL, and objects are content-addressed.

## Done when

- [ ] Change-step requests fall by about 75% or more in `-short`, with counts (057's counter) and timings in the Outcome.
- [ ] `verify`'s cross-check passes on the full matrix, and the bypass test shows it failing on an untraced input.
- [ ] `mise run mutants` passes. `check` kills every mutant `verify` kills, at 20 seeds.

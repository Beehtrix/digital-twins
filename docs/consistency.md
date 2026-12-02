# Consistency settings

> How a harness turns on GitHub's delays through `/_twin/consistency`: a delayed `updatedAt` bump that is readable late and drops a second one, and `mergeable` reading `null` after a change. The settings are events, they are off by default, and each delay is fixed when the event it delays happens (card 023).

The twin is consistent by default and inconsistent on request ([AGENTS.md](../AGENTS.md)): every value is readable in the tick that computes it, unless a setting says to show it late the way GitHub does. These are the inconsistencies that make a sync miss something. A consumer's test turns them on to prove it doesn't.

## Setting them

```sh
curl -X POST localhost:8080/_twin/consistency -d '{"updated_at_delay": 10, "mergeable_delay": 2, "mergeable_push_delay": 7}'
curl localhost:8080/_twin/consistency   # {"updated_at_delay":10,"mergeable_delay":2,"mergeable_push_delay":7}
```

| Setting | Seconds that | Captured on GitHub |
| --- | --- | --- |
| `updated_at_delay` | a delayed cause's bump of the pull request's `updatedAt` waits before it is readable. A second delayed bump that arrives while one is pending is **dropped** | About 10 s, and the drop, for reviews, replies, dismissals and review comment deletes ([updatedAt](domain-pull-requests.md#updatedat)) |
| `mergeable_delay` | `mergeable` reads `null` (`UNKNOWN`) after the pull request is opened, reopened or given a new base, or its base branch moves | `null` 2 s after `created_at`, known by 3 s; about 2 s of `null` after a base move |
| `mergeable_push_delay` | the same after its head moves: a push to the head branch, or a merge into it | `null` from 2 to 6 s, known by 9 s (once by 5 s) |

`POST` appends a `consistency_set` event and answers as `POST /_twin/events` does. A field left out keeps its value, `at` schedules the change, and values run from 0 to 3600. `GET` answers the settings in force at the clock's now. Only the harness (`twin`) may cause the event, so a seed line works too: `{"actor":"twin","type":"consistency_set","payload":{"updated_at_delay":10}}`. A story sets them with `w.Delays(consistdomain.Settings{...})`.

## How they behave

**The delay is fixed in the tick.** A system reads the settings when it applies the event it delays, and writes down when the value becomes readable. Changing a setting later doesn't move a value that is already waiting, and a rebuild from the log gives the same projection (`TestDelaysAreFixedWhenTheEventHappens`).

**Hiding is a visibility rule, not a background job.** Nothing runs when a delay ends. Each read is made at the clock's now (`projection.ReadNow`), and it compares now with the time the tick wrote down ([projection](projection.md#reads-see-only-what-is-visible)). So a manual clock moved past the delay shows the value with no event in between, and a wall clock shows it on time.

**Delayed bumps** (`prproj/bump.go`): a pull request row keeps its readable `updated_at`, plus `pending_updated_at` and `pending_visible_at`.

- A delayed bump with nothing pending becomes pending, readable at its time plus the delay.
- A delayed bump while one is pending is dropped: the pull request keeps the earlier time, which is how a sync windowed on `updatedAt` misses a review on GitHub.
- A bump at once (a comment, a label, a push) supersedes a pending one, which is never later than it, so the readable value never goes back.
- A child's own bump in the same rule is at once either way (a dismissed review's `updatedAt`), as captured.
- Lists ordered by `updated` sort and build cursors on the readable value, so for the window a pull request sorts by its stale time, as on GitHub.

**`mergeable`** (`prproj/mergeable.go`): an open, a reopen, a new base, a head move or a base move makes the test merge again (card 031) and sets `mergeable_hidden_until`. Until then `mergeable` is `null` on REST and `UNKNOWN` on GraphQL, `potentialMergeCommit` is null and REST's `merge_commit_sha` is what [Mergeability](domain-pull-requests.md#mergeability) says. After it, the value is the new test merge's. A head push that leaves a known conflict leaves it known (captured: merge-gate). The time a move takes effect is the event's (`movedAt` in `mergeable.go`): card 032's push lag changes it there.

## Evidence and what isn't modelled

The [fidelity replay](fidelity.md) runs the lab world with GitHub's values (10, 3 and 7). With them on, the delayed-review lag declared on 18 steps of `pr-bumps` and 20 of `review-decision` is gone, and so are all but four `mergeable` divergences. Turning either delay off in the lab fails the replay with unexplained divergences, so the declarations can't hide a regression. What is left:

- **The push lag.** A push reaches the pull request on GitHub about 1 s after `pushed_at`, so a read in that second sees the old head, the old `updatedAt` and the old `mergeable`. Some writes also straddle a second. Tracked in [push visibility lag](../tasks/backlog/push-visibility-lag.md).
- **The push window varies.** After one of the four captured pushes, `mergeable` was known again at 5 s. The lab's 7 s fits the other reads.
- **The sort key's own lag** (`ties` steps 18 and 19). Three pull requests bumped by comments in one second: one sorted by its old time for a few seconds while the other two sorted by the new one. That's an index catching up unevenly, and no rule reproduces it deterministically. It stays declared. A consumer's test can get a sort on stale values with `updated_at_delay`.
- **Search lag** and **REST issues including pull requests** are other inconsistencies for later ([backlog](../tasks/backlog/more-consistency-toggles.md)).

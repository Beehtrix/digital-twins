# Delayed updatedAt bumps

An "inconsistent on request" toggle for the delayed path the captures found ([domain-pull-requests.md](../../docs/domain-pull-requests.md#updatedat), [raw captures](../../docs/raw-captures.md#what-the-captures-show)). Reviews, replies, review body edits, review comment deletes, dismissals and repository label deletes bump a PR's `updatedAt` to the event's time, but the value becomes readable about 10 s later, and a delayed bump arriving while one is pending is dropped (the PR keeps the earlier time). For about the same window, lists ordered by `updated` sort and build cursors on the stale value.

With the toggle off (the default) every bump is at once and none is dropped. With it on, the projection keeps a pending bump per PR with its due time, and reads before the due time see the old `updatedAt` and the old sort key. This is the kind of case that makes a sync miss a review, so a consumer's test should be able to turn it on.

Needs test org: for a second run with finer gaps (1 s steps from 5 to 12 s) to pin the window and whether the first or the last event's time wins, before the window is modelled. The toggle itself doesn't.

Depends on 013 (the bump rules system).

The [fidelity replay](../../docs/fidelity.md) declares what this would fix as "GitHub's asynchronous writes and bumps" (timestamp order in `pr-bumps` and `review-decision`; the push that reaches the PR about 1 s late, seen in `head.sha`, `commits` and `additions`) and "GitHub's sort key lags updatedAt" (`ties` steps 18 and 19). Turning the toggle on in the replay should make those declarations stale.

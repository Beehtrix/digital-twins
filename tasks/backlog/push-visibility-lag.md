# Push visibility lag

Needs test org: for a run that pins the lag (reads every 200 ms after a push), before it is modelled.

On GitHub a push reaches its pull requests about 1 s after `pushed_at`: a read in that second has the old `head.sha`, commits, files, counts, `updatedAt` and `mergeable` (captured in `pr-bumps` 151, 167, 176 and `review-decision` 57, 106). A force push captured in `pr-bumps` didn't bump `updatedAt` at all. Some writes also straddle a second, such as a review whose `updatedAt` is a second after its `createdAt` (`pr-bumps` 251, 253, 285; `review-decision` 29). The [fidelity replay](../../docs/fidelity.md) declares all of these as "GitHub's asynchronous writes and bumps".

The twin applies a push in its tick. Modelling the lag would be a consistency setting ([consistency](../../docs/consistency.md)) that hides a pull request's git-derived state (head, commits, files, counts) and the push's bump until the push's time plus the lag. That's bigger than the delayed bump, because the derived rows would need their previous values kept, or recomputing at read time. A sync that diffs `head.sha` against its own last read is the consumer it would catch.

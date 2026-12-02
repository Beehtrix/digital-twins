# Push window state

Card 032 hides a push from its pull requests for `push_visibility_delay` (`prproj/lag.go`, [consistency](../../docs/consistency.md#the-push-lag-captured)): the head, commits, files, counts, `mergeable` and the bump. Some of what the push changes is still at once in the window, where GitHub's would presumably wait for the push too (believed; no capture reads them inside it):

- a stale approval's dismissal (`DISMISSED` and `reviewDecision` show at once, with the arrival as its `updatedAt`, a moment after the clock);
- review threads' `isOutdated` and lines, recomputed against the new head;
- a review or comment made in the window takes the new head as its commit;
- `refs/pull/N/head` in clones.

And the window keeps one state back: a second push in it moves the moment, so the first never shows on its own, and a delayed bump (a review) in it is dropped. A queue of pending states would fix both. Worth it if a consumer polls faster than a push lands; a capture that pushes twice within a second, and reviews right after a push under dismiss-stale-reviews, would show what GitHub does.

# Review comment extras

What card 017 leaves out of reviews and threads (docs/domain-pull-requests.md), after card 034 modelled pending reviews and file-level comments: a thread's `startSide`, and the read-side derivations that need the diff at the commit a comment was made on: `diffHunk`, `position`, `originalPosition` (the closing-down REST fields, `1` for every outdated comment). The stored inputs are there (`review_threads.original_commit_sha`, the commit trees), so 018 and 019 can derive them.

# Issues domain

Found in card 029: the `new-repos` capture (2026-12-02) opens issue #1 in `cap-init-…` only to put labels on it, then reads `issues/1`, its events and its timeline (steps 68 to 75). The twin models pull requests, and serves an issue only as a pull request's issue facet, so a plain issue is a 404 and there is no event to open one. The lab leaves the issue out and `causeNoIssues` declares those reads (`internal/fidelity/declarations_dec02.go`).

Plain issues would be a domain of their own: an `IssueOpened` event sharing the repository's number counter with pull requests, the issue representations without `pull_request`, labels, events and timeline. Card 033 can then tell the label and its deletion on a real issue instead of declaring them. Nothing captured yet shows more than this one issue; a capture of issue lifecycle reads (open, close, reopen, lock, transfer) would come first.

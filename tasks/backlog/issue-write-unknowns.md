# Issue write unknowns

Card 091 declared what `issues-rest` showed of GitHub's issue writes that no capture explains (`internal/fidelity/declarations_091_issues.go`). A capture that asks would settle them:

- **Bravo refused.** Bravo, with write, got 404 closing admin's issue (steps 062, 402) and 422 assigning admin (040, 380), where admin's own assignment of both worked (016). Is admin blocking bravo, a per-issue rule, or something about the persona? Capture: bravo closing and assigning on an issue by another writer, and on admin's, after checking admin's blocks.
- **The create's later bump.** Bravo's issue opened with labels, an assignee and a milestone read updated a second after its creation (019, 359), though the 201 had `updated_at` equal to `created_at`. Which facet moves it, and when? Capture: creates with each facet alone, each read back twice.
- **A hidden repository's 404 scopes.** Charlie's create in a repository it can't see sent `X-Accepted-OAuth-Scopes: ""` (028, 368); a missing repository's sent `repo` (030, 370).
- **`has_issues: false`.** The 410 the twin answers is believed.

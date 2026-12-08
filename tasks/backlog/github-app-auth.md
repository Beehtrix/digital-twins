# GitHub App auth beyond milestone 1

Needs test org: yes, for both parts.

Card [081](../ready/081-apps.md) models App auth as milestone 1 needs it: App JWTs, installation access tokens, per-resource installation permissions, `X-Accepted-GitHub-Permissions`, and the "App, not permitted" answers, believed from the docs where no recording shows them. What is left:

- **A narrower App to record the "not permitted" side.** The test org's reader App has read on every permission ([test org](../../docs/test-org.md)), so it never gets the REST 403 "Resource not accessible by integration", the GraphQL errors with partial data, or misses fields that need an extra permission. Add a minimal App (for example metadata and pull requests only) and record the same reads with both, to confirm card 081's believed answers and the visibility matrix's "App, not permitted" column ([domain](../../docs/domain.md#viewers)).
- **User-to-server tokens** (an App acting for a user), whose access is the intersection of the user's and the App's. Out of milestone 1's scope ([milestone scopes](../../docs/milestones-scope.md#milestone-1-organisations-and-users)).

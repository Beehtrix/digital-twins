# GitHub App auth beyond milestone 1

Needs test org: yes, for both parts.

Card [081](../done/081-apps.md) modelled App auth as milestone 1 needs it: App JWTs, installation access tokens, per-resource installation permissions, `X-Accepted-GitHub-Permissions`, and the "App, not permitted" answers, believed from the docs where no recording shows them ([record App auth](record-app-auth.md) records what the reader App can show). What is left:

- **A narrower App to record the "not permitted" side.** The test org's reader App has read on every permission ([test org](../../docs/test-org.md)), so it never gets the REST 403 "Resource not accessible by integration", the GraphQL errors with partial data, or misses fields that need an extra permission. Add a minimal App (for example metadata and pull requests only) and record the same reads with both, to confirm card 081's believed answers (each operation's 403, the GraphQL FORBIDDEN with partial data, a narrowed token's 404s and "not implemented" lists) and the visibility matrix's "App, not permitted" column ([domain](../../docs/domain.md#viewers)).
- **User-to-server tokens** (an App acting for a user), whose access is the intersection of the user's and the App's. Out of milestone 1's scope ([milestone scopes](../../docs/milestones-scope.md#milestone-1-organisations-and-users)).
- **Writes by an installation token** the twin answers "not implemented" (card 081's `BotUnmodelled`): an organisation's settings and blocks, and creating a repository, which need the domain to know a bot's rules (an owner's check, the creator's grant). Record them with the writer App (`ghtwin-app-writer`, [card 046](../ready/046-test-org-personas.md)).

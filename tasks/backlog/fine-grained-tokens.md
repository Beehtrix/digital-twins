# Fine-grained personal access tokens

Needs test org: a fine-grained PAT per persona, created and approved by a person in the browser (and approved by the org owner, if the org requires it).

The twin models classic tokens (OAuth scopes, card 028) and App installation tokens ([github-app-auth](github-app-auth.md)). Fine-grained PATs are a third kind, and many consumers now use them:

- **Permissions, not scopes**, per repository and per organisation, like an App's, on a resource owner chosen at creation and a repository selection (all, or a list).
- **Headers.** Believed: no `X-OAuth-Scopes`; `X-Accepted-GitHub-Permissions` on REST responses (as for Apps). Not captured.
- **Refusals.** REST 403 "Resource not accessible by personal access token" (believed); a repository outside the selection reads as 404. GraphQL errors for a field the permissions don't reach: shape not captured.
- **Organisation policy.** An org can require approval of fine-grained PATs, or forbid them; a pending token gets a distinct 403.
- **Expiry** is mandatory (at most a year, unless the org allows none), which overlaps [token-lifecycle](token-lifecycle.md).
- **Rate limits** are the user's, shared with their other tokens (believed).

Model: `token_issued` with a `kind` (`classic`, `fine_grained`), the resource owner, the repository selection and permissions, validated like `app_installation_changed`. Reuse the App permission checks ([app-bot-permissions](app-bot-permissions.md)), since the permission names are the same.

Recording plan: one fine-grained PAT for alpha on `ghtwin-lab` with read-only metadata, contents and pull requests on `sandbox-a` alone, then `scripts/capture/scopes.sh` with it, to see the headers, the 404 for `private-sandbox`, and the refusals.

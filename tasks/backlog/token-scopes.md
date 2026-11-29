# Token scopes in GraphQL

GitHub enforces a classic token's scopes in GraphQL, per field, before the field resolves (observed 2026-11-29 with the persona tokens, which have `gist`, `read:org` and `repo`):

```json
{ "errors": [ { "type": "INSUFFICIENT_SCOPES", "locations": [ ... ],
  "message": "Your token has not been granted the required scopes to execute this query. The 'email' field requires one of the following scopes: ['user:email', 'read:user'], but your token has only been granted the: ['gist', 'read:org', 'repo'] scopes. Please modify your token's scopes at: https://github.com/settings/tokens." } ] }
```

No `path` and no `data` key. Seen on `User.email` (`user:email` or `read:user`), `Organization.requiresTwoFactorAuthentication` and `pendingMembers` (`admin:org`). The twin has no scopes, so a consumer's token always works; one that reads those fields with a token that real GitHub refuses passes against the twin and fails against GitHub. Part of [token-lifecycle](token-lifecycle.md) (scopes and `X-OAuth-Scopes`): a `token_issued` event with scopes, the per-field requirements from GitHub's schema, and this error. The twin returns `membersCanForkPrivateRepositories` as `FORBIDDEN` to non-owners, which is not the scope error: GitHub did that for a token whose scope was enough for the owner.

The [fidelity replay](../../docs/fidelity.md) declares the missing `X-OAuth-Scopes`, `X-OAuth-Client-Id` and `X-Accepted-OAuth-Scopes` headers as "token scopes are not modelled".

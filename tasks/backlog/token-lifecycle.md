# Token lifecycle

Tokens are `token_issued` events that never expire (card 008). Real tokens don't behave that way, and a consumer's handling of the difference is worth testing.

- Revocation (`token_revoked`) and expiry, so a consumer sees 401 "Bad credentials" mid-sync and has to recover.
- An installation token dying with its installation (an uninstalled App's token still resolves today), and the one-hour installation-token expiry.
- Scopes are done for classic tokens as far as the personas show them (card 028); what's left is in [token-scopes](token-scopes.md), [fine-grained-tokens](fine-grained-tokens.md) and [github-app-auth](github-app-auth.md).
- A classic PAT against an OAuth app's token: both send `X-OAuth-Scopes`; only an OAuth app's sends `X-OAuth-Client-Id` (believed: the personas' gh tokens are OAuth app tokens, so a PAT's headers aren't captured). `token_issued` takes the client ID as optional for this.
- Basic auth with a token as the password, which GitHub accepts and the twin answers with 401 `Requires authentication`.
- What GitHub returns for a malformed header like a lone `Bearer` (only `Bearer ` with a trailing space and an empty token were observed).

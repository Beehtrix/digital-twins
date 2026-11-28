# Token lifecycle

Tokens are `token_issued` events that never expire (card 008). Real tokens don't behave that way, and a consumer's handling of the difference is worth testing.

- Revocation (`token_revoked`) and expiry, so a consumer sees 401 "Bad credentials" mid-sync and has to recover.
- An installation token dying with its installation (an uninstalled App's token still resolves today), and the one-hour installation-token expiry.
- Scopes: `X-OAuth-Scopes` and `X-Accepted-OAuth-Scopes` on responses, and 403s for a token missing a scope. Fine-grained tokens and App permissions overlap with [github-app-auth](github-app-auth.md).
- Basic auth with a token as the password, which GitHub accepts and the twin answers with 401 `Requires authentication`.
- What GitHub returns for a malformed header like a lone `Bearer` (only `Bearer ` with a trailing space and an empty token were observed).

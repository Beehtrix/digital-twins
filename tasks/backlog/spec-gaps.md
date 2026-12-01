# Fields GitHub sends that its REST description doesn't have

The pinned REST description (`specs/github/`) lacks some fields GitHub sends. The generated (ogen) server can only send fields in the description, so the twin leaves them out, and the [fidelity replay](../../docs/fidelity.md) declares each ("GitHub sends fields its REST description doesn't have"). Known so far:

- `archived_at` on a pull request's labels (`null` for every captured label), next to `archived_by`, which the description has.
- `secret_scanning_validity_checks_enabled` on `GET /orgs/{org}` for an owner (`false` on the test org, the scopes capture of 2026-12-01). A member doesn't get it.

Options: patch the trimmed description before ogen runs (a small, listed overlay, each entry citing a capture), or wait for GitHub's description to catch up and refresh. The overlay keeps the twin honest only if each patch is backed by a recording.

# GitHub test org

Needs test org: yes. It is the test org's own setup.

A dedicated GitHub org, `ghtwin-lab`, for recording fidelity tests against real GitHub. It was set up by hand following [docs/test-org-setup.md](../../docs/test-org-setup.md). [docs/test-org.md](../../docs/test-org.md) records what exists, and its Status table shows what's done.

Left to do:

- **No new accounts:** `ghtwin-outsider` won't be created. See [persona substitutions](../../docs/test-org.md#persona-substitutions).
- **`ghtwin-charlie`:** flagged, and can't accept its org invite. Appealing to GitHub Support is optional. Use it as the authenticated non-member: record the pending-invitee case first, then withdraw the invite. Mark recordings from it as from a flagged account.
- **Outside collaborator:** try `charlie` as a collaborator on `private-collab`. Fallback: temporarily remove `bravo` from the org, add it as a collaborator, record, then re-invite and restore write. `private-sandbox` must keep returning 404 to non-members.
- **Read-only member:** temporarily downgrade `alpha` on one repo.
- **Tokens for the recording tool, including from the agent sandbox:** a wrapper that sets `GH_CONFIG_DIR` for personas, and `op read` or `op run` for the App key. [scripts/github-app-check.sh](../../scripts/github-app-check.sh) shows the App side.
- **`ghtwin-app-writer`:** the second App, with write access for bot actors. Its planned permissions are in test-org.md.
- **A minimal App** for the "no permission" cases: see [github-app-auth](github-app-auth.md).
- **Fine-grained PATs** as a later auth case.

# GitHub test org

A dedicated GitHub org, `ghtwin-lab`, for recording fidelity tests against real GitHub. It was set up by hand following [docs/test-org-setup.md](../../docs/test-org-setup.md). [docs/test-org.md](../../docs/test-org.md) records what exists, and its Status table shows what's done.

Left to do:

- **`ghtwin-outsider`:** sign up on a later day, hours after any other signup. Make it an outside collaborator on `private-collab`, accepted, but never a member, and never a collaborator on `private-sandbox`, which must keep returning 404 to it.
- **`ghtwin-charlie`:** its profile is hidden, probably flagged. Check `users/ghtwin-charlie` without a token. If it's still 404, appeal to GitHub Support from the account, honestly. Accept the org invite and grant write (as for bravo) only once it's visible.
- **Tokens for the recording tool, including from the agent sandbox:** a wrapper that sets `GH_CONFIG_DIR` for personas, and `op read` or `op run` for the App key. [scripts/github-app-check.sh](../../scripts/github-app-check.sh) shows the App side.
- **`ghtwin-app-writer`:** the second App, with write access for bot actors. Its planned permissions are in test-org.md.
- **A minimal App** for the "no permission" cases: see [github-app-auth](github-app-auth.md).
- **Fine-grained PATs** as a later auth case.

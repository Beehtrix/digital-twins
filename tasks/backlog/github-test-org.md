# GitHub test org

A dedicated GitHub org for recording fidelity tests against real GitHub, being set up by hand.

- Free org with a neutral name, not part of any company's enterprise account.
- Persona accounts (an author, two reviewers and a non-member) using personal email with plus addressing; passwords and 2FA in a dedicated 1Password vault.
- A read-only GitHub App installed on the org (consumers often authenticate as an App), plus a `gh` OAuth login per persona, for scripts acting as users. Fine-grained PATs are a later auth case to test.
- Check GitHub's terms on machine accounts, and free-plan limits on private repos (draft PRs, branch protection). Keep most repos public; one private repo for 404 vs 403.
- Known gap: many real consumers target Enterprise Cloud orgs (SAML SSO and so on).
- Agent follow-up once it exists: document it in `docs/`, and check tokens reach the recording tool (e.g. `GH_CONFIG_DIR` or `op run`), including from the sandbox.

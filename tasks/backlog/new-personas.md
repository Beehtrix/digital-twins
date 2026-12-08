# New personas: delta and outsider

Needs test org: yes, all of it. Jack does the browser steps; an agent checks and records.

On hold indefinitely (2026-12-08): another new account was flagged, so no new GitHub accounts are made for now. Split out of card 046, which keeps the writer App. Promote this when Jack says accounts can be made again; make them from two IPs hours apart (charlie was flagged after four signups from one IP in under an hour). The step-by-step guide is in Jack's `~/Downloads/ghtwin-new-accounts.md`; [the setup handover](../../docs/test-org-setup.md) has the original procedure.

| Login | Role | In the org |
| --- | --- | --- |
| `ghtwin-delta` | The clean second reviewer charlie was meant to be; the member to downgrade to read-only | Member, write on `sandbox-a`, `sandbox-b`, `private-sandbox` |
| `ghtwin-outsider` | Clean authenticated non-member: private repo 404s, `authorAssociation` NONE/CONTRIBUTOR, fork PRs, the outside collaborator on `private-collab` | No |

Each set up like the other personas: 1Password item, Firefox container, TOTP, email privacy, bio, gh login under `~/.config/gh-ghtwin/<persona>`. Check each isn't hidden (`users/<login>` returns 200 logged out), a few hours later and the next day. Then update [test-org.md](../../docs/test-org.md) (Status, Actors, Credentials, user ids, the substitutions that no longer apply), add them to `internal/fidelity/lab/lab.go`'s persona map with their real ids, and see [capture-new-personas](capture-new-personas.md).

Done when: `gh api user` works for both from their config dirs, Jack's own `gh auth status` is unchanged, `delta` reads `private-sandbox` and `outsider` gets 404 on it.

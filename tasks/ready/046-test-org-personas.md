# 046: New personas and the writer App

Depends on: none

Needs test org: yes, all of it. Jack does the browser steps; an agent checks and records.

## Goal

The test org has two clean new personas and a second App with write access, recorded in the docs, so captures from card 049 on can cover members, non-members and bot writers without stand-ins.

## Context

On 2026-11-29 we decided no new accounts could be made, and stood `charlie` (flagged) and temporary role changes in for the missing personas ([persona substitutions](../../docs/test-org.md#persona-substitutions)). On 2026-12-03 Jack decided to make two more, from two IPs hours apart (charlie was flagged after four signups from one IP in under an hour). The step-by-step guide for the accounts is in Jack's `~/Downloads/ghtwin-new-accounts.md`; [the setup handover](../../docs/test-org-setup.md) has the original procedure for accounts and Apps.

| Login | Role | In the org |
| --- | --- | --- |
| `ghtwin-delta` | The clean second reviewer charlie was meant to be; the member to downgrade to read-only | Member, write on `sandbox-a`, `sandbox-b`, `private-sandbox` |
| `ghtwin-outsider` | Clean authenticated non-member: private repo 404s, `authorAssociation` NONE/CONTRIBUTOR, fork PRs, the outside collaborator on `private-collab` when a capture adds it | No |
| `ghtwin-app-writer[bot]` | Bot writer; its missing permissions give the "Resource not accessible by integration" 403s the reader App can't | Installed on all repos |

`charlie` stays as it is: flagged, pending invite, the flagged-account case.

## In scope

- Both accounts, set up like the other personas: 1Password item, Firefox container, TOTP, email privacy, bio, gh login under `~/.config/gh-ghtwin/<persona>`. Check each isn't hidden (`users/<login>` returns 200 logged out), a few hours later and the next day.
- `delta` joins the org and gets write on the three repos; `outsider` doesn't.
- `ghtwin-app-writer`, set up like the reader (owned by the org, installable only on it, webhook off, no callback, no client secret, all repos). Repository permissions: Administration, Contents, Issues, Pull requests and Checks read and write; Metadata read. Organisation permission: Members read and write. Nothing else, so other reads give the integration 403. Key in 1Password as `ghtwin-app-writer` (fields and attachment as the reader's).
- Docs: [test-org.md](../../docs/test-org.md)'s Status, Actors, App and Credentials sections, user ids, and replacing the "no new accounts" decision and the substitutions that no longer apply. Anything learned goes in "Things we learned".

## Left for later (stays here as notes for the cards that need them)

- **Fine-grained PATs** as a later auth case ([fine-grained-tokens](../backlog/fine-grained-tokens.md)).
- **A minimal read App** for the narrowest "no permission" cases, if the writer's gaps aren't enough ([github-app-auth](../backlog/github-app-auth.md)).

## Done when

- [ ] `gh api user` works for `delta` and `outsider` from their config dirs, and Jack's own `gh auth status` is unchanged.
- [ ] `delta` reads `private-sandbox`; `outsider` gets 404 on it.
- [ ] An installation token minted for `ghtwin-app-writer` lists the org's repos and shows the planned permissions.
- [ ] test-org.md describes what exists, with no stale substitutions.

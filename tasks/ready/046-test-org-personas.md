# 046: The writer App

Depends on: none

Needs test org: yes, all of it. Jack does the browser steps; an agent checks and records.

## Goal

The test org has a second App with write access, recorded in the docs, so captures from card 048 on can cover a bot writer and the "Resource not accessible by integration" 403s the reader App can't give.

## Context

On 2026-11-29 we decided no new accounts could be made. On 2026-12-03 Jack decided to make two more personas (`ghtwin-delta`, `ghtwin-outsider`); on 2026-12-08 another new account was flagged, so new accounts are on hold indefinitely and the personas moved to the backlog ([new-personas](../backlog/new-personas.md)). An App isn't an account, so this card keeps the writer App. [The setup handover](../../docs/test-org-setup.md) has the procedure for Apps; until the personas exist, captures use the [persona substitutions](../../docs/test-org.md#persona-substitutions).

## In scope

- `ghtwin-app-writer`, set up like the reader (owned by the org, installable only on it, webhook off, no callback, no client secret, all repos). Repository permissions: Administration, Contents, Issues, Pull requests and Checks read and write; Metadata read. Organisation permission: Members read and write. Nothing else, so other reads give the integration 403. Key in 1Password as `ghtwin-app-writer` (fields and attachment as the reader's).
- Docs: [test-org.md](../../docs/test-org.md)'s Status, Actors, App and Credentials sections. Anything learned goes in "Things we learned".

## Out of scope

- New persona accounts: [new-personas](../backlog/new-personas.md), on hold.
- **Fine-grained PATs** as a later auth case ([fine-grained-tokens](../backlog/fine-grained-tokens.md)).
- **A minimal read App** for the narrowest "no permission" cases, if the writer's gaps aren't enough ([github-app-auth](../backlog/github-app-auth.md)).

## Done when

- [ ] An installation token minted for `ghtwin-app-writer` lists the org's repos and shows the planned permissions.
- [ ] test-org.md describes the writer App.

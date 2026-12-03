# 048: Capture as the Apps and the new personas

Depends on: 046

Needs test org: to run the capture library as each new actor. Building it doesn't.

## Goal

`scripts/capture/lib.sh` can act as every actor in one script: the personas (including `delta` and `outsider`), the reader App's installation and the writer App's installation, with no token printed or stored.

## Context

Captures so far act only as personas through their gh config dirs. Card 028 couldn't record anything as the App because its key is in 1Password ([github-app-auth](../backlog/github-app-auth.md)). [scripts/github-app-check.sh](../../scripts/github-app-check.sh) already mints an installation token from `op://ghtwin/ghtwin-app-reader/private-key.pem` and revokes it. [Raw captures](../../docs/raw-captures.md) describes the library and the redactions.

## In scope

- A persona name per App installation (`reader-app`, `writer-app`) that the library resolves to an installation token minted from the key through `op`, cached for the run in memory or a private temp file, and revoked at the end.
- The new personas in the library, the replay's persona list and the lab world (their logins, ids and lab tokens).
- Redactions checked for installation tokens and JWTs.
- A smoke capture: `GET /installation/repositories` and one read as each App, kept as a scenario if it's useful, else discarded.

## Out of scope

- Modelling App auth in the twin (JWTs, installation tokens): [github-app-auth](../backlog/github-app-auth.md) and the milestone cards.

## Done when

- [ ] A capture script can call `as reader-app` and `as writer-app` beside the personas, and no token lands in a capture or the terminal.

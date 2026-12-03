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

## Progress

2026-12-04, part done (card 046 isn't, so the new actors don't exist and `op` timed out unattended).

Done:

- `scripts/capture/lib.sh`: `reader-app` and `writer-app` (installation tokens minted from the key through `op`, held in memory, re-minted before expiry, revoked at exit), `reader-app-jwt` and `writer-app-jwt` (App JWT, `Authorization: Bearer`), and `API_VERSION` (already a parameter, now documented and checked for both versions). `writer-app` fails with a clear message while `ghtwin-app-writer` doesn't exist. The JWT signing was tested offline with a throwaway key and a stand-in `op`; minting and revoking against GitHub is untested.
- `redact.jq` scrubs GitHub tokens and JWTs (checked: it changes none of the latest four captures).
- `scripts/capture/app-smoke.sh`: the smoke scenario (installation repositories, a repository, a PR, the rate limit and `/app` as each App; `/app` as the installation, expecting 401/403; then four personas and the Apps in both REST versions). `APPS=0` skips the Apps.
- Docs: [raw captures](../../docs/raw-captures.md#running) and [test org](../../docs/test-org.md#credentials).
- Run as the existing personas with `API_VERSION=2026-03-10` (discarded): 200 everywhere, no token in any file. New observation: anonymously, `X-GitHub-Api-Version: 2026-03-10` answers `x-github-api-version-selected: 2022-11-28`; the personas get `2026-03-10`.

Left for after 046:

- Unlock 1Password and run `scripts/capture/app-smoke.sh` (reader), then `WRITER=1 scripts/capture/app-smoke.sh`; keep the scenario if its answers are useful, adding it to the scenario table; check `jq` over the files for `ghs_` and `eyJ`.
- The new personas `delta` and `outsider`: add to `lib.sh` nothing special (any gh config dir name works), but add their logins and ids to `internal/fidelity/lab/lab.go` (the persona map), and the lab world, from the real values card 046 produces. Not added now, so no invented ids can reach a recording.
- Tick the Done when box and finish the card (Outcome, `git mv` to `done/`, milestones row).

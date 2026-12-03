# 044: Record the REST API root

Depends on: 040

Needs test org: yes, for the personas. Run the capture script that card 040 wrote (`scripts/capture/`).

## Goal

The `GET /` the twin serves (card 040, "believed") is checked against GitHub's for each kind of caller, and replays in `mise run fidelity`.

## Context

Card 040 served `GET /` from GitHub's documented example and wrote `scripts/capture/root.sh`. Things for the recording to settle (see 040's Outcome):

- Whether `X-Accepted-OAuth-Scopes` is empty on `GET /`.
- The `2026-03-10` body. A stray anonymous call during 040's dry run suggested GitHub answers `X-GitHub-Api-Version: 2026-03-10` with `x-github-api-version-selected: 2022-11-28` and keeps `authorizations_url` and `hub_url`, which the twin drops for 2026-03-10 as the description does. That observation wasn't kept; the recording decides.
- `HEAD /`. The replay treats any method but GET as a write and skips it, so a recorded `HEAD` needs the replay to compare it as a read.

## In scope

- `GET /` anonymously, as alpha, admin and charlie, and with a bad token; `HEAD /`. Status, every header (`X-OAuth-Scopes`, `X-Accepted-OAuth-Scopes`, rate-limit resource and cost), body and ETag.
- Commit the capture, add the scenario, `mise run gen` the recording, and fix or declare every divergence with a root cause.
- Move what's confirmed from believed to captured in the doc card 040 wrote.

## Done when

- [ ] The capture replays with nothing unexplained.

## Outcome

Done 2026-12-03 on a machine with the persona tokens. `scripts/capture/root.sh` ran unchanged (reads only, so no lab chapter and no PR numbers consumed): `captures/20261203T121724Z-root` (31 files), scenario `root`. `mise run fidelity`: 0 unexplained; `root` scores 90.6% (the rest is declared: budgets, weak ETags, edge headers), total 95.4% across 22 scenarios (was 95.4% across 21).

**Settled** ([rest-organisation.md](../../docs/rest-organisation.md)):

- `X-Accepted-OAuth-Scopes` is empty on `GET /`, as the twin had it; the body, key order and cost (one core request) matched with no change.
- **2026-03-10:** a token gets the body without `authorizations_url` and `hub_url`, as the twin had it. An anonymous caller is answered as 2022-11-28 (`x-github-api-version-selected: 2022-11-28`, both keys kept), which 040's stray observation had right. The twin now does that on `/` only; no other route was captured anonymously with 2026-03-10, so the others keep the version asked for (a broader rule broke the agreement tests, which read anonymously with 2026-03-10).
- **`HEAD /`** is 200 with the GET's headers, `Content-Length` and ETag, and costs one request. The replay already treated `HEAD` as a read, so it needed no change. The twin answered 404; it now serves `HEAD` on every GET route as the GET (believed away from `/`).
- A bad token's `HEAD` is the same 401 as its GET.

**Declared** (`declarations_044_root.go`): anonymous `/` has a weak ETag, which makes the replay's weak `If-None-Match` a 200 on the twin (cause: weak ETags); budgets on `/rate_limit`; the edge's `Access-Control-Expose-Headers` on the bad token; anonymous `/rate_limit` from fasthttp. Two `where` constants (`whereBudgets`, `whereAnyHdr`) replace repeated strings.

Nothing for the backlog.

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

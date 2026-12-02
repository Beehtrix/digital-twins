# 044: Record the REST API root

Depends on: 040

Needs test org: yes, for the personas. Run the capture script that card 040 wrote (`scripts/capture/`).

## Goal

The `GET /` the twin serves (card 040, "believed") is checked against GitHub's for each kind of caller, and replays in `mise run fidelity`.

## In scope

- `GET /` anonymously, as alpha, admin and charlie, and with a bad token; `HEAD /`. Status, every header (`X-OAuth-Scopes`, `X-Accepted-OAuth-Scopes`, rate-limit resource and cost), body and ETag.
- Commit the capture, add the scenario, `mise run gen` the recording, and fix or declare every divergence with a root cause.
- Move what's confirmed from believed to captured in the doc card 040 wrote.

## Done when

- [ ] The capture replays with nothing unexplained.

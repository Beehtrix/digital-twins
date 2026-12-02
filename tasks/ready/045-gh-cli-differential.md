# 045: gh CLI against the test org and the twin

Depends on: 041

Needs test org: yes, for the GitHub half. Run the script that card 041 wrote.

## Goal

The gh read commands in card 041 give the same `--json` output against the `ghtwin-lab` repositories as against the twin's lab world, for each persona: differential testing with a real consumer.

## In scope

- Run card 041's script as alpha, bravo, admin and charlie against the lab, and as the same viewers against the twin with the lab world loaded. Normalise as the fidelity replay normalises (IDs, node IDs, timestamps by format and order).
- Save gh's output from GitHub as a recording, so the twin's side reruns with no token, and either add it to `mise run fidelity` or a test in `mise run check`.
- Fix or declare each divergence by root cause; new work beyond a small fix goes to `backlog/`.

## Done when

- [ ] Every command in card 041's table agrees with GitHub, or its difference is declared with a root cause.

# 032: Push visibility lag

Depends on: 029

Needs test org: no. The `push-lag` capture (2026-12-02).

## Goal

A push reaches its pull request in the twin after the delay GitHub shows, on both APIs, as a consistency setting that tests can set to 0.

## Context

Backlog: [push-visibility-lag](../backlog/push-visibility-lag.md). `push-lag` pushes three times through the contents API to sandbox-a PR #9 and reads the PR (REST, GraphQL, `/commits`) back to back for 8 s after each push, about four reads a second. From it, settle per field: when `head.sha`/`headRefOid`, `commits`, `changed_files`/`additions`, `updated_at` and `mergeable` change relative to the push's commit time and the contents API's response, and whether REST and GraphQL agree at each read. Earlier evidence: `pr-bumps` 151, 167, 176 and `review-decision` (about 1 s).

## In scope

Analyse the capture (write the numbers into docs/consistency.md), then model the lag as a visibility rule (a `push_visibility_delay` in `/_twin/consistency`, fixed in the tick, hidden at read time), set in the lab from the capture.

## Done when

- [ ] `push-lag` steps match or are declared.
- [ ] docs/consistency.md has the rule and its evidence.

# 002: Strict golangci-lint

Depends on: none

## Goal

A strict golangci-lint configuration for the repo that also enforces the determinism rules.

## Context

`mise.toml` installs Go and golangci-lint (both `latest` for now), but there are no tasks or lint configuration yet. The twin is mostly written by agents, so strict linters are cheap guardrails. Formatting and pure style preferences don't matter; correctness, error handling, determinism and maintainability do.

## In scope

- Research the linters and formatters available in golangci-lint v2.15, including which support `--fix`.
- `.golangci.yml` starting from `default: all`, disabling formatting and style-only linters (e.g. `revive`, `wsl`, `nlreturn`, `lll`, `varnamelen`) and anything else that's noise, with a one-line reason next to each disabled linter.
- Enforce determinism with `forbidigo` and/or `depguard`: ban `time.Now`, `time.Since`, `time.Until`, `math/rand`, `math/rand/v2` and similar sources of nondeterminism everywhere except the packages that will own the clock and the seeded random source. Those packages don't exist yet: choose and document the paths (e.g. `internal/clock`), and the exception.
- Exclude generated code (the GraphQL and REST codegen output arrives in cards 003 and 004).
- Use gofmt (or gofumpt, if worth it) as the formatter.
- In `mise.toml`, pin Go and golangci-lint (v2.15) and add `check` (report-only: `go test`, golangci-lint, `gofmt -l`) and `verify` (may auto-fix: gofmt, `go mod tidy`, lint `--fix`, tests, oxfmt on the docs) tasks, as described in AGENTS.md. Install oxfmt through mise too.

## Out of scope

- CI.

## Done when

- [ ] `.golangci.yml` exists, with reasons for every disabled linter and every exclusion.
- [ ] A small throwaway check shows `time.Now` and `math/rand` are rejected outside the allowed packages (don't commit it).
- [ ] `mise run check` passes.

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

## Outcome

Done 2026-11-28.

- **Tools pinned in `mise.toml`:** Go 1.27.4, golangci-lint 2.15.0, oxfmt 0.80.0. oxfmt is only available from npm, so Node 24.22.3 is pinned too.
- **Tasks:**
  - `check` (report-only) runs `go test`, `golangci-lint run`, `golangci-lint fmt --diff` and `oxfmt --check`. It uses `fmt --diff` rather than `gofmt -l`, because `gofmt -l` exits 0 even when files need formatting. It also checks the docs.
  - `verify` runs `golangci-lint fmt`, `go mod tidy`, `golangci-lint run --fix`, `oxfmt`, then the tests.
- **`.golangci.yml`:** `default: all`, with a reason next to each disabled linter. The disabled ones are:
  - the deprecated duplicates of `_v2`/`_v5` linters
  - layout and formatting
  - style preferences
  - noise for this codebase, e.g. `tagliatelle` (JSON tags must match GitHub's names) and `mnd` (GitHub's numbers)
  - complexity duplicates of `gocognit`

  Linters for libraries we don't use stay on, because they cost nothing. `nolintlint` requires `//nolint` to name the linter and give a reason.

- **Determinism:**
  - `forbidigo`, with type analysis, bans `time.Now`, `time.Since`, `time.Until`, `time.Sleep`, `time.After`, `time.AfterFunc`, `time.Tick`, `time.NewTimer` and `time.NewTicker` everywhere except `internal/clock/`.
  - `depguard` bans `math/rand`, `math/rand/v2` and `crypto/rand` everywhere except `internal/rng/`.
  - A throwaway probe (not committed) confirmed both fire, including through an import alias and a method value (`now := t.Now`), and that `internal/clock` and `internal/rng` pass.
  - The bans apply to tests too.
- **Generated code:** `exclusions.generated: strict` skips files with the standard `Code generated ... DO NOT EDIT.` header, which gqlgen and ogen both emit, so cards 003 and 004 don't need path exclusions.
- **Formatter:** gofmt with `simplify`. gofumpt wasn't worth it, because formatting doesn't matter here.
- **oxfmt:**
  - It formats Markdown, JSON, YAML and TOML. It ignores `.claude/**` (agent worktrees) and `specs/**` (vendored specs from card 001).
  - The tasks pass `--disable-nested-config`. Without it, the copy of `.oxfmtrc.json` inside an agent's worktree overrides the ignore list for that worktree's files.
  - The first run reformatted existing docs: table padding, `*em*` to `_em_`, and a blank line after nested lists.
- **`.gitignore`:** added for `.claude/worktrees/` and `.claude/settings.local.json`.
- **For later cards:** card 008 should pass the clock in. Wall-clock mode lives in `internal/clock`, so the server binary itself doesn't need a lint exception.

### Follow-up: error handling

- **err113 is now on.** It was first disabled as noise. It bans ad hoc errors (`errors.New` or `fmt.Errorf` without `%w`, made at the call site) and `==` comparison of errors, so errors are sentinels, wrapped with `%w` and checked with `errors.Is`.
- **Custom error types are banned by `errors_test.go`.** No golangci-lint linter bans types that implement `error` (`errname` only checks their names). So a test parses every hand-written Go file and fails on any `Error() string` method, including on generic types. Exceptions go in the test's allowed list, with a reason. Generated code is skipped by its header. A throwaway probe confirmed it catches both kinds.

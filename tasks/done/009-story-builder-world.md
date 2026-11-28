# 009: Story builder world

Depends on: 005, 007

## Goal

A Go fluent builder for writing event stories, and the curated base world of organisations, repos and people built with it. Card 017 adds pull requests to the same world.

## Context

See "Seeding" in [AGENTS.md](../../AGENTS.md). Tests should talk about a small world you can name ("acme/api, the fifth PR"), with boundary stories layered on top later (card 015).

## In scope

- A builder, e.g. `w.Org("acme").Member("alice").Repo("api").Private().Collaborator("carol", Write)`, that produces events through the same validation as the append function and serialises to JSONL. Design it so card 017 can extend it to `...PR(42).By("alice").Review(...)`.
- The base world, at fixed dates:
  - an org with an owner, members (one with a public membership), a pending invitation, an outside collaborator and a non-member
  - an App installation
  - 2–3 small repos, public and private, with permissions given in different ways
  - a second owner of repos: a user account with its own repos

  Shape it like the [test org](../../docs/test-org.md), so that recordings and the twin cover the same kinds of viewer, but use the twin's own names.

- The base world committed as a JSONL seed, regenerated from the builder, with a test that it's current.

## Out of scope

- A random generator for volume (backlog).
- Boundary stories (015).

## Done when

- [ ] The base world loads into the server and the projection.
- [ ] The builder is documented by example in tests.
- [ ] `mise run check` passes.

## Outcome

Built, all described in [docs/base-world.md](../../docs/base-world.md) (linked from AGENTS.md):

- **`internal/story`**: the fluent builder. `story.New(t0)` gives a `World` with `User`, `Org(login, owner)` (`Member`, `Invite`, `Configure`, `Plan`, `Repo`, `App`), `User.Repo`, and `Repo` steps (`Private`, `AutoInit`, `Collaborator`, `SetVisibility`, `Archive`, ...), `App` (`Install`, `InstallOn`, `Token`), time (`At`, `Wait`, `Step`) and `Do(actor, payload)` for any other cause. Every step is `Log.Append` on a real log with the organisation domain, so there is no second set of rules; errors wrap `ErrStory` and the log's own sentinel. Documented by example tests.
- **`internal/world`**: `Base()` tells the base world, `BaseJSONL()` is the embedded committed seed (`internal/world/base.jsonl`, 41 events), `Viewers()` lists each viewer kind with its token, and `gen` regenerates the seed. `mise run gen` runs `go generate ./internal/world/...`; `TestBaseSeedIsCurrent` fails when it is stale.
- **The world**: `acme` with owner `owen`, members `alice` (public membership), `bob`, `dana` (base permission only), pending invitee `carol`, outside collaborator `dave`, non-member `erin`, user `frank` with `frank/dotfiles` and `frank/notes`, and the App `acme-reader`. Repos `acme/api` (public), `acme/ops` and `acme/billing` (private). A token for every viewer (`fake-token-<login>`, `fake-token-acme-reader-installation`). Tests load it into the twin, the server and the binary, check every viewer's token and what each viewer sees of each repository.

Decisions (recorded in docs/base-world.md):

- The builder keeps the **first error and then does nothing**, so a fluent chain needs no error returns; everything that reads the story out returns it, and `Check(t)` fails a test.
- **Creation waits for its modifiers** (`Repo("api").Private()`), emitted at the next step. Card 017's `PR(42).By("alice").At(t0)` follows the same pattern.
- The builder has **no clock**, so a future-dated story is recorded rather than scheduled; scheduling happens at load.
- Names are the twin's own; the stand-ins for the test org's personas are in the doc. Three org repos map the four test-org repos (no `sandbox-b`).

For card 017: add the PR domain to `domains.All` in `internal/domains`, the one list the twin and the builder share (follow-up commit; card 008's note about `twin.domains()` is superseded), add PR handles in the `story` package, and put the PRs after the base world's last event (2025-04-15) in `world.Base`. No card needs correcting.

Deferred: forks, profile and installation-change steps (use `Do`), and a second public repository.

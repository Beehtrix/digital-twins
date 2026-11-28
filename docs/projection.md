# Projection

> How the SQLite projection works: one event per tick, derived state in systems, the organisation schema, how reads see only what is visible, and where later domains plug in (card 007).

## Shape

```mermaid
flowchart LR
    log[eventlog.Log] -->|"Observe(event)<br/>after validation"| tick
    subgraph proj [projection.Projection, one transaction]
        tick[tick] --> apply["Module.Apply<br/>the event's direct effect"]
        apply --> sys["every module's Systems, in order<br/>counts, permissions, updated_at"]
    end
    sys --> db[(SQLite, in memory)]
    db --> reads["Reads: Repo, OrgRepos, ...<br/>GraphQL and REST, cards 010 and 011"]
```

- **`internal/projection`** is the engine and knows nothing about GitHub: a `Module` owns tables, the event types it applies and its systems. `Projection` implements `eventlog.Observer`, so the log applies each event before recording it, and an error from the projection breaks the log (`ErrObserver`, then `ErrBroken`). It is the one fallible observer.
- **`internal/projection/orgproj`** is the organisation domain's module: the schema, one apply function per `orgdomain` event type (a test fails if one is missing), the systems, and the reads.
- **One tick** is one event in one transaction: apply it, then run every module's systems. A failure rolls the transaction back, so the database never holds half a tick. Nothing else writes to the database; the only writers are `Observe` and `Rebuild`.
- **Database**: `modernc.org/sqlite`, in memory, one connection (which is also the single-writer rule), foreign keys on and `STRICT` tables, so a dangling reference fails loudly. Rows must be fully read before the next statement runs.
- **Rebuild** builds a fresh database from `Log.Events()` and swaps it in only if every event applies. The tests check, after every event of a story, that the incremental database and a rebuilt one have identical `Dump`s (every table, rows sorted by all columns).

## Reads see only what is visible

The projection holds exactly what the log has admitted. The log keeps future-dated events in its schedule and admits them (sequence, validation, observers) only when the clock reaches them, so nothing the clock hasn't reached is in the database. There is no visibility filter in SQL to forget. The rule for a server is the log's: call `Log.Visible`, `SetClock` or `AdvanceClock` before reading, so a wall clock's due events are applied first. A scheduled event dropped when due never reaches the projection. `TestReadsSeeOnlyWhatIsVisible` and `TestDroppedScheduledEventLeavesNoTrace` cover it.

## Organisation schema

Both APIs read these rows; REST's `snake_case` and GraphQL's `camelCase` fields come from the same columns. Details and the conventions (IDs, timestamps, lookup keys, NULLs) are in the comment at the top of [schema.go](../internal/projection/orgproj/schema.go).

| Table | Holds | Notes |
| --- | --- | --- |
| `actors` | Users, organisations, bots | One ID space. `login_key` is the lowercase lookup. A bot takes its App's ID |
| `orgs` | Organisation settings, plan, counts | Counts and `filled_seats` are derived |
| `memberships` | Members and pending invitations | `role`, `state`, `public`. Sort by user ID |
| `repos` | Repositories | Indexed for the listing sorts, each ending in the ID tie-break |
| `collaborations` | Direct grants | An outside collaborator is one whose user has no active membership |
| `repo_permissions` | Effective permission of each user and bot on each repository, at least read | Derived. The viewer join for every read |
| `apps`, `installations`, `installation_repos`, `installation_permissions` | Apps and their installations |  |

- **IDs.** The database ID is the sequence of the creating event. Node IDs are never stored: `Repo.NodeID` and `Actor.NodeID` derive them from the kind and ID (`internal/ids`). A node ID lookup parses to a kind and ID and queries by ID.
- **Viewer-dependent reads.** A repository is visible to a viewer if it is public or the viewer has a `repo_permissions` row. An anonymous or unknown viewer has no rows and sees only public repositories. Hidden and missing give the same `ErrNotFound`, which REST turns into 404 and GraphQL into `NOT_FOUND`.
- **Keyset pagination.** A listing orders by (sort key, ID) and continues strictly after the cursor's pair: `projection.Cursor` is opaque and carries the key and the ID, never an offset. `OrgRepos` supports REST's four sorts in both directions. Ties break by ID in the sort's direction (believed). The page-size cap (100) belongs to the API layer.
- **Not stored, so not served**: anything domain.md doesn't list as core. NULL means "not set"; each API decides how to render it. Plan columns are NULL until `org_plan_set`.

## The permission rule is shared

`orgdomain.Access.Permission` is the one implementation of the effective-permission rule. `orgdomain`'s validation index and the projection's `permissions` system both build an `Access` and ask it, so there are not two copies of the rule. They build the inputs separately (one from maps, one from tables), so `TestPermissionsAgreeWithOrgdomain` checks every actor against every repository after every event of the story, including the anonymous and unknown viewer, an App's bot and a removed member's surviving grant. `orgdomain.DefaultSettings` and `orgdomain.BotLevel` are shared the same way, and a test checks a new org's row against the defaults.

## Systems

Systems run after the event is applied, in module order and then the order a module lists them, all in the same tick. Each reads what the ones before it wrote. The organisation module's:

1. `org_counts`: public and private repository counts and filled seats (believed: active members only), brute force over all orgs.
2. `permissions`: deletes and rebuilds `repo_permissions` from the tables, for every organisation-domain event, so no event type can forget to update it. O(users x repositories) per tick, fine at test scale ([backlog](../tasks/backlog/incremental-permissions.md)).
3. `updated_at`: sets `updated_at` to the event's time on the rows `bumpRules` names.

### Where later systems go

- **`updatedAt` bump rules (card 013).** `bumpRules` in [bump.go](../internal/projection/orgproj/bump.go) is the single table from event to rows bumped. What is there is believed: organisation profile and settings, repository settings, visibility and archiving, a user's own profile. Collaborator, membership and creation events bump nothing (whether they bump the organisation is open, question 8). 013 changes this table from recordings; the pull request module (017) adds a bump table of its own for PRs ("every change to a PR or its children bumps the PR's `updatedAt`, except reactions on comments") and lists its `updated_at` system after its derived-state systems.
- **`reviewDecision` (card 014)** is a system of the pull request module: recompute it from the review rows each tick, listed before that module's `updated_at` system, so a review's effect on derived state lands in the same tick. It needs no hook in the organisation module.
- **A new domain (card 017)** is a package with a `projection.Module`: its schema (tables after the ones they reference, and foreign keys to the organisation tables for repositories and actors), an apply function per event type, and its systems. Wire it with `projection.New(orgproj.Module{}, prproj.Module{})`. Event types must be unique across modules (`ErrDuplicateType`). Its systems see every event, so an organisation event that changes who can read a repository can invalidate pull request reads: PR reads should join `repo_permissions` for visibility rather than copy it.

## Decisions

- **The engine is separate from the organisation module**, so the pull request domain adds a module and the engine stays unchanged. The alternative, one package with every table, was simpler for one domain but would make 017 edit shared code.
- **Brute-force systems over incremental ones.** AGENTS.md allows it at test scale, and it makes "the projection is a pure function of the events" easy to test. Incremental maintenance is a [backlog idea](../tasks/backlog/incremental-permissions.md).
- **Believed rules in the projection** are labelled `believed:` like the log's: an auto-initialised repository is non-empty and pushed at creation, a fork copies the source's emptiness and `pushed_at`, the repository feature defaults, `filled_seats`, and the bump rules.
- **Projection errors are fatal** (the log's rule, from card 005). A bad apply is a bug in the twin, not a rejected cause, so the log is rebuilt rather than carried on.

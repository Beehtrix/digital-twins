# Event log

> How the twin's event log works: the envelope, the one append function, the domain pattern later domains follow, JSONL, IDs, and the decisions behind them (card 005).

## Shape

```mermaid
flowchart LR
    seed[Seed JSONL] -->|Load| admit
    control["/_twin endpoints, later"] -->|Append| admit
    builder[Story builder] -->|Append| admit
    subgraph log [eventlog.Log]
        admit[admit: sequence, actor, type,<br/>timestamp, then Domain.Check] --> events[(events in sequence order)]
        admit --> apply[Domain.Apply]
    end
    events --> projection[Projection, card 007]
```

- **Envelope** (`internal/eventlog`): `Seq`, `At`, `Actor`, and a typed `Payload`. The payload holds only the cause. Derived fields never appear in it.
- **One admission path.** `Log.Append` (live) and `Log.Load` (JSONL) both call `admit`, so a seeded event gets exactly the validation an API write will. A rejected event records nothing and doesn't use a sequence number.
- **Sequence** starts at 1 and rises by one. `Load` requires the file's `seq` to be the next one, so a gap or repeat fails.
- **Timestamps** are whole seconds in UTC and never decrease as the sequence rises. Ties are allowed. An event may be dated in the future of the clock's now (seeded future events); what is visible when is the projection's concern.
- **Actor** is required. It is a user's login, an App's bot (`slug[bot]`), or `twin` (`orgdomain.HarnessActor`) for causes that are GitHub's own, like a plan being set. No user can take the login `twin`.

## Decisions

- **`Clock` has one method, `Stamp()`**: the timestamp for the next event, moving a stepping clock on. Card 006 implements it for manual, fixed-step and wall clocks, and adds whatever read-only "now" the projection needs. A draft with its own `At` (a seed, a builder's `At(t0)`) never calls it, and the clock may be nil. If the clock is behind the last event, the append fails with `ErrTimestamp` rather than bending the order.
- **References are logins and `owner/name`, not IDs.** Fixtures are written by people, and v1 has no renames. They are matched case-insensitively and keep the case they were created with, as on GitHub.
- **Domains own their validation state.** The log knows nothing about GitHub. A `Domain` supplies its payload types, `Check` (read-only, against the log so far) and `Apply` (records an admitted event in an index). That index only answers "is this cause allowed now"; it is not the projection and is never served. Two copies of the state is the price of validating before card 007 exists, and of the log not depending on SQLite.
- **A domain can depend on another.** The pull request domain (card 017) takes the `*orgdomain.Domain` and asks `Permission`, `CanRead` and `ActorExists` ("no comment from an actor who can't see the repo").
- **Payload decoding is strict.** Unknown fields, a missing or `null` payload, trailing data and a sub-second or non-UTC timestamp all fail with the line number. A fixture typo can't silently become a default.
- **Settings default to GitHub's.** A new organisation has base permission `read`, members can create repositories, and members can't change visibility (believed). `OrgCreated` carries no settings; `OrgSettingChanged` changes them.
- **One cause, one event type** (`membership_publicised` and `membership_concealed`, `repo_archived` and `repo_unarchived`), except where domain.md names one cause (`repo_visibility_changed`).
- **Bots get a coarse permission.** An App's bot on a repository in its installation has write if any installation permission is write or admin, else read. That is enough to ask "can this actor see the repository" and nothing finer; the PR domain refines it when it needs per-resource permissions ([backlog](../tasks/backlog/app-bot-permissions.md)).
- **Seeding is direct.** Invitations are accepted and collaborators granted in one event each, with no pending state for collaborators ([backlog](../tasks/backlog/collaborator-invitations.md)).

## Adding an event type

1. In the domain's package, a struct with `json` tags in `snake_case` and an `EventType()` method.
2. `check(d, ev)` returns an error wrapping `ErrInvalid`, `ErrReference`, `ErrExists` or `ErrNotAllowed`, and changes nothing. `apply(d, ev)` records the effect in the index.
3. List it in the domain's `Payloads`. The story test in `orgdomain` fails if a listed type has no event in it.

A new domain is a new package that implements `eventlog.Domain` and is passed to `eventlog.New`. Event types must be unique across domains.

## Identifiers

`internal/ids`: the database ID of the entity an event creates is the event's sequence number, so ordering by ID is creation order. Node IDs are derived from a kind and a database ID, never stored: the kind, `_`, then URL-safe unpadded base64 of the MessagePack array `[0, id]`. Checked against the test org on 2026-11-29: `O_kgDOFZhgGw` for organisation 362307611, `U_kgDOFZiGQg` for user 362317378, `R_kgDOV_KiMQ` for repository 1475519025. The `BOT` and `A` prefixes are still believed.

A bot and its App both take the sequence of the `app_registered` event: they are different types, so their node IDs differ.

## JSONL

One event per line, keys in this order:

```json
{
  "seq": 1,
  "at": "2026-01-01T00:00:00Z",
  "actor": "alice",
  "type": "user_created",
  "payload": { "login": "alice" }
}
```

`Save` is deterministic: the same log gives the same bytes. Optional payload fields (a pointer, or `omitempty`) are left out when unset; a pointer means "this field changes".

## Not yet in the log

Causes from [domain.md](domain.md) left out of card 005:

- **Commits pushed** (sets `pushed_at`, ends `isEmpty`). It needs commit content, which belongs with the pull request and git cards. `RepoCreated.AutoInit` stands in for the initial commit.
- **Deleted, renamed and transferred repositories.** Not in v1 per domain.md.
- **Billing managers**, `internal` visibility, teams, and installations on user accounts. All out of v1.

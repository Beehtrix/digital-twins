# Base world

> The curated world the twin starts from: who is who, which token is which viewer, and the story builder that tells it (card 009).

`acme` is a small organisation with a handful of people and three repositories, shaped like the [test org](test-org.md) so that recordings and the twin cover the same kinds of viewer, with the twin's own names. It is told with the story builder in Go ([`internal/world`](../internal/world/base.go)), committed as a JSONL seed ([`internal/world/base.jsonl`](../internal/world/base.jsonl)) and loaded like any seed:

    go run ./cmd/github-twin -seed-file internal/world/base.jsonl

The seed is generated, never edited by hand. `mise run gen` regenerates it (it runs `go generate ./internal/world/...`), and `TestBaseSeedIsCurrent` fails when it is stale. The default clock starts at the seed's last event, so all of it is visible. Card 017 adds pull requests to it, and card 015 layers boundary stories on top.

## Who is who

| Login | Viewer kind | In `acme` | Test org stand-in |
| --- | --- | --- | --- |
| `owen` | Owner | Owner | `ghtwin-admin` |
| `alice` | Member, public membership | Member; write on `acme/api` and `acme/ops` (direct grants), and on `frank/notes` | `ghtwin-alpha` |
| `bob` | Member, private membership | Member; write on `acme/api` and `acme/ops` | `ghtwin-bravo` |
| `dana` | Member with the base permission only | Member; no direct grants | none yet (the test org plans to downgrade `alpha` temporarily) |
| `carol` | Pending invitee | Invited, never accepted | `ghtwin-charlie` while its invitation is pending |
| `dave` | Outside collaborator | Not a member; write on `acme/billing` | planned: `charlie` or a temporarily removed `bravo` |
| `erin` | Non-member | Nothing | the authenticated non-member (`charlie`), as `ghtwin-outsider` was never created |
| `frank` | User account that owns repositories | Nothing | none |
| `acme-reader[bot]` | App installation | Installed on all repositories, read on contents, issues, members, metadata and pull requests | `ghtwin-app-reader` |
| anonymous | No credential | n/a | n/a |

## Organisation and repositories

`acme` is a Free plan org (the plan numbers are believed), with the base permission `read`, two-factor authentication required, and members unable to create repositories, as in the test org. `owen` created it, then the members joined, and `carol` was invited.

| Repository | Visibility | Permissions | Test org stand-in |
| --- | --- | --- | --- |
| `acme/api` | public | `alice` and `bob` write (direct grants), everyone else read | `sandbox-a` (PR scenarios) |
| `acme/ops` | private | `alice` and `bob` write, other members read through the base permission; hidden from everyone else | `private-sandbox` (404 and 403 checks) |
| `acme/billing` | private | members read through the base permission, `dave` write as an outside collaborator | `private-collab` |
| `frank/dotfiles` | public | `frank` admin, read for the rest | none |
| `frank/notes` | private | `frank` admin, `alice` write; hidden from everyone else | none |

All have an initial commit on `main`. There is no second public repository (`sandbox-b`) yet; a card that needs one adds it. What each viewer sees of each repository is `TestEachViewerSeesWhatItsKindShould`.

## Tokens

Every viewer has a bearer token, issued by a `token_issued` event at the end of the seed. They are obviously fake (`fake-token-<login>`), so they can sit in docs and scripts, and nothing else accepts them:

| Viewer | Token |
| --- | --- |
| `owen`, `alice`, `bob`, `dana`, `carol`, `dave`, `erin`, `frank` | `fake-token-<login>`, for example `fake-token-alice` |
| `acme-reader[bot]` | `fake-token-acme-reader-installation` |
| anonymous | none: send no `Authorization` header |

`world.Viewers()` lists them with their kinds, and `world.Token(login)` builds one, so tests don't spell them out:

    curl -H "Authorization: Bearer fake-token-erin" http://127.0.0.1:8080/orgs/acme

Dates are fixed, all in 2025 and in the order things happen: `frank` joins in January, `acme` is created on 2025-04-07, the repositories on 04-08, the App on 04-14 and the tokens on 04-15.

## The story builder

[`internal/story`](../internal/story/doc.go) is the fluent builder. It has no rules of its own: every step appends an event to a real `eventlog.Log` with the organisation domain's validation, the same as the seed loader and the control plane, so a story GitHub would refuse fails, wrapping the log's own sentinel (`errors.Is(err, eventlog.ErrReference)`). The examples in its tests are the documentation:

```go
w := story.New(t0)
w.User("alice")
acme := w.Org("acme", "alice")
acme.Member("bob").Public()
acme.Repo("api").Private().Collaborator("bob", orgdomain.Write)
seed, err := w.JSONL()
```

- **The first failure is kept** and every later step does nothing, so one mistake isn't buried under the errors it causes. `Err`, `Events`, `Log`, `Save` and `JSONL` report it; `Check(t)` fails a test at once.
- **A creation waits for its modifiers.** `User`, `Org`, `Repo` and `App` return handles that hold their event back, so `Repo("api").Private().AutoInit()` creates one private repository, not a public one that is then changed. The event is emitted at the next step or when the story is read out, so events stay in the order the code is written. A creation modifier after that fails the story.
- **Time is a cursor.** It starts at the time given to `New`, advances one second per event (`Step(0)` for same-second ties), and `At` and `Wait` move it. The log refuses a backwards move. There is no clock, so a story dated in the future is recorded: scheduling happens when a seed is loaded under a clock.
- **Actors default to the right person**: a user as themselves, an organisation's steps as its owner (`By` changes it), an App's token as the harness. `Do(actor, payload)` appends any event as any actor, which is how causes without a method of their own are written.

The pull request domain (card 017) adds handles the same way (`PR(42).By("alice").At(t0).Review(...)`) and its domain to `story.DefaultDomains`, which must match the twin's own list in `internal/twin` ([backlog](../tasks/backlog/shared-domain-list.md)).

## Decisions

- **The builder validates through the log, not a copy of its rules**, and builds with no clock, so it needs no schedule or release step.
- **Three repositories, five with frank's.** The test org's four repositories become `api`, `ops` and `billing` (public, private, and private with an outside collaborator); a second public repository can be added when a card needs it.
- **The seed lives in `internal/world`** and is embedded (`world.BaseJSONL`), so tests in other packages can load it without finding a path. The file is for humans and the binary.
- **Names are the twin's own, not `ghtwin-*`**: recordings normalise logins anyway, and a world you can talk about ("alice's PR in acme/api") is the goal. The mapping is in the tables above.

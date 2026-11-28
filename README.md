# digital-twins

> Digital twins of the services dev-tooling pipelines read, starting with GitHub: deterministic, high-fidelity behavioural clones for testing.

Experimental. Start with [AGENTS.md](AGENTS.md) for the goal and architecture rules, and the [initial brief](docs/initial-brief.md) for the original intent.

## Layout

| Path     | What                                               |
| -------- | -------------------------------------------------- |
| `docs/`  | Design notes; `initial-brief.md`                   |
| `tasks/` | Task cards; see [tasks/README.md](tasks/README.md) |

## Developing

[mise](https://mise.jdx.dev) installs the tools (`mise install`). Not set up yet: card 002 adds these tasks to `mise.toml`.

    mise run check    # report-only
    mise run verify   # may auto-fix

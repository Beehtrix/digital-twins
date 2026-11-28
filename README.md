# digital-twins

> Digital twins of the services dev-tooling pipelines read, starting with GitHub: deterministic, high-fidelity behavioural clones for testing.

Experimental. Start with [AGENTS.md](AGENTS.md) for the goal and architecture rules, and the [initial brief](docs/initial-brief.md) for the original intent.

## Layout

| Path     | What                                          |
| -------- | --------------------------------------------- |
| `docs/`  | Design notes; `initial-brief.md`              |
| `tasks/` | Task cards; see [tasks/README.md](tasks/README.md) |

## Developing

Not set up yet: card 002 adds `devbox.json` with these scripts.

    devbox run check    # report-only
    devbox run verify   # may auto-fix

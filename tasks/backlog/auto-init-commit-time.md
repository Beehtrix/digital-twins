# Commit time of auto_init repositories

On GitHub, a repository created with `auto_init` gets its README commit about 2 s after `created_at`, and its `updated_at` and `pushed_at` are that commit's (captured, `ghtwin-lab` repositories, 2026-11-29). The twin's `RepoCreated` with `AutoInit` makes the commit in the same tick, so `pushed_at` and `updated_at` equal `created_at`. The [fidelity replay](../../docs/fidelity.md) declares it ("auto_init's commit lands 2 s after the repository on GitHub").

Fix: either the story writes the initial commit as its own event at `created_at + 2s` (a cause GitHub really has: its own push), or `AutoInit` takes the commit's time. The first keeps events as causes.

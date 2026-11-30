# 022: Git clone serving

Depends on: 008, 017

## Goal

A consumer can `git clone` and `git fetch` any repository it can see from the twin, with real git over smart HTTP, and the clone agrees with both APIs on every SHA and date.

## Context

See "Git" in [AGENTS.md](../../AGENTS.md): don't emulate git, write real repositories and serve them with real git (`git http-backend`). Card 017 already holds every commit in the projection with real SHAs (`internal/gitmodel`, checked against the git binary; [pull request events](../../docs/pull-request-events.md#git)), so this card writes those objects to disk and serves them. The server ([docs/server.md](../../docs/server.md)) serialises the twin with one lock; the [URL rule](../../internal/github/urls/urls.go) says clones arrive with this card.

Observed 2026-11-30 against `github.com` with `curl`, anonymous and read-only: a public repository's `info/refs` (v0 and v2 advertisements, `.git` optional, owner and name case-insensitive), the 401 for a repository that doesn't exist, the 401 for a bad token, the 403 for dumb HTTP, and the refs a repository advertises (`refs/heads/*`, `refs/pull/N/head` for every pull request, `refs/pull/N/merge` for some).

## Plan

1. **Objects.** `gitmodel` yields each commit's objects (blobs, nested trees, the commit) as git's bytes, from the code that hashes them, so a written object's SHA is the one the APIs report.
2. **Bare repositories** (`internal/gitrepo`): write a snapshot of one repository (commits, refs, `HEAD`) into a bare repository: loose zlib objects, only the missing ones, commit last so a present commit means a complete one; refs rewritten whole into `packed-refs` (so moved and deleted branches follow); config that matches GitHub's advertised capabilities where git can (`filter`, `allow-tip-sha1-in-want`, `allow-reachable-sha1-in-want`), and `pack.threads = 1`. Directory per repository ID, so it doesn't depend on names. No go-git: `gitmodel` already is git's object format, checked against git, and a second implementation would be a second model to keep in step (decision note in docs).
3. **Snapshot from the projection** (`prproj`): a viewer-checked read of a repository's commits, branches and `refs/pull/N/head` (open: the head's tip; closed or merged: the frozen head), so what is cloned is exactly what is visible at the clock's now.
4. **Serving** (`internal/github/gitserve`): `/{owner}/{repo}[.git]/info/refs?service=git-upload-pack` and `POST .../git-upload-pack`, through `git http-backend` (`net/http/cgi`). Credentials as git sends them (Basic, the token as password). Inside the twin's lock: resolve the viewer, find the repository, write the snapshot, run the backend into a buffer; the body is read before the lock. Answers GitHub gives: the observed 401s and dumb-HTTP 403, and "Repository not found" 404 for a token that can't see the repository (believed). Pushes (`git-receive-pack`) answer "not implemented": v1 is read-only.
5. **Wiring**: `server.WithGitDir`, a `-git-dir` flag (default a temporary directory removed on exit). Response bodies keep GitHub's `clone_url`; a consumer points git at the twin with `url.<twin>.insteadOf https://github.com/`.
6. **Tests** with the git binary (skipped without it): clone every base world repository and compare branches, `refs/pull/N/head` and every pull request's commits (SHA, parents, author and committer dates, message) with REST and GraphQL; protocol v0 and v2, shallow and partial clones; anonymous, bad token, invisible repository, push and dumb HTTP; a future push appearing when the clock reaches it, a force push and a deleted head branch; `git fsck --strict`; two twins from one seed write identical repositories.
7. **Docs**: `docs/git.md`, linked from AGENTS.md; server.md's flag and layout.

## In scope

- Everything in the plan.

## Out of scope

- Pushes and the `post-receive` hook that turns them into events (backlog: `writes-and-webhooks`).
- `refs/pull/N/merge` (backlog: `test-merge-commits`), tags (no event makes one yet), SSH.
- Git clone faults (failing or cut-off clones) through `/_twin/faults` (new backlog idea).
- The repository contents API (backlog: `repository-contents-api`).

## Done when

- [ ] A clone of every base world repository agrees with REST and GraphQL on SHAs, parents and dates.
- [ ] Each git answer cites an observation or is marked believed.
- [ ] `mise run check` passes.

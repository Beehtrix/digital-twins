# Diffs

> How `gitmodel` computes a pull request's changed files the way GitHub shows them: git's default diff with one extra line of inter-hunk context, git's function headings, git's rename detection and binary rule, and the patch GitHub leaves out. All of it is checked against the git binary, and the settings were observed on GitHub (card 024).

Recorded in the `diffs` and `diff-lines` captures and replayed by the [fidelity replay](fidelity.md), so these rules are known, not believed: every patch GitHub showed there is the twin's, byte for byte.

A changed file's counts, patch and status feed REST's `pulls/list-files`, GraphQL's `files`, the PR's `additions`, `deletions` and `changedFiles`, a review comment's `diff_hunk`, and where a thread's line moves after a push. They are all derived from the commits a push carries ([pull request events](pull-request-events.md)), so they have to be git's answers, not just plausible ones.

## What GitHub runs

GitHub's patch for a file equals `git diff -U3 --inter-hunk-context=1` with git's default (Myers) algorithm, from the first `@@` line, with no trailing newline. This was observed on 2026-12-01 by comparing the `patch` of every file of 260 merged cli/cli pull requests with git's output on a clone, read-only:

| Setting | Files that match GitHub's patch, of 1759 |
| --- | --- |
| `-U3 --inter-hunk-context=1`, Myers (what the twin does) | 1751 |
| Git's default inter-hunk context (0) | about 112 fewer |
| `--minimal` | 14 fewer |

The other 8 had the text `\u0000`, `\u0008`, `\u001b` or `\u001f` where GitHub showed caret notation (`\^@`, `\^H`, `\^[`, `\^_`). The `diffs` capture wrote those same escapes as text, and real ESC and SOH bytes, and GitHub's patch came back exactly as written. So whatever the cli/cli files hold, it isn't that, and the twin does nothing special.

`internal/gitmodel/xdiff.go` is an independent Go implementation of the behaviour of git's xdiff (`xdl_do_diff` with the default flags): trimming of the common start and end, discarding lines with no match (and runs of lines with too many matches), the Myers split with its heuristics and cost limit, and the slide of each change group with git's indent heuristic. It is written from git's documented behaviour and checked against the git binary, not copied from git's source. This matters for the open-source release: git is GPLv2 and xdiff is LGPL, so the twin carries no git code.

## Headings

Git prints the enclosing "function" after each hunk's `@@ … @@`. With no `.gitattributes`, the rule is git's default (`def_ff`): the nearest line before the hunk that starts with an ASCII letter, `_` or `$`, cut to 80 bytes and with trailing whitespace trimmed. If none is found back to where the previous hunk's search began, the hunk repeats the previous heading. GitHub's headings matched git's on every file above, including Go (`func …`, `loop:`, `require (`), YAML and Markdown. So a review comment's `diff_hunk` also carries its heading.

## Renames

A file removed and a similar file added is one `renamed` file at its new path, with `previous_filename` on REST (sent last, after `patch`) and `RENAMED` on GraphQL. It counts once in `changedFiles` (observed on github/docs pull request 47007). An unchanged rename has 0 changes and no `patch`.

`rename.go` finds renames as `git diff` does by default (`diff.renames`):

1. **Exact renames**: identical content, preferring a source with the destination's basename.
2. **Basename matches**: a basename that is unique among the remaining sources and the remaining destinations pairs at 75% similarity.
3. **The rest**: each destination keeps its 4 best sources, all the pairs sorted best first (same basename wins ties), and each pair is taken while both ends are free and it is at least 50% similar. Past 1000² pairs only exact renames are found, as git's `diff.renameLimit`.

Similarity is git's estimate: the content is cut into spans at each newline or every 64 bytes, a CR before an LF is skipped in text, and the score is the bytes of the destination found in the source as a share of the larger file. Copies aren't detected (`git diff` doesn't look for them by default), and a modified file is never a rename source.

## Binary files and large patches

- **Binary**: a NUL byte in the first 8000 bytes of either side, as git decides with no `.gitattributes`. The file counts 0 additions and 0 deletions and has no `patch` (observed on github/docs: PNGs added and modified).
- **Too large**: GitHub shows a patch only under two caps: **fewer than 3000 changes** (additions plus deletions) and **fewer than 102,400 bytes** (100 KiB). Past either, the file keeps its counts and has no patch. Both were recorded at the edge: 2999 changes and 102,399 bytes shown, 3000 changes (added or rewritten) and 102,400 bytes not. On cli/cli, too, a 3133-line file and patches from 105,175 bytes had none.
- **Empty**: an empty added file has no `patch` (observed).
- **Content**: a seed carries file content as text (`content`, which must be UTF-8 so JSON keeps the exact bytes) or as base64 (`content_base64`, for any bytes). The story builder's `Binary` picks the right one.

## The oracle

`internal/gitmodel/gitoracle_test.go` checks the twin against the git binary:

- `TestRandomPatchesMatchGit` and `TestLargePatchesMatchGit` compare patches, headings included, on random files, files with many repeated lines, and 3000-line files with runs reversed and moved. Each part of the algorithm was mutated in turn to check that some case fails. The exception is the Myers long-snake shortcut, which needs files of more than 32,768 lines.
- `TestLineCountsMatchGit` compares `git diff --no-index --numstat -z` on 400 random tree pairs, covering renames (edited up to 50% and past it, competing identical sources, shared basenames, long lines, CRLF) and binary files. Mutating the thresholds, the basename preferences, the span length or the CR rule fails it.

## Not modelled

- Copies, `.gitattributes` (diff drivers, `binary`, custom headings) and `diff.renameLimit` settings: GitHub's repositories may set these, and the twin uses git's defaults.
- `pull_git` recomputes every open pull request's files on every pull request event. That's fine at test scale ([backlog](../tasks/backlog/pull-git-recompute.md)).

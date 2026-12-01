# Recompute pull request files incrementally

`pull_git` recomputes every open pull request's commits and changed files (a full diff of each, with rename detection) on every pull request event. That is fine at the base world's scale. If worlds grow (a seeded random generator for volume), recompute only the pull requests whose repository's branches moved in the tick, or cache diffs by the pair of commits.

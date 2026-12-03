# Agreement mutation check

The agreement tests (card 012) fail on a difference nobody declared, but nothing proves they would catch a bug in the twin. Idea: a test that perturbs one rendering at a time (a timestamp format, a node ID, a permission, a page boundary) behind a test-only hook, and asserts the agreement run fails for each, so a column that silently stopped comparing is noticed. Also: `GET /users/{u}/orgs` and `user(login).organizations` once REST serves it, and entities for pull requests (cards 018 and 019).

Card 055 made one by hand: REST's repository `archived` always `false` (in `rep_repo.go`). Only the "a repository is archived" step shows it, and `mise run check` (the `-short` sample) failed on three entities (repository, organization repositories, installation repositories). An automated version would make such a check part of the suite, and would show how often the sample misses a change-only bug.

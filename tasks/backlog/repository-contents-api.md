# Repository contents API

Commits on refs and tarballs (`GET /repos/{o}/{r}/commits/{ref}`, `/tarball/{ref}`), which a docs indexer would use. Depends on git repos existing.

Also the Git Data API reads (`git/get-ref`, `git/get-commit`, `git/get-tree`, `git/get-blob`): the diff captures read a ref and a commit while building theirs, declared in the fidelity replay as "the Git Data API is not implemented".

An empty repository's answers to these, captured 2026-12-02 (`new-repos`, card 033): `branches` `[]`, `commits` 409 "Git Repository is empty.", `contents/` 404 "This repository is empty." with a `https://docs.github.com/v3/repos/contents/#get-contents` documentation URL, and `readme` 404 "Not Found". The twin routes `contents/` (the root) to `repos/get-content` since card 033, and implements none of them yet.

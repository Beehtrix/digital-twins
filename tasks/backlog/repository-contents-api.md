# Repository contents API

Commits on refs and tarballs (`GET /repos/{o}/{r}/commits/{ref}`, `/tarball/{ref}`), which a docs indexer would use. Depends on git repos existing.

Also the Git Data API reads (`git/get-ref`, `git/get-commit`, `git/get-tree`, `git/get-blob`): the diff captures read a ref and a commit while building theirs, declared in the fidelity replay as "the Git Data API is not implemented".

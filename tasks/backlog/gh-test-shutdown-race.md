# The gh test's shutdown race

`cmd/github-twin`'s `TestGhCLI` failed twice in about 25 loaded runs of `go test ./...` during card 059 (load 15 to 25, with the agreement suite's nine processes alongside):

    gh_test.go:572: the twin: shut down: context deadline exceeded

`run` (`cmd/github-twin/main.go`) gives `http.Server.Shutdown` 5 s. `Shutdown` treats a connection in `StateNew` as idle only once it is 5 s old, so a connection a gh process opened but hadn't sent a request on yet (or one still being served when a slow, loaded gh exits) can hold `Shutdown` up to the whole deadline. Under load, that is reached.

Options: close the listener and the connections the test's viewers opened before stopping (the test's side), a longer deadline or `srv.Close` after it (the binary's side: a twin that won't stop in 5 s is still a stopped twin for an interactive user), or both. Reproduce it with `for i in $(seq 10); do TWIN_GH_REQUIRED=1 go test -count=1 -short ./... || break; done` on a busy machine.

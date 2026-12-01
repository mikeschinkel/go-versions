# Plan: release go-versions v0.1.0

go-versions has never been tagged, and it requires go-dt by a pseudo-version. go-binaries (E-2633) must require go-versions by a tagged release. This waits for go-dt's v0.8.0 release.

- In go-versions' root `go.mod` and `test/go.mod`, replace the go-dt pseudo-version with `v0.8.0`, then run `go mod tidy` in both. Run `just ensure-valid` with `GOWORK=off`, commit, and land it on main, then push.
- Release v0.1.0 by running go-versions' Release workflow with `gh workflow run` (version `v0.1.0`). Don't create the tag by hand.
- Watch the workflow until it finishes, and confirm that the `v0.1.0` tag and GitHub release exist and that `go list -m github.com/mikeschinkel/go-versions@v0.1.0` resolves through the module proxy.

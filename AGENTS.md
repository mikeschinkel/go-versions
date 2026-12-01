# Repository Guidelines

## Project Structure
- The root module `github.com/mikeschinkel/go-versions` is one package, `versions`: scheme-aware versions and version constraints built on go-dt's `dt.Version`.
- Each scheme lives in its own file (`git.go`, `semver.go`, `pep440.go`), as does each prefixed constraint syntax (`pep440_specifiers.go`, `npm.go`). The default constraint grammar is `default_grammar.go`.
- `test/` is a separate module holding every test (Endless decision ED-1650). There are no `*_test.go` files beside the package code.
- `doterr.go` is a synced copy of go-doterr's file, never a module dependency. Update it with `make sync DIR=<path>` from a go-doterr checkout, and don't edit it here.

## Build, Test, and Development Commands
- `just work`: writes the uncommitted `go.work` over every module. CI runs with `GOWORK=off`.
- `just test`: builds the package, then runs the `test/` module with `-race` and coverage.
- `just lint`: runs golangci-lint v2.15.0 in every module.
- `just fmt` / `just vet` / `just tidy`: gofmt, go vet, and go mod tidy in every module.
- `just ci`: runs fmt, vet, lint and test.

## Coding Style
- Go 1.27. The root module requires go-dt by a published version and carries no `replace`.
- The code uses ClearPath style: one `end:` label, `goto end` instead of early returns, named results, no `else`, and no compound `if` statements.
- Errors use doterr: sentinels live in `errors.go`, and errors are built with `NewErr` and `WithErr`.
- Each scheme owns its ordering, which its type's doc comment documents. There is no ordering shared across schemes, and comparing across schemes is an error.
- The item being parsed comes first in every parse function, preceded only by a `context.Context`.

## Testing Guidelines
- Table-driven tests in `test/`. Each scheme's ordering is tested against its own specification's vectors.
- Tests don't use the ClearPath `goto end` style.

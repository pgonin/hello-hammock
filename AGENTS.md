# AGENTS.md

## Setup

- Requires Go 1.25+ (see `go.mod`). No other dependencies; the module has no external requires.
- Build: `go build ./...`

## Test & lint

- `make test` (i.e. `go test ./...`) — the whole testsuite, runs in seconds, fully hermetic. Run it after any change and after dependency changes.
- `make lint` (i.e. `go vet ./...`) — static checks.

## Conventions

- Write commits in the Conventional Commits format (e.g. `feat: add X`, `fix(app): correct Y`).
- Release notes, tags and releases are machine-generated from Conventional Commits and PR titles — never hand-write them; publish the generated draft release to cut a release.
- Keep the README's what-is paragraph first; do not add marketing or badges.

# Contributing

## Run the tests

- `make test` (i.e. `go test ./...`) — the full testsuite, hermetic and fast. Run it after every change and after any dependency change.

## Lint

- `make lint` (i.e. `go vet ./...`) — static checks. Run it before opening a pull request.

## Write tests

- Go tests live next to the code they test (`<pkg>/<name>_test.go`), using the standard library's `testing` package. Add a test for any new behavior.

## Commit conventions

- Write commits in the Conventional Commits format (e.g. `feat: add X`, `fix(app): correct Y`), and write the pull request title the same way — release notes and the next version are generated from them.

## Pull requests

- Open a PR against the default branch; the pull request template asks for a description, the issue it fixes (`fixes #`), notes for the reviewer, and a checklist.
- CI must pass before merge. Write the PR title for users to read, since it becomes a release-note entry.

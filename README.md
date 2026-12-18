# hello-hammock

A small Go module that greets the world: `app.Message()` returns `"Hello, Hammock!"` via the `libs/greeter` package. It exists as a minimal, well-maintained example project.

## Build and test

Requires Go 1.25+.

```sh
go build ./...
go test ./...
```

Or via the Makefile:

```sh
make test   # go test ./...
make lint   # go vet ./...
```

## License

Apache License 2.0 — see [LICENSE](LICENSE).

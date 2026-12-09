# Contributing

Thanks for helping improve cheat-terminal.

## Development

- Go version: see `go.mod`.
- Vet: `go vet ./...`
- Test: `go test ./...`
- Build: `go build -o cheat-terminal .`

The binary must stay static and offline: no CGO, no network, one database file. Seed updates must never overwrite a user's own entries.

Keep `README.md` (English) and `README_fa.md` (Persian) in sync, including the language-switch link at the top and the `## Me` block at the end.

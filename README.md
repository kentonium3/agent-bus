# Agent Bus

Agent Bus is a local-first message bus and control suite for coordinating AI coding agents across machines, written in Go. It is in early development. See [the design docs](docs/design/).

```sh
go build ./cmd/agent-bus
go test ./...
```

Keep machine names, personal paths, network addresses, account identifiers, and credentials out of committed files. Run `go run ./cmd/hygiene` before committing and pass paths explicitly to scan new files that Git does not yet track. To add private patterns, point `AGENT_BUS_HYGIENE_PATTERNS_FILE` at a file kept outside the repository.
The root `.hygiene-allow` file exempts specific path globs and detectors, and `--identities FILE` or `AGENT_BUS_HYGIENE_IDENTITIES_FILE` enables Spec Kitty node ID checks against a private `hostname:username` list kept outside the repository.

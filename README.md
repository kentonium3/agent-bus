# Agent Bus

Agent Bus is a local-first message bus and control suite for coordinating AI coding agents across machines, written in Go. It is in early development. See [the design docs](docs/design/).

```sh
go build ./cmd/agent-bus
go test ./...
```

The public-repo hygiene gate blocks secrets, tokens, credential and token paths, tailnet names, and IP addresses outside the scanner's allowed ranges. Run `go run ./cmd/hygiene` before pushing. CI also checks commit messages and added lines with `--range`. Keep documentation and examples generic. To check extra blocking patterns, point `AGENT_BUS_HYGIENE_PATTERNS_FILE` at a private file outside the repository.
credential_path flags a rooted location of a credential file; names and relative examples are fine.

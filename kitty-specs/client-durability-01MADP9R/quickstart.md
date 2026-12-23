# Quickstart: checking the mission

```sh
go test ./internal/cli/ ./internal/contract/ ./internal/platform/
go test ./...
```

- The flush tests run on Linux and macOS. The open-file tests run only on Windows, so check them in the Windows CI job.
- Protected folders, by hand, with a test profile (never a live one): run `agent-bus identity issue --max-registrations 1 --expires-in-seconds 60 --secret-out "$XDG_CONFIG_HOME/agent-bus/bearers.json"`. It is refused, names the reason and an allowed place, and leaves the file unchanged.

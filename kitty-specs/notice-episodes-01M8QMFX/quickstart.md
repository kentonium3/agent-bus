# Quickstart

```bash
export GOTOOLCHAIN=go1.27.4
gofmt -l .
go vet ./... && go test ./... -count=1
```
The vectorgate on both packages runs with --secondary-bin <format-2 binary>.

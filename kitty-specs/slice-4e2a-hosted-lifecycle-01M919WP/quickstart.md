# Quickstart: Slice 4e.2a1 (offline)

Everything runs offline against the T3 double. No live T3 and no provider calls (NFR-003).

```bash
export GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOVCS='*:off'
gofmt -l ./cmd ./internal                      # must print nothing
go test ./internal/hostedtransport/... ./internal/membership/... ./internal/cli/...
go test -tags hostedintegration ./internal/hostedtransport/...
go test ./internal/contracttest/... ./internal/buildgate/...   # freeze rows, size and isolation gates
# The vector gate and TestHostedProviderSequence run only through the provisioned CI invocation
# (.github/workflows/ci.yml, the hostedintegration steps), which builds the product and candidate
# binaries first. Its expected pass count (78 today) and its ID list rise by exactly the a1 vectors,
# in the same commit that adds them.
```

What to check:
- Each a1 vector passes for both providers, and each refusal row is paired with its success row on the same fixture.
- The canary scans report 0 hits, and every planted positive control is detected.
- The existing closed-admission vectors pass byte-unchanged, and shipped builds still refuse hosted launch.
- When a freeze row or pin changes, run the gate's own update path (`TestFreezeRows -update-freeze-rows`) and commit the pin.

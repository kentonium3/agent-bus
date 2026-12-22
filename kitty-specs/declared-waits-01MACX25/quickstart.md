# Quickstart: Declared waits

A worker waits on CI inside its own request:

```sh
agent-bus wait declare --conversation <C> --request <REQ> --on external --ref ci:<run-id> \
  --reason "PR checks" --deadline +2h --json
# … CI finishes; anyone in the project reports it:
agent-bus event report --conversation <C> --ref ci:<run-id> --json   # → met: [wt-…]
```

A lead waits on the operator's decision for a commitment:

```sh
agent-bus wait declare --conversation <C> --commitment <cm-id> --on operator --ref decision:<label> \
  --reason "ruling on <question>" --deadline +72h --json
agent-bus wait list --conversation <C> --kind operator --json   # the operator's queue
```

Before a long sub-agent gate run (the 2026-12-21 lesson):

```sh
agent-bus wait declare --conversation <C> --request <REQ> --on external --ref run:<gate>-<id> \
  --reason "vector gate via sub-agent" --deadline +90m --json
# when the run returns:
agent-bus event report --conversation <C> --ref run:<gate>-<id> --json
```

Renewal: `wait renew --wait wt-… --deadline +24h`, once. After that the refusal names the operator.

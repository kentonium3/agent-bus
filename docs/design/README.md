# Control suite design

This is the design package for the agent bus control suite.
It holds the target design and contracts; [the documents one level up](../architecture.md) describe what is built.

| Artifact | Contents |
| --- | --- |
| [research-brief.md](research-brief.md) | Established practices, design options, and recommendations |
| [contract-standard.md](contract-standard.md) | Conventions for interfaces, outcomes, and refusal codes |
| [target-design.md](target-design.md) | System boundaries, components, state ownership, interfaces, and amendment proposals |
| [state-machines.md](state-machines.md) | Transitions for sessions, seats, messages, obligations, deliveries, and joining |
| [data-model.md](data-model.md) | Record schemas, storage design, migration, cutover and rollback rules |
| [slice-plan.md](slice-plan.md) | Delivery sequence, dependencies, and acceptance criteria |
| [slice-1-contracts/](slice-1-contracts/README.md) | The first slice's surfaces, schemas, vectors, and contract tests |
| [slice-1-contracts/surfaces.md](slice-1-contracts/surfaces.md) | Every slice-1 command and route, with its rules |
| [slice-1-contracts/contract-tests.md](slice-1-contracts/contract-tests.md) | The contract tests derived from the vectors |
| `slice-1-contracts/catalogue.json` | The refusal-code catalogue in machine-readable form |
| `slice-1-contracts/schemas/` | Versioned JSON Schemas for envelopes, requests, responses, store records and local files |
| `slice-1-contracts/vectors/` | Inputs, expected outcomes, and refusal cases for the first slice |

The research brief and contract standard provide context for the target design.
Read the state machines and data model alongside it for lifecycle rules and
persistence guarantees. The slice plan applies those contracts to the first
end-to-end slice, with schemas and vectors for deriving black-box tests.

Relative links in this package resolve within the exported tree. Nothing in
this package is adopted until the design is approved.

Use `$XDG_CONFIG_HOME/...` or `<home>/...` when showing personal paths.

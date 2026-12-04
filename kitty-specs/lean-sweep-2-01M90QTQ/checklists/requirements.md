# Specification Quality Checklist: Lean cleanup after slices 4c, 4d, and 4f.1

**Purpose**: Validate specification completeness and quality before planning  
**Created**: 2026-12-04  
**Mission**: [spec.md](../spec.md)

## Content Quality

- [ ] No implementation details (languages, frameworks, APIs). The cleanup is scoped by named Go sources, existing seams, and verification targets.
- [x] The intent and four stories describe the maintainer's goals and why each group matters.
- [x] All mandatory sections are complete and the scaffold's section order is preserved.

## Requirement Completeness

- [x] All placeholders and template comments are resolved.
- [x] Functional requirements, non-functional requirements, and constraints are separate.
- [x] Requirement and success-criterion IDs are unique and follow the scaffold grammar.
- [x] Every requirement row has a populated Status.
- [x] Every FR row carries trailing Delivery and No-op passable? cells. Every SC carries the matching annotation.
- [x] Every group has acceptance scenarios, and the requirements address errors, role visibility, frozen surfaces, and build tags where relevant.
- [x] Every FR names affected sources and test pins. The handover effect key has one literal byte vector for both production paths.
- [x] The measurable outcomes require removal and single-source evidence, exercised tests, and final size measurements. A green baseline alone cannot satisfy them.
- [x] Scope and numbered exclusions match the lead ruling. The four conditional findings have explicit conditions and require a recorded disposition.
- [x] Review roles match the 06:42 UTC ruling, including reviewer qualification, fallback, parking, and model attribution.
- [x] Measurement rules distinguish production from test support and use the floor-based cap formula.
- [ ] Success criteria are technology-agnostic. They depend on Go compilation, named tests, vectorgates, and the repository size gate.

## Mission Readiness

- [x] The four approved groups have independent verification paths and require behaviour pins before refactoring.
- [x] The assumptions capture the independent launcher budget and the need to surface any measured conflict with the approved scope.
- [ ] The implementation demonstrates net-negative production growth in every affected size-gate component. Measurements, particularly launcher feasibility, are pending.
- [ ] Final cap calculations, frozen-surface comparisons, tests, CI, and vectorgates are verified. These require delivery evidence.

## Notes

- Checked items describe the specification. The checklist records the requirements and verification criteria for delivery.

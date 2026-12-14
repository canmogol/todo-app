# Tasks NNN — <Title>

Spec: `spec.md` · Plan: `plan.md` · Created: <YYYY-MM-DD>

Format: `- [ ] T### [P] description (AC-xx)`. `[P]` = can run in parallel with other `[P]` tasks in the same group.
Each group leaves the project building with its tests passing. A bug fix's test comes first and fails.

## Group 1 — <Name>
- [ ] T001 <Test for AC-01, then the code that passes it> (AC-01)

## Group 2 — Docs and checks
- [ ] T002 `docs/testing/README.md` and `docs/threat-model.md` rows for what changed (AC-01)
- [ ] T003 CI green (AC-01)

## Traceability

| AC | Tasks |
| --- | --- |
| AC-01 | T001, T002, T003 |

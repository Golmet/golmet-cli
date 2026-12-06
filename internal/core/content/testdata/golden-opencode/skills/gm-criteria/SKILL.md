---
name: gm-criteria
description: >-
   ACCEPTANCE_CRITERIA.md from the RNs: each RN becomes one or more Given-When-Then criteria (Gherkin) via the EARS → Gherkin derivation table.
requires: [file, edit, write]
---


# gm-criteria — Acceptance Criteria

Generates `specs/ACCEPTANCE_CRITERIA.md` in the workspace with acceptance criteria
derived from the business rules in Given-When-Then (Gherkin) format.

## References

- RN entity (sections `## RN-NNN — <title>`): METHODOLOGY §7.2
- RN-XXX IDs: METHODOLOGY §4

## Reads (upstream)

- `<Product>/REQUIREMENTS.md` — all RNs (sections `## RN-NNN — <title>`)
- `<Product>/glossaries/` (if it exists, for terminology consistency; fallback: workspace root)

## Generates (downstream)

- `<Product>/specs/ACCEPTANCE_CRITERIA.md`

## Never edits

- `REQUIREMENTS.md`
- `golmet.index.json` (sole writer is the kit)

## Capabilities

- `file` — read REQUIREMENTS.md and write ACCEPTANCE_CRITERIA.md
- `ask` — for criteria ambiguities (no native ask: ask in chat and STOP — never guess)

## Error mode

`skip` — full tier, non-blocking.

## Algorithm

1. Read `REQUIREMENTS.md` and list all RNs (sections `## RN-NNN — <title>`).
2. For each RN, classify the EARS type (ubiquitous, event, state, optional, undesired) using the table "Derivation Rules: EARS → Gherkin".
3. Derive one or more Gherkin scenarios (Given-When-Then) per RN, covering the main flow and the variations foreseen in the RN.
4. In case of criteria ambiguity, use `ask` before writing the scenario.
5. Write `specs/ACCEPTANCE_CRITERIA.md` with the template front matter and structure — one `## RN-XXX` section per rule, with the scenarios below it.

## Commit format

```
docs: add acceptance criteria for <product>
```

## Derivation Rules: EARS → Gherkin

| EARS Type | Gherkin Translation |
|---|---|
| Ubiquitous (`The system shall...`) | Scenario: always valid. Given the system is operational, When... |
| Event (`When..., the system shall...`) | Scenario: trigger. When [event]... |
| State (`While..., the system shall...`) | Background: Given the system is in [state]... |
| Optional (`In case of..., the system shall...`) | Scenario: conditional. Given [feature] is enabled... |
| Undesired (`If..., the system shall...`) | Scenario: exception. When [undesired]... Then [response] |

## Template — ACCEPTANCE_CRITERIA.md

```yaml
---
project: <NAME>
module: acceptance
audience: [technical]
status: draft
---
```

```markdown
# Acceptance Criteria — [System Name]

> **Derived from:** REQUIREMENTS.md
> **Last updated:** DD/MM/YYYY

---

## RN-001 — [RN title]

### Scenario: [scenario name]

- Given [context]
- When [action]
- Then [expected result]

### Scenario: [variation]

- Given [context]
- And [additional condition]
- When [action]
- Then [result]

---

## RN-002 — [RN title]

...
```

## Edge Cases

- **Ubiquitous RN without a trigger** (`The system shall...`): generate a single "always valid" scenario — do not invent an event the RN does not foresee.
- **RN with multiple variations** (optional + undesired in the same rule): generate one scenario per variation, all under the same `## RN-XXX` section.
- **State RN** (`While...`): use `Background` for the precondition and separate scenarios for the resulting behavior.
- **REQUIREMENTS.md without RNs**: do not generate an empty file — report the absence and stop (`skip` mode).
- **Ambiguous term in the criterion** (e.g. "fast", "adequate"): use `ask` before writing — do not carry the ambiguity into the Gherkin. No native ask: ask in chat and STOP — never guess.

---

compatibility: multi-engine

> **Checkpoint degradation:** this skill declares no kit checkpoints — it works fully without the kit present.
## Convergence with the minimum twin (FULL)

The minimum twin `gm-criteria` published in the kit covers the essential flow. This FULL
edition preserves the INTEGRAL twin (no minimum step removed) and adds the
FULL pipeline extras (sections marked "FULL" in this document). Minimum and FULL sections coincide in this item — the minimum already consolidated the FULL content of the source.

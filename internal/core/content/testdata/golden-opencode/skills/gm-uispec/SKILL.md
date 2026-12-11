---
name: gm-uispec
description: >-
   UI_SPEC.md from the RNs: actors and screens, content per screen, navigation flow and global UI rules. Confidence propagation for legacy RNs.
requires: [file, edit, write]
---


# gm-uispec — UI Specification

Generates `<Product>/specs/UI_SPEC.md` with the interface specification
derived from the business rules and use cases.

## References

- RN entity (`## RN-NNN — <title>` sections): METHODOLOGY §7.2
- Workspace layout (`specs/` folder): METHODOLOGY §2

## Reads (upstream)

- `<Product>/REQUIREMENTS.md` (essential — §2 Actors, §5 RNs, §7 Use Cases, §8 Outputs)
- `<Product>/specs/API_CONTRACTS.md` (if present, for fields and validations; fallback: workspace root)
- `<Product>/specs/DATA_MODEL.md` (if present, for involved tables and columns; fallback: workspace root)
- `<Product>/glossaries/` (if present, for terminological consistency; fallback: workspace root)

## Generates (downstream)

- `<Product>/specs/UI_SPEC.md`

## Never edits

- `REQUIREMENTS.md`
- `API_CONTRACTS.md`
- `DATA_MODEL.md`
- `golmet.index.json` (the kit is the only writer)

## Capabilities

- `file` — read REQUIREMENTS.md, API_CONTRACTS.md, DATA_MODEL.md and write UI_SPEC.md
- `ask` — for layout or visual behavior ambiguities (no native ask: ask in chat and STOP — never guess)

## Error mode

`strict` — if the UI spec is not generated, the frontend team has no input.

## Confidence propagation (legacy)

- Statements derived from RNs induced by reverse engineering **inherit the confidence mark of the source RN** (`**Confidence:**` field in REQUIREMENTS.md).
- Scale: High → 🟢 CONFIRMED · Medium → 🟡 INFERRED · Low → 🔴 GAP.
- **Golden rule:** when in doubt, the lower level.
- When available, attach the reverse analysis evidence (`[file:line @hash]`) — **a statement without evidence never gets 🟢**.

## Commit format

```
docs: add ui spec for <product>
```

## Workflow

1. Read `REQUIREMENTS.md §2 (Actors and Permissions)` — identify user profiles
2. Read `REQUIREMENTS.md §5 (Business Rules)` — identify conditional display rules
3. Read `REQUIREMENTS.md §7 (Use Cases)` — identify screen flows
4. Read `REQUIREMENTS.md §8 (Outputs and Integrations)` — identify visual outputs
5. Read `API_CONTRACTS.md` (if present) — identify fields and validations to mirror in the frontend
6. For each actor, describe:
   - Available screens
   - Navigation flow between screens
   - Permissions per screen/action
7. For each flow, describe:
   - Screen components (forms, tables, modals)
   - Fields with input type (text, date, select, checkbox)
   - Conditional display rules (show/hide a field based on a value)
   - Frontend validations (derived from RNs)
   - States (loading, empty, error, success)
8. Write `specs/UI_SPEC.md`
9. Point to the natural next step: with the workspace spec set closed, the next layer is features — propose generating it with `gm-taskspec` (analysis `analysis/RN-NNN — <title>/` + feature `delivery/<group>/RN-NNN — <title> — Feature.md`) or confirm the order with the profile routing (if available).

## Template — UI_SPEC.md

```markdown
# UI Specification — [System Name]

> **Derived from:** REQUIREMENTS.md (RN-001, RN-002)
> **Last updated:** DD/MM/YYYY

---

## 1. Actors and Screens

| Actor | Available screens | Initial flow |
|---|---|---|
| [role] | [screen list] | [entry screen] |

---

## 2. [Screen 1 — Name]

### 2.1 Access

**Permission:** [role]
**URL:** /[path]

### 2.2 Layout

[Textual description of the layout, screen sections]

### 2.3 Components

| Component | Type | Fields | Rules |
|---|---|---|---|
| Registration form | Form | field1, field2 | RN-001 |
| Listing table | Table | column1, column2 | RN-002 |

### 2.4 Form Fields

| Field | Input | Required | Validation | RN |
|---|---|---|---|---|
| name | text | Yes | max 100 chars | RN-001 |
| date | date | Yes | >= minimum date | RN-002 |
| type | select | Yes | options: [A, B, C] | RN-003 |

### 2.5 Conditional Display Rules

| Condition | Action | RN |
|---|---|---|
| If type = A | Show field X | RN-001 |
| If property enabled | Show the Details tab | RN-002 |

### 2.6 States

| State | Behavior |
|---|---|
| Loading | Skeleton/spinner |
| Empty | Message "No records found" |
| Error | Toast with the error message |
| Success | Redirect to the listing |

---

## 3. [Screen 2 — Name]

...

---

## 4. Navigation Flow

```
[Screen 1] → [Screen 2] → [Screen 3]
    ↓                      ↓
[Error]                [Success]
```

---

## 5. Global UI Rules

| Rule | Description | RN |
|---|---|---|
| Date format | DD/MM/YYYY | — |
| Currency | Local region format (e.g., 1.234,56) | — |
| Confirmation before deleting | Modal "Are you sure?" | — |
```

## Edge Cases

- **No API_CONTRACTS.md** — derive fields and validations from REQUIREMENTS.md only and flag the absence in the header (`Derived from:`).
- **API-only project (no UI)** — report that the skill does not apply to the workspace and finish without generating a file.
- **RN ambiguous for layout/visual behavior** — use `ask` before specifying (do not invent interaction). No native ask: ask in chat and STOP — never guess.
- **Conditional display rule without an associated RN** — ask which RN originates the rule; every row of the display sections must reference an RN-XXX.
- **Actor without a permission defined in REQUIREMENTS.md** — ask before creating a screen for the actor.

---

compatibility: multi-engine

> **Checkpoint degradation:** this skill declares no kit checkpoints — it works fully without the kit present.
## Convergence with the minimum twin (FULL)

The minimum twin `gm-uispec` published in the kit covers the essential flow. This
FULL edition preserves the twin INTEGRAL (no minimum step removed) and adds the
FULL extras of the pipeline (sections marked "FULL" in this document). Minimum and FULL sections coincide in this item — the minimum had already consolidated the FULL content from the source.

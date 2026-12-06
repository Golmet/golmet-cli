---
name: gm-arch
description: >-
   ARCHITECTURE.md (stack, diagram, patterns, modules, data flow) and SECURITY.md (authentication, authorization, sensitive data, audit) from DATA_MODEL and the technical RNs. Confidence propagation for legacy RNs.
requires: [file, edit, write]
---


# gm-arch — Architecture and Security

Generates `<Product>/specs/ARCHITECTURE.md` and `<Product>/specs/SECURITY.md`
with the architectural decisions and security analysis of the system.

## References

- ADR (recorded architectural decisions): METHODOLOGY §7.8
- Workspace layout (`specs/` folder): METHODOLOGY §2

## Path resolution

Workspace artifacts follow the METHODOLOGY §2 layout — the output goes to
`specs/ARCHITECTURE.md` and `specs/SECURITY.md`.

**Fallback rule (transition):** when **READING** an artifact, check first the
new path (e.g.: `specs/DATA_MODEL.md`); if it does not exist, use the legacy
path at the workspace root (e.g.: `DATA_MODEL.md`). When **WRITING/GENERATING**, use
always the new path. Workspaces not yet adopted remain readable
during the transition.

## Reads (upstream)

- `<Product>/specs/DATA_MODEL.md` (tables, columns, PKs, FKs, relationships; fallback: workspace root)
- `<Product>/REQUIREMENTS.md` §2 (actors and permissions), §3 (structure)
- `<Product>/DECISIONS.md` (if it exists)
- `<Product>/specs/API_CONTRACTS.md` (if it exists; fallback: workspace root)
- `<Product>/reverse/LEGACY_CONTEXT.md` (if it exists, for a legacy stack; fallback: workspace root)

## Generates (downstream)

- `<Product>/specs/ARCHITECTURE.md`
- `<Product>/specs/SECURITY.md`

## Never edits

- `REQUIREMENTS.md`
- `DATA_MODEL.md`
- `DECISIONS.md`
- `golmet.index.json` (the kit is the only writer)

## Capabilities

- `file` — read upstream documents and write ARCHITECTURE.md, SECURITY.md
- `ask` — for undefined architectural decisions (no native ask: ask in chat and STOP — never guess)

## Error mode

`skip` — if it fails, log a warning. Architecture is a complete tier; it does not block the basic flow.

## Algorithm

1. Read `specs/DATA_MODEL.md` (fallback: root) — tables, PKs, FKs and relationships define the volume and complexity of the backend.
2. Read `REQUIREMENTS.md` §2 (actors and permissions) and §3 (structure) — they define authentication, authorization and modules.
3. Read `DECISIONS.md`, `specs/API_CONTRACTS.md` and `reverse/LEGACY_CONTEXT.md` (if they exist) — ADRs, contracts and the legacy stack constrain the choices.
4. Define the technology stack, architecture diagram, patterns, modules and data flow (ARCHITECTURE.md template).
5. Derive the security analysis from the actors/permissions and the model data (SECURITY.md template: authentication, authorization, sensitive data, audit).
6. For an undefined architectural decision, use `ask` before writing.
7. Write `specs/ARCHITECTURE.md` and `specs/SECURITY.md`.
8. Run `golmet validate` (post-write checkpoint) — or note the pending item if the kit is not available.
9. Point to the natural next step: with the workspace spec set closed, the next layer is features — propose generating it with `gm-taskspec` (analysis `analysis/RN-NNN — <title>/` + feature `delivery/<group>/RN-NNN — <title> — Feature.md`) or confirm the order with the profile routing (if available).

## Confidence propagation (legacy)

- Statements derived from an RN induced by reverse engineering **inherit the confidence mark of the source RN** (the `**Confidence:**` field in REQUIREMENTS.md).
- Scale: High → 🟢 CONFIRMED · Medium → 🟡 INFERRED · Low → 🔴 GAP.
- **Golden rule:** when in doubt, the lowest level.
- When available, attach the reverse analysis evidence (`[file:line @hash]`) — **a statement without evidence never gets 🟢**.

## Commit format

```
docs: add architecture and security for <product>
```

## Template — ARCHITECTURE.md

```markdown
# Architecture — [System Name]

> **Last updated:** DD/MM/YYYY

---

## 1. Technology Stack

| Layer | Technology | Version |
|---|---|---|
| Backend | | |
| Frontend | | |
| Database | | |
| Cache | | |

## 2. Architecture Diagram

[Textual description or Mermaid diagram]

## 3. Patterns

- [architecture pattern, e.g.: Clean Architecture]
- [code pattern, e.g.: Repository + Service]

## 4. Modules

| Module | Responsibility | Depends on |
|---|---|---|

## 5. Data Flow

[Description of the data flow between modules/external systems]
```

## Template — SECURITY.md

```markdown
# Security — [System Name]

> **Last updated:** DD/MM/YYYY

---

## 1. Authentication

| Method | Provider | Scope |
|---|---|---|

## 2. Authorization

| Role | Permissions | RN |
|---|---|---|

## 3. Sensitive Data

| Field | Classification | Protection |
|---|---|---|

## 4. Audit

| Table | What it audits | Retention |
|---|---|---|
```

## Edge Cases

- **Workspace without its own backend** (only consumes existing APIs): document the frontend stack and the API consumption; do not invent a backend layer — mark the dependency in the data flow.
- **Monolith vs micro-frontends**: if the project already uses micro-frontends (sibling projects), follow the existing federation pattern; if it is a legacy monolith, document the coexistence/migration strategy.
- **Legacy stack conflicting with the target stack (LEGACY_CONTEXT.md)**: record the strategy (e.g.: Strangler Fig) in the patterns section — do not omit the conflict.
- **Conflicting ADR about the stack in DECISIONS.md**: resolve with `ask` before writing and record the final decision in ARCHITECTURE.md.
- **Sensitive data without classification in DATA_MODEL.md**: derive the classification from the §2/§3 RNs; if it remains ambiguous, ask via `ask`.

---

compatibility: multi-engine

> **Checkpoint degradation:** the `post-write: validate` checkpoint depends on the golmet kit being available. Without the kit, the skill keeps working — the checkpoint becomes "run `golmet validate` manually" after writing.
## Convergence with the minimum twin (FULL)

The minimum twin `gm-arch` published in the kit covers the essential flow. This FULL
edition preserves the INTEGRAL twin (no minimum step removed) and adds the
FULL extras of the pipeline (sections marked "FULL" in this document). Minimum and FULL sections coincide in this item — the minimum had already consolidated the FULL content of the source.

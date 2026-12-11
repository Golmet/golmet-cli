---
name: gm-reverse
description: Generates LEGACY_CONTEXT.md from the analysis of an existing system/database/API — only runs if the charter contains legado: true or sistema_existente: true.
requires: [file, shell]
kit:
  graph: grep-fallback
---
# gm-reverse — Legacy Analysis

Generates `reverse/LEGACY_CONTEXT.md` in the workspace with the analysis of the
existing system, database or API that will be evolved, migrated **or simply
documented as is** (live system/in production).

## References

- Optional charter fields `legado` / `sistema_existente`: METHODOLOGY §7.1
- Workspace `reverse/` folder: METHODOLOGY §2

## Reads (upstream)

- `<Product>/PROJECT_CHARTER.md` (to confirm `legado: true` or `sistema_existente: true`)

## Generates (downstream)

- `<Product>/reverse/LEGACY_CONTEXT.md`

## Never edits

- `PROJECT_CHARTER.md`
- `golmet.index.json` (the kit is the only writer)
- Legacy system source code (read-only — the analysis never changes the legacy)

## Capabilities

- `file` — read the charter and write LEGACY_CONTEXT.md
- `shell` — inspect source code, database schemas and existing APIs (grep/glob/searches)
- `kit.graph` (optional — METHODOLOGY §10): with the code graph available, use structured navigation (architecture, symbols, call paths); **without kit.graph, use grep/glob on the legacy code** — `grep-fallback` degradation declared and never blocking
- Ask the user in chat (or via `ask`, if available) about points not found in the analysis — never guess

## Error mode

`skip` — if the legacy system is not found, skip with a warning log.

## Algorithm

1. Confirm in PROJECT_CHARTER.md that `legado: true` or `sistema_existente: true` — if not, stop (conditional skill)
2. Inspect the existing system: stack, architecture, database (tables, volumes), APIs and active rules
3. Use code and legacy schema searches (via kit.graph if available, otherwise grep/glob); ask in chat about points not found in the analysis
4. Fill in the template sections (stack, architecture, database, APIs, rules, pitfalls, equivalence glossary)
5. Write `reverse/LEGACY_CONTEXT.md`

## Commit format

```
docs: add legacy context for <product>
```

## Template — LEGACY_CONTEXT.md

> **Language rule:** Document in the client's language (default PT-BR). Titles, table descriptions, flows and rules in the agreed language. Only class names, database columns and technical identifiers remain in the original.

```markdown
# Legacy Context — [Existing System]

## 1. Technology Stack

| Component | Technology | Version |
|---|---|---|
| Backend | | |
| Frontend | | |
| Database | | |
| Server | | |

## 2. Current Architecture

[Architecture description, diagrams if needed]

## 3. Database

### 3.1 Main Tables

| Table | Purpose | Estimated rows |
|---|---|---|
| | | |

### 3.2 Relevant Queries

```sql
-- queries that will be reused or adapted
```

## 4. APIs and Endpoints

| Endpoint | Method | Purpose | Reuse? |
|---|---|---|---|
| | | | Yes/No/Adapt |

## 5. Existing Business Rules

| Legacy code | Description | Will it change? |
|---|---|---|
| | | |

## 6. Known Pitfalls

- [attention point, migration risk]

## 7. Equivalence Glossary

| Legacy term | New term | Note |
|---|---|---|
| | | |
```

## Edge Cases

- **`legado: false` and `sistema_existente: false`** — the skill does not apply; stop with `skip` (Error mode).
- **Legacy without code/database access** — document from secondary sources (docs, user report) and mark the unverified sections.
- **System in production (`sistema_existente`)** — highlight in the Pitfalls section the risks of changing current behavior; the analysis documents, it does not replace.
- **Reused legacy table/API** — mark it in the "Reuse?" column (`Yes/No/Adapt`); `gm-datamodel` uses this marking for inherited FKs and constraints.
- **Code navigation without kit.graph** — use grep/glob (`grep-fallback` degradation); in large codebases, start from the entry points and database schemas, and ask the user where to focus the analysis.

---

compatibility: multi-engine

> **Checkpoint degradation:** this skill declares no kit checkpoints — it works fully without the kit present. The `kit.graph` capability is optional: without the code graph, navigation degrades to grep/glob (`grep-fallback`) without blocking the analysis.

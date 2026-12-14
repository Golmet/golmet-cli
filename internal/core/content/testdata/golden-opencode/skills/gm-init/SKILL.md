---
name: gm-init
description: >-
   Executed automatically after the charter. Verifies/creates CONSTITUTION.md at the repo root (with §9 Delivery and Analysis Organization — IMP-092, defaults delivery_style: monthly and tracker: github) and INDEX.md (invariants-only), registering the project in both. Suggesting a missing §9 only with operator confirmation.
requires: [file, write, edit, glob]
degrades: [shell, webfetch]
---


# gm-init — Post-Intake Initialization

Executed **automatically** in the first skill after `gm-charter`.

## What it does

1. Checks whether `CONSTITUTION.md` exists at the **repository root** (shared)
2. If it does not exist, creates it with a minimal template (DAG, principles, life cycle, projects table)
3. Adds the new project to the `## 6. Projects` section of CONSTITUTION.md
4. Checks whether `INDEX.md` exists at the **repository root** (shared)
5. If it does not exist, creates it with a minimal template (identity, project map)
6. Adds the new project to the `## Project Map` section of INDEX.md
7. Checks whether the project directory structure follows IMP-011
8. Checks whether CONSTITUTION.md contains §9 "Delivery and Analysis Organization (IMP-092)"; if absent, SUGGESTS adding it with the defaults (`delivery_style: monthly`, `tracker: github`) — only creates it with explicit operator confirmation

## Reads (upstream)

- `PROJECT_CHARTER.md` (for project name, acronym, repos, client, legacy: true/false)

## Generates (downstream)

- `CONSTITUTION.md` at the repository root (only if absent — with §9 IMP-092 in the template; or updates the projects section / suggests §9)
- `INDEX.md` at the repository root (only if absent, or updates the projects section)

## Never edits

- `PROJECT_CHARTER.md` (it is upstream — read-only)
- DAG artifacts (REQUIREMENTS.md, DATA_MODEL.md, etc.) — outside this skill's scope
- CONSTITUTION.md or INDEX.md inside project folders (they no longer exist)

## Tools

- `glob` (detect module structure and existing artifacts)
- `file` (read existing PROJECT_CHARTER.md, CONSTITUTION.md and INDEX.md)
- `write` (create CONSTITUTION.md and INDEX.md at the root when absent)
- `edit` (update the projects section in existing CONSTITUTION.md and INDEX.md)

## Error mode

`skip` — if CONSTITUTION.md already exists and the project is already in the table, it may skip.

## CONSTITUTION.md template (repository root)

> **Note:** This template is for the **shared** CONSTITUTION.md at the repository root (`<REPO_DOCS>/CONSTITUTION.md`). Do not create CONSTITUTION.md inside project folders.

```markdown
---
project: <REPO_DOCS>
audience: [technical, business]
status: active
---

# Repository Constitution — <REPO_DOCS>

> **Purpose:** Document decisions, requirements and architecture of all `<CLIENT>` projects (from the profile — `profile/client-profile.md`).
> **Last updated:** <CURRENT_DATE>

---

## 1. Product

### Mission

Evolve the `<CLIENT>` systems with traceable documentation.

### Vision

Every business requirement has a source document, a recorded decision
and a corresponding technical artifact.

---

> **Language rule:** CONSTITUTION.md in Brazilian Portuguese (PT-BR). Titles, descriptions, principles and sections in PT-BR. Only DAG notation, acronyms (ADR, RN, DAG) and universal technical terms remain in the original.

## 2. Product Goal

Document, model and specify the modules following:

```
PROJECT_CHARTER → REQUIREMENTS → DATA_MODEL → API_CONTRACTS → UI_SPEC → TEST_STRATEGY
```

---

## 3. Principles

| # | Principle | Description |
|---|-----------|-------------|
| 1 | Traceability first | Every RN must have a downstream artifact |
| 2 | Recorded decision | Every decision has an ADR in DECISIONS.md |
| 3 | Explicit legacy | Legacy systems documented in LEGACY_CONTEXT.md |
| 4 | Bounded scope | Each module documents its scope and what lies outside it |
| 5 | Visible pending item | Anything undefined stays as PEND in REQUIREMENTS.md |

---

## 4. Document Graph (DAG)

```
PROJECT_CHARTER.md
    │
    ▼
REQUIREMENTS.md
    │
    ├──▶ DATA_MODEL.md
    ├──▶ API_CONTRACTS.md
    ├──▶ UI_SPEC.md
    └──▶ SCOPE_AGREEMENT.md
    │
    ├──▶ TEST_STRATEGY.md
    └──▶ HOWTO.md
```

### Cross-cutting documents (project root)

| Document | Purpose |
|----------|---------|
| PROJECT_CHARTER.md | Project charter |
| REQUIREMENTS.md | Business rules (DAG root) |
| DECISIONS.md | Architecture decisions (ADR) |
| CHANGELOG.md | Change history |

### Module directory structure (IMP-011)

```
<project>/
├── PROJECT_CHARTER.md, REQUIREMENTS.md, DECISIONS.md, CHANGELOG.md
├── analysis/     # RN-NNN — <title>/ (Analise-Funcional.md + pure Analise-Tecnica.md — IMP-092)
├── specs/        # DATA_MODEL, API_CONTRACTS, ERROR_CATALOG, UI_SPEC, ARCHITECTURE, SECURITY, ACCEPTANCE_CRITERIA, USER_STORIES
├── quality/      # TEST_STRATEGY, DEFINITION_OF_DONE, TRACEABILITY, VALIDATION_REPORT, PROPAGATION_STATUS
├── delivery/     # <style-group>/RN-NNN — <title> — Feature.md (direct file per feature — IMP-093), TASKS_AZURE_CONSOLIDADO, SCOPE_AGREEMENT, CLIENT_REQUIREMENTS, CLIENT_REPORT_*
├── support/      # LEGACY_CONTEXT, KNOWN_ERRORS, MIGRATION, CHANGE_REQUESTS
├── glossaries/   # DEV_GLOSSARY, BUSINESS_GLOSSARY, USER_GLOSSARY
├── docs/         # howto/ and auxiliary documents
└── meetings/     # clarify checkpoints
```

> **Two layers per feature (IMP-092):** analysis lives in `analysis/RN-NNN — <feature title>/` — a folder
> with ALWAYS exactly 2 files: `RN-NNN — Analise-Funcional.md` (functional analysis in business language)
> and `RN-NNN — Analise-Tecnica.md` (PURE technical spec — context, RN→repos map, decisions, contracts, risks —
> WITHOUT tasks). Delivery lives in the DIRECT FILE `delivery/<style-group>/RN-NNN — <title> — Feature.md` (IMP-093 — WITHOUT
> a subfolder per feature), in the IMP-039 canonical (main issue + tasks with ID `RN-NNN-M`, M sequential starting at 1),
> with the mandatory line `> Analysis: ../../analysis/RN-NNN — <title>/`. The `<style-group>` follows §9
> (default `monthly` → `YYYY-MM`; `sprint` → `YYYY-MM-DD`; `release` → free name; `flow` → `backlog`;
> `horizon` → `now|next|later`; `epic` → epic name; `custom` → template placeholders). Readers resolve
> via recursive glob `delivery/**/RN-NNN*` (preferring `— Feature.md` files; fallback: pre-rename `— Tasks.md`). Both layers are generated by
> `gm-taskspec`. One-way tasks→analysis dependency: analysis NEVER cites tasks, sprints or delivery.

---

## 5. Document Life Cycle

| Status | Meaning |
|--------|---------|
| draft | Being drafted, may change |
| review | Awaiting review |
| approved | Awaiting stakeholder review |
| active | In force, source of truth |
| superseded | Replaced |
| archived | No longer relevant |

---

## 6. Projects

| Project | Repositories | Status | Start | Last updated |
|---------|--------------|--------|-------|--------------|
| `<PROJECT_NAME>` | `repo1`, `repo2` | draft | <CURRENT_DATE> | <CURRENT_DATE> |

---

## 7. Roles and Responsibilities

| Role | Owner | Responsibilities |
|------|-------|------------------|
| Technical Lead | (to be defined) | Architecture decisions |
| Sponsor | `<CLIENT>` (profile) | Scope approval |
| Workflow stewardship | engine (AI) | Module document generation |

---

## 8. Project Glossary

| Term | Definition |
|------|------------|
| GOLMET-like Workflow | Requirements, Documentation and Development |
| RN | Business Rule |
| PEND | Pending item to be defined |
| ADR | Architecture Decision Record |
| DAG | Directed Acyclic Graph |

---

## 9. Delivery and Analysis Organization (IMP-092)

> Defines where feature analysis and tasks live and how delivery is grouped.
> Editable per project; consulted by `gm-taskspec` and `gm-restructure`.

| Field | Value | Description |
|-------|-------|-------------|
| `delivery_style` | `monthly` | Grouping style under `delivery/`: `monthly` (`YYYY-MM`), `sprint` (`YYYY-MM-DD` — sprint start date), `release` (free name, e.g. `v2.1`), `flow` (`backlog`), `horizon` (`now`/`next`/`later`), `epic` (epic name), `custom` (uses `custom_template`) |
| `sprint_weeks` | — | Sprint duration in weeks (1..6) — used only when `delivery_style: sprint` |
| `custom_template` | — | Path template when `delivery_style: custom` (e.g. `delivery/<client>/<quarter>/`); placeholders resolved by asking during generation |
| `tracker` | `github` | Issue tracking system: `github` or `azure` |

> **Structure (IMP-092):** each feature generates the analysis `analysis/RN-NNN — <title>/`
> (`RN-NNN — Analise-Funcional.md` + `RN-NNN — Analise-Tecnica.md`, pure technical spec) and the
> direct file `delivery/<group>/RN-NNN — <title> — Feature.md` (IMP-093/IMP-039 canonical + line
> `> Analysis:`). One-way tasks→analysis dependency: analysis NEVER cites tasks,
> sprints or delivery.
```

## Workflow

1. Check whether `CONSTITUTION.md` exists at the **repository root** (not in the project folder)
2. If it does not exist: create it with the template above ("CONSTITUTION.md template" section)
3. If it exists: read it and check whether the new project is already in the `## 6. Projects` table
4. If the project is not in the table: add a row with name, **repositories** (list all product repos), status `draft`, start date and last updated
5. Check whether `INDEX.md` exists at the **repository root**
6. If it does not exist: create it with the template below ("INDEX.md template" section)
7. If it exists: read it and check whether the new project is in the `## Project Map` section
8. If the project is not in the map: add a row with name, path, **repos** and status
9. Check whether the project directory structure follows IMP-011 (subfolders specs/, quality/, etc.)
10. If the artifacts sit at the project root (pre-IMP-011), recommend `gm-restructure`
11. Check whether CONSTITUTION.md contains §9 "Delivery and Analysis Organization (IMP-092)"; if absent, SUGGEST adding it with the defaults (`delivery_style: monthly`, `tracker: github`) — only create it under explicit operator confirmation

## INDEX.md template (repository root)

> **Note:** This template is for the **shared** INDEX.md at the repository root (`<REPO_DOCS>/INDEX.md`). Do not create INDEX.md inside project folders.

```markdown
# INDEX — <REPO_DOCS>

> **Repository navigation manifest** (IMP-012 standard).
> Contains only invariants: identity, path map and disambiguation.
> Volatile state (phase, pending items, status) → golmet kit (`next`) / HANDOVER_LOG.
> Update only when the repository structure changes.

## Identity

| Field | Value |
|---|---|
| Acronym | <REPO_DOCS> |
| Constitution | CONSTITUTION.md |
| Remote | `<ORG>/<REPO_DOCS>` (from the profile/client — e.g. `my-org/gm-docs`) |
| Client | `<CLIENT>` (profile) |

## Project Map

| Project | Path | Repos | Status |
|---------|------|-------|--------|
| `<PROJECT_NAME>` | `<PROJECT_NAME>/` | `repo1`, `repo2` | draft |

## Standard Structure per Project

```
<project>/
├── PROJECT_CHARTER.md      # Project charter
├── REQUIREMENTS.md         # Business rules (DAG root)
├── DECISIONS.md            # Architecture decisions (ADR)
├── CHANGELOG.md            # Change history
├── analysis/               # Analysis per feature — analysis/RN-NNN — <title>/ (Analise-Funcional + pure Analise-Tecnica — IMP-092)
├── specs/                  # Technical artifacts
├── quality/                # Quality and traceability
├── delivery/               # Delivery — delivery/<style-group>/RN-NNN — <title> — Feature.md (direct file per feature — IMP-093; group per CONSTITUTION §9)
├── support/                # Support and migration
├── glossaries/             # Glossaries
├── docs/                   # Auxiliary documentation
└── meetings/               # Session checkpoints
```

## Disambiguation

- No naming pending item recorded at this time.

## Outside the DAG

- `CONSTITUTION.md` — shared governance of all projects
- `INDEX.md` — this manifest
```

## Commit format

```
docs: init module structure for <project>
```

## Edge Cases

- **CONSTITUTION.md already exists at the root** — do not recreate it; only add the project to the `## 6. Projects` table if not present.
- **INDEX.md already exists at the root** — do not recreate it; only add the project to the `## Project Map` section if not present.
- **Project already in CONSTITUTION.md and INDEX.md** — nothing to do; the skill completes without changes.
- **Module in `docs/projects/` (legacy)** — recommend `gm-restructure` (legacy mode) before proceeding.
- **Artifacts at the module root (pre-IMP-011)** — recommend `gm-restructure` (IMP-011 mode).
- **CONSTITUTION.md without §9 (IMP-092)** — suggest adding the "Delivery and Analysis Organization" section with the defaults (`delivery_style: monthly`, `tracker: github`); only create it under explicit operator confirmation.
- **PROJECT_CHARTER.md absent** — end with an error: the charter is a prerequisite for init.

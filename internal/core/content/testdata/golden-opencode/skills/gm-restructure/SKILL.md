---
name: gm-restructure
description: >-
   Restructures projects in 5 modes: (1) legacy docs/projects/ → module; (2) IMP-011 flat → subfolders; (3) merge of per-layer folders into a single product; (4) IMP-040 split-delivery → two IMP-092 layers (analysis + Feature.md); (5) reverse-layer → product/reverse/ (IMP-142). Moves files, updates cross-references, multi-module batch, MIGRATION_REPORT. Legacy PEND anchor kept — never promoted on its own (IMP-094).
requires: [file, write, edit, glob, grep, ask]
degrades: [shell, webfetch]
---


# gm-restructure — Project Restructuring

Reorganizes the directory structure of modules. Five modes:

1. **Legacy mode** — `docs/projects/<project>/` → `<module>/<project>/`
2. **IMP-011 mode** — flat root → subfolder structure
3. **Merge mode** — `<module>/<layer>/` + `<module>/<layer2>/` → `<module>/<product>/`
4. **Split-delivery mode** — legacy IMP-040 delivery (folder with Analise-Funcional + Analise-Tecnica — literal legacy file names, kept) into the IMP-092 format
   (analysis/RN-NNN — <title>/ + delivery/<group>/RN-NNN — <title> — Feature.md — IMP-093)
5. **Reverse-layer mode** — migrates the reverse engineering layer to
   `<product>/reverse/` (append-only reports + live candidate queue + coverage — IMP-142)

Moves files, updates cross-references between documents,
supports batch migration of multiple modules and generates a migration report.
IMP-094: features with a PEND anchor (pre-IMP-094) are migrated keeping the
legacy anchor and flagged in the report — never promoted on their own.

## References

- Folder structure: `CONSTITUTION.md §15` and IMP-011 (WORKFLOW_IMPROVEMENTS.md)
- The two analysis + feature delivery layers: `CONSTITUTION.md §9` and IMP-092 (WORKFLOW_IMPROVEMENTS.md)
- RN-XXX, CR-XXX, DEC-XXX IDs: `CONSTITUTION.md §1`

## Reads (upstream)

- `docs/projects/<project>/` (legacy mode — if it exists)
- `<module>/<project>/` (IMP-011 mode — artifacts at the root)
- `CONSTITUTION.md` §9 (delivery style + tracker — IMP-092, split-delivery mode)
- `delivery/**/RN-NNN — <title>/` (split-delivery mode — legacy IMP-040 folders)

## Generates (downstream)

- `<module>/<project>/` with the IMP-011 structure (specs/, quality/,
  delivery/, support/, glossaries/, docs/, meetings/ subfolders)
- `<module>/<project>/analysis/RN-NNN — <title>/` + `delivery/<style-group>/RN-NNN — <title> — Feature.md` (split-delivery mode — IMP-092/IMP-093: analysis with exactly 2 files + the canonical IMP-039 feature file with the mandatory provenance line `> Análise:` — PT form matching the existing corpus — or `> Analysis:` — EN form; readers accept both)
- `<module>/<project>/docs/MIGRATION_REPORT.md` (migration report)

## Never edits

- Semantic content of documents (only paths and cross-references change)
- No document outside the restructuring scope

## Tools

- `file` (read existing documents)
- `write` (write documents in the new structure + report)
- `glob` (find files and modules)
- `grep` (search internal references to update)
- `ask` (confirm modules, preview and destructive actions)

## Error mode

`strict` — if the migration fails midway, the module is left inconsistent.
Always validate before removing old files; the previous commit is the
rollback.

## Commit format

```
docs: restructure <project> to IMP-011 layout
```

## Canonical file mapping (IMP-011)

**Stay at the root:** PROJECT_CHARTER.md, CONSTITUTION.md, REQUIREMENTS.md,
DECISIONS.md, CHANGELOG.md, INDEX.md

| From (module root) | To |
|---|---|
| DATA_MODEL.md, API_CONTRACTS.md, ERROR_CATALOG.md, UI_SPEC.md, ARCHITECTURE.md, SECURITY.md, ACCEPTANCE_CRITERIA.md, USER_STORIES.md, US<NNN>.md, ESPECIFICACOES_US.md, FIGMA_PROMPTS.md, COMPLIANCE.md | `specs/` |
| TEST_STRATEGY.md, DEFINITION_OF_DONE.md, TRACEABILITY.md, VALIDATION_REPORT.md, PROPAGATION_STATUS.md, PROGRESS_REPORT.md | `quality/` |
| TASKS.md, TASKS-*.md, TASKS_*.md (legacy, pre-IMP-034) | `delivery/` (root) |
| RN-*.md at the delivery/ root (live tasks, IMP-034 format, pre-IMP-035; includes `RN-NNN — <title>.md` post-IMP-037) | `delivery/<YYYY-MM>/` (current or inferable month sprint, confirmed in the preview) |
| Flat file `delivery/<YYYY-MM>/RN-NNN — <title>.md` (pre-IMP-040) | `delivery/<YYYY-MM>/RN-NNN — <title>/RN-NNN — Analise-Tecnica.md` — move the content into the folder (folder name = old .md without extension) and AUTHOR the `RN-NNN — Analise-Funcional.md` from the REQUIREMENTS.md RNs (IMP-040; add `> **Migrado em ...** — IMP-040` — PT form kept for the existing corpus; EN form `> **Migrated on ...** — IMP-040` — to the provenance block; readers accept both; confirm in the preview) |
| TASKS_AZURE_CONSOLIDADO.md, SCOPE_AGREEMENT.md, CLIENT_REQUIREMENTS.md, CLIENT_REPORT_*.md, HANDOVER_LOG.md, CONTRATO*.md | `delivery/` (root) |
| LEGACY_CONTEXT.md, KNOWN_ERRORS.md, MIGRATION.md, CHANGE_REQUESTS.md | `support/` |
| DEV_GLOSSARY.md, BUSINESS_GLOSSARY.md, USER_GLOSSARY.md, GLOSSARY.md | `glossaries/` |
| HOWTO_*.md | `docs/howto/` |
| <ACRONYM>_Pro.md and auxiliary documents | `docs/` |

**Already organized (do not move):** `meetings/`, `contracts/`, `docs/**`

**Unmapped file:** ask the user which subfolder to place it in
(or whether to keep it at the root) before moving.

> **Tasks per feature in the sprint — folder with 2 files (IMP-040):** new tasks live in
> `delivery/<YYYY-MM>/RN-NNN — <feature title>/` — FEATURE folder in the sprint, **one folder per
> FEATURE** named by the RN anchor + title (IMP-037), containing ALWAYS `RN-NNN — Analise-Funcional.md`
> (functional analysis in business language) + `RN-NNN — Analise-Tecnica.md` (main issue + tasks
> with ID `RN-NNN-M`, generated by `gm-taskspec`). Flat `RN-NNN — <title>.md` files in the sprint
> (pre-IMP-040) are converted to the folder format (content → `Analise-Tecnica.md`; functional
> authored from the REQUIREMENTS.md RNs). `RN-*.md` files at the
> `delivery/` root (IMP-034 format, pre-IMP-035) are moved into the
> `<YYYY-MM>/` sprint folder during restructuring. `TASKS*.md` files (pre-IMP-034)
> remain as legacy at the `delivery/` root. DO NOT split a feature
> into one folder per RN — regeneration is done via `gm-taskspec` on
> demand. Consolidations and live artifacts (TASKS_AZURE_CONSOLIDADO.md,
> SCOPE_AGREEMENT.md, CLIENT_REQUIREMENTS.md, CLIENT_REPORT_*.md,
> HANDOVER_LOG.md) remain at the `delivery/` root.

(Analise-Funcional.md / Analise-Tecnica.md are literal legacy file names — kept verbatim.)

## Workflow

### Step 1 — Detect mode

1. `glob` for `docs/projects/*/` → if present, **legacy mode** (migrate
   to `<module>/<project>/` first; then offer the IMP-011 mode)
2. `glob` for artifacts mapped at the module roots (e.g.
   `<module>/<project>/DATA_MODEL.md`) → if present, **IMP-011 mode**
3. `glob` for folder pairs with a layer suffix (e.g. `MyApp-API/` and
   `MyApp-FE/`, or `SiblingApp.Driver-FE/` and `SiblingApp.Passenger-FE/`) → if
   present, **merge mode** (unify into a product folder)
4. Recursive `glob` for `delivery/**/RN-NNN*/RN-NNN — Analise-Funcional.md`
   (legacy IMP-040 folders) without a counterpart in the current format (`analysis/RN-NNN*/` + `delivery/**/RN-NNN — <title> — Feature.md`) → if present, offer
   **split-delivery mode** (migrate to IMP-092)
5. No condition → module already structured; report and finish (idempotent)

### Step 2 — Select modules (batch)

1. List all detectable modules (directories with PROJECT_CHARTER.md)
2. Ask: migrate all in batch or select specific modules
3. For each module, show a preview of the files to be moved

### Step 3 — Confirm migration

Before moving any file, confirm:
- Complete file → destination list
- Warning: cross-references will be updated automatically
- Commit strategy: one commit per module or a single batch commit

### Step 4 — Move files

For each mapped file:
1. Create the destination subfolder if it does not exist
2. Read the file content
3. Update internal path references (Step 5)
4. Write to the new path
5. Remove the old file ONLY after validating that the new one was written

### Step 5 — Update cross-references

In ALL .md files of the module (migrated and kept at the root):

| Old pattern | New pattern |
|---|---|
| `](DATA_MODEL.md` (relative link) | `](specs/DATA_MODEL.md` |
| `](API_CONTRACTS.md` | `](specs/API_CONTRACTS.md` |
| `](UI_SPEC.md` | `](specs/UI_SPEC.md` |
| `](TRACEABILITY.md` | `](quality/TRACEABILITY.md` |
| `](TASKS.md` | `](delivery/TASKS.md` |
| `](delivery/RN-NNN.md` (IMP-034, at the root) | `](delivery/<YYYY-MM>/RN-NNN — <title>/RN-NNN — Analise-Tecnica.md` — use the REAL folder name in the sprint (prefix glob `RN-NNN*`; e.g. `](delivery/2026-09/RN-063 — Comandas e Controle de Consumo/RN-063 — Analise-Tecnica.md` — example path kept verbatim) — IMP-037/IMP-040; pre-IMP-040 flat (`](delivery/<YYYY-MM>/RN-NNN — <title>.md`) is also rewritten to the `Analise-Tecnica.md` path |
| `](LEGACY_CONTEXT.md` | `](support/LEGACY_CONTEXT.md` |
| ... | (same for each artifact in the mapping) |

Rules:
1. Update relative markdown links, mentions in "Derivado de:" lines (PT form read from existing docs, kept verbatim; EN "Derived from:" also recognized), headers
   and tracker URLs (`path=<module>/<project>/DATA_MODEL.md` →
   `path=<module>/<project>/specs/DATA_MODEL.md`)
2. Preserve conceptual mentions where the file name is the concept
   (e.g. "the DATA_MODEL.md defines...") — update links and paths, not prose
3. Use `grep` to sweep each artifact name and fix every link/path

### Step 6 — Post-migration validation

For each migrated module:
1. No mapped artifact left at the root
2. `grep` for broken links: for each link `](specs/...`, `](quality/...`
   etc., verify that the target file exists
3. Root contains only: PROJECT_CHARTER.md, CONSTITUTION.md,
   REQUIREMENTS.md, DECISIONS.md, CHANGELOG.md (+ subfolders)
4. If an un-updated reference is found, fix it before proceeding

### Step 7 — Migration report

Write `<module>/<project>/docs/MIGRATION_REPORT.md`:

```markdown
# Migration Report — <module>/<project>

> **Date:** DD/MM/YYYY HH:MM
> **Mode:** IMP-011 (flat → structured)
> **Result:** ✅ Success | ⚠️ Success with caveats | ❌ Failure

## Files moved

| File | Origin | Destination |
|---|---|---|
| DATA_MODEL.md | root | specs/ |

## Updated references

| File | Updated occurrences |
|---|---|

## Caveats

- (unmapped files, user decisions, etc.)
```

### Step 8 — Commit

```
docs: restructure <project> to IMP-011 layout
```

(one commit per module; or `docs: restructure all modules to IMP-011 layout`
if batch confirmed)

### Step 9 — Regenerate INDEX.md

After migrating each module, regenerate the module's `INDEX.md`:

1. If `INDEX.md` does not exist at the module root, create it with the canonical template (ref: IMP-012, template in `gm-init`)
2. If it already exists, update the **Artifact map** ("Mapa de artefatos" — PT section header read/updated in existing INDEX.md files, kept verbatim) with the new paths resulting from the migration:
   - Use the moved-files mapping (Step 4) to update the "Caminho" (Path) column — PT column header kept verbatim
   - Example: `DATA_MODEL.md` → `specs/DATA_MODEL.md`
3. Update the **Disambiguation** ("Desambiguação" — PT header kept verbatim) section if applicable (e.g. if TASKS was moved to `delivery/<YYYY-MM>/`)
4. Update the **Outside the DAG** ("Fora da DAG" — PT header kept verbatim) section if `docs/MIGRATION_REPORT.md` was created
5. **Do not change** the Identity ("Identidade" — PT header kept verbatim) section (acronym, repos, client) — it is stable

> **Rule:** INDEX.md is invariants-only. Do not insert status, phase, pending items
> or volatile data during restructuring.

---

## Merge Mode — Unify Layer Folders into a Single Product

> **⚠️ RULE:** the organizational unit is the **product**, not the technical layer.
> Folders like `MyApp-API/` and `MyApp-FE/` must be unified into `MyApp/`.

### When to use

- User asks to "unify API and FE", "merge folders", "combine into a single product"
- Automatic detector: two or more folders with the same prefix and layer suffixes (`-API`, `-FE`, `.Driver-FE`, etc.)

### Merge mode workflow

#### Step M1 — Detect merge groups

1. List all folders with PROJECT_CHARTER.md
2. Group by prefix (before `-API`, `-FE`, `.Driver-FE`, etc.)
3. For each group with 2+ folders, propose the merge

#### Step M2 — Confirm the merge

For each group, confirm:
- List of folders to be unified
- Destination folder name (the product name)
- Warning: charters will be merged, meetings will be combined

#### Step M3 — Create the destination folder

1. Create `<product>/` (if it does not exist)
2. Create subfolders as needed (`meetings/`, `quality/`, etc.)

#### Step M4 — Merge PROJECT_CHARTER.md

1. Read the charter of each source folder
2. Create a unified charter that:
   - Uses the **product** name (not the layer)
   - Lists **all repos** in the `Repositórios` field (charter METHODOLOGY field name, kept verbatim; EN gloss: Repositories)
   - Describes the scope of the **whole product** (all layers)
   - Marks greenfield if all origins are greenfield
3. Write the unified charter to `<product>/PROJECT_CHARTER.md`

#### Step M5 — Combine meetings

1. For each source folder, read the files in `meetings/`
2. Create a combined file in `<product>/meetings/` with all sessions
3. Use the same `YYYY-MM-DD-NN.md` naming pattern
4. Each session must have a heading indicating its origin (e.g. "## Session 1: MyApp API")

#### Step M6 — Move quality/ and other subdirectories

1. If any source folder has `quality/`, move it to `<product>/quality/`
2. Update the `project` field in each file's front matter

#### Step M7 — Update global references

1. Update `INDEX.md` — replace the old entries with one product entry
2. Update `CONSTITUTION.md` §6 — replace the old lines with one product line
3. Update `AGENTS.md` if it references the old folders

#### Step M8 — Remove old folders

1. **Confirm** before removing
2. Remove each source folder (only after validating that all files were migrated)

#### Step M9 — Post-merge validation

1. Verify that the destination folder has all files
2. Verify that no broken reference points to the old folders
3. Verify that INDEX.md and CONSTITUTION.md are updated

## Split-Delivery Mode — Split IMP-040 Delivery into Analysis + Tasks (IMP-092)

> **⚠️ RULE (IMP-092):** the feature lives in TWO layers — the analysis
> `analysis/RN-NNN — <title>/` (PURE Functional + Technical) and the direct file
> `delivery/<style-group>/RN-NNN — <title> — Feature.md` (canonical IMP-093/IMP-039 + the
> `> Análise:` line — PT corpus form — or `> Analysis:` — EN form). ONE-WAY tasks→analysis dependency: the Feature.md links the analysis;
> the analysis NEVER mentions tasks, sprints or delivery.

### When to use

- User asks for "split delivery", "separate tasks and analysis", "migrate to IMP-092"
- Renaming modules already migrated to IMP-092 (`— Tasks.md` files pre-rename): the same mode renames in batch `delivery/**/* — Tasks.md` → `* — Feature.md` (IMP-093) — ONLY the file name changes (H1, the existing task sections — PT corpus forms `## Issue principal`, `## Resumo das tasks`, `## Ordem de Execução`; EN canonical forms `## Main Issue`, `## Task Summary`, `## Execution Order` — tasks `### RN-NNN-M` and the `> Análise:` / `> Analysis:` line remain).
- Detector: legacy folders `delivery/<YYYY-MM>/RN-NNN — <title>/` containing exactly
  `RN-NNN — Analise-Funcional.md` + `RN-NNN — Analise-Tecnica.md` (IMP-040), without a pair
  in the current format (`— Feature.md`; fallback `— Tasks.md` pre-rename)

### Split-delivery mode workflow

#### Step S1 — Detect IMP-040 folders

1. Recursive `glob` for `delivery/**/RN-NNN*/RN-NNN — Analise-Funcional.md` — list all
   feature folders with 2 files (IMP-040)
2. Ignore features that ALREADY exist in the current format (`analysis/RN-NNN*/` with 2 files AND
   `delivery/**/RN-NNN — <title> — Feature.md`)
3. **Legacy PEND anchor (pre-IMP-094):** folders/files detected with a
   `PEND-NNN` anchor (e.g. `delivery/**/PEND-NNN — <title>/`) are migrated normally
   KEEPING the legacy anchor — never renamed to RN — and flagged in the
   report (Step S5). This skill NEVER promotes a PEND to an RN on its own (that is the role of
   `gm-requirements` — IMP-094).

#### Step S2 — Resolve the delivery group (CONSTITUTION §9)

1. Read §9 of CONSTITUTION.md and resolve `<style-group>`: monthly → `YYYY-MM`;
   sprint → `YYYY-MM-DD` (sprint START date, no `sprints/` prefix);
   release/epic → free name; flow → `backlog`; horizon → `now|next|later`;
   custom → the `custom_template` placeholders
2. **§9 absent → ask the operator and OFFER to persist it in §9**; if refused, use the
   style only for this migration. Default `monthly`: keep the original `YYYY-MM`
   of the legacy folder

#### Step S3 — Split each feature

For each legacy folder `delivery/<group>/RN-NNN — <title>/`:

1. **`RN-NNN — Analise-Funcional.md`** — COPY the content unchanged to
   `analysis/RN-NNN — <title>/RN-NNN — Analise-Funcional.md`
2. **`RN-NNN — Analise-Tecnica.md`** — SPLIT the content:
   - **Extract** the canonical task sections (PT corpus forms `## Issue principal`, `## Resumo das
     tasks`, `## Ordem de Execução`, tasks `### RN-NNN-M`, `## Dependências entre Tasks`; EN canonical forms `## Main Issue`, `## Task Summary`, `## Execution Order`, `## Task Dependencies`)
     into the NEW file `delivery/<style-group>/RN-NNN — <title> — Feature.md`:
     keep the front matter (with `status`), the original H1 and the `>` provenance block,
     ADDING the mandatory provenance line `> Analysis: ../../analysis/RN-NNN — <title>/` (EN form; the PT form `> Análise: ../../analysis/RN-NNN — <title>/` in the existing corpus is equally valid — readers accept both)
     right after the 1st `>` line, and the annotation `> **Migrated on <date>** — IMP-092.` (EN form; the PT form `> **Migrado em <data>** — IMP-092.` in the existing corpus is equally valid)
   - **The rest** of the Tecnica (technical context, RN→repos map, decisions, contracts,
     risks — everything that is NOT a task section) becomes the PURE spec
     `analysis/RN-NNN — <title>/RN-NNN — Analise-Tecnica.md`; if the legacy Tecnica was
     100% tasks, generate the pure spec with the minimal skeleton (H1, provenance, technical
     Context, Contracts and tables) derived from the RNs and the specs — WITHOUT mentioning tasks
3. **FORBIDDEN** in the resulting pure spec (IMP-092): the task sections — PT corpus forms `## Issue principal`, `## Resumo das
   tasks`, `## Ordem de Execução` and EN canonical forms `## Main Issue`, `## Task Summary`, `## Execution Order` — tasks `### RN-NNN-M`, or any mention of sprint/style/delivery
4. **NEVER renumber IDs** — the `RN-NNN-M` follow exactly as they were

#### Step S4 — Confirm and materialize

1. Preview: for each feature, list legacy folder → generated files (analysis + Feature.md)
2. Confirm (per module or in batch, as in the other modes)
3. Write the new files; **NEVER destroy the legacy folder without explicit confirmation** —
   by default KEEP the legacy folder; only remove after the operator confirms deletion
   in the preview AND after validating that the new files were written (pattern of Step 4)

#### Step S5 — Validation and report

1. Validate per feature: analysis exists with exactly 2 files; Feature.md exists with the
   `> Análise:` / `> Analysis:` line; pure spec WITHOUT task sections
2. Generate the report in the standard pattern (`docs/MIGRATION_REPORT.md` — **Mode:** split-delivery (IMP-092))
3. **Flag in the report** every migrated feature with a `PEND-NNN` anchor
   (pre-IMP-094): legacy anchor — readable, but regeneration requires promoting the
   PEND to an RN (gm-requirements) and regenerating with the RN as anchor (IMP-094). The
   migration NEVER promotes it on its own.
4. Commit: `docs: split-delivery <project> to IMP-092 layout`

## Reverse-Layer Mode — the product's reverse/ layer (IMP-142)

> **⚠️ RULE (IMP-142):** the `reverse/` layer is the intermediate representation of reverse
> engineering facts (KNOWLEDGE.md v1.2.0 P-10): append-only reports + live candidate queue
> (P-12) + comparable coverage (P-11). It feeds `REQUIREMENTS.md`/`specs/` — it never competes.
> `migration/` is NOT created by this mode (conditional on a full migration project).
>
> **Compatibility note (IMP-143):** the **flat** layout of `reverse/` remains valid and
> is NOT retroactively migrated to the partitioned layout (`reverse/<BC>/` +
> `reverse-index.md`). Sharding by Bounded Context is born only in the NEXT reverse of the
> product that triggers the gigantism threshold (>3 BCs OR >80 tables OR >60 endpoints OR
> report projection >1,500 lines — evaluated by the gm-reverse-orchestrator in Slice 1).
> This mode never shards existing flat layouts; if the threshold is documented,
> just flag the recommendation in the MIGRATION_REPORT.

### When to use

- User asks to "migrate to the reverse layer", "create reverse/", "retroactive reverse migration"
- Detector: `glob <product>/support/REVERSE_REPORT*.md` OR RE reports in the legacy
  pack path (pre-IMP-142), without a corresponding `<product>/reverse/`

### Reverse-layer mode workflow

#### Step V1 — Detect and prepare

1. For each product in the batch, list the legacy reports (`support/REVERSE_REPORT*.md`; fallback:
   RE reports recorded in the legacy pack path pre-IMP-142) and the current state of `<product>/reverse/`
2. Product without reports and without `reverse/` → N/A (idempotent)
3. `migration/` is not created — it will only exist by decision of a full migration project

#### Step V2 — Move reports (append-only preserved)

1. Create `<product>/reverse/` and move each report with the content UNCHANGED (append-only —
   only the path changes; the provenance note goes in the MIGRATION_REPORT)
2. If legacy `REVERSE_STATE.md` exists, move it and update `report_path` to the new path

#### Step V3 — Generate retroactive CANDIDATES.md (P-12)

1. Sweep the reports (sections "Regras de Negócio Induzidas" [Induced Business Rules] and "Drift Cross-Repo" — PT section headers read from existing REVERSE_REPORT.md artifacts, kept verbatim) and list each
   candidate with its evidence `[arquivo:linha @hash]` (PT evidence format read from existing artifacts, kept verbatim; EN form `[file:line @hash]`)
2. Initial status by cross-check with REQUIREMENTS.md (grep of provenance/evidence):
   candidate that already originated an RN-NNN → `approved→RN-NNN`; that became a PEND-XXX →
   `promoted→PEND-XXX`; explicitly discarded by the operator → `rejected`; others → `pending`
3. **Owner and date (P-12):** owner = operator who validated (operator-profile) when determinable,
   otherwise `não-apurado` (PT value kept verbatim — legacy corpus; EN form `not-determined`); date = of the graduation when determinable, otherwise of the migration
4. NEVER promote/reject a candidate on its own — only record the determined state

#### Step V4 — Generate retroactive COVERAGE.md (P-11)

1. Recompute the counts of EACH report (completeness baselines of the model,
   endpoint and screen sections) — each report becomes ONE dated observation with the count definition,
   result, report date and cited reference hash (or `@hash-não-fornecido` — PT value kept verbatim — legacy corpus; EN form `@hash-not-provided`)
2. Declare the determined counts in the migration report (source: reports, not estimates)

#### Step V5 — Update cross-references

In all product .md files, rewrite links/paths from `support/REVERSE_REPORT...` (and the legacy
pack path) to `reverse/REVERSE_REPORT...` (same rule as general Step 5).

#### Step V6 — Validation, report and commit

1. No `REVERSE_REPORT*.md` left in `support/`; `reverse/` contains reports +
   CANDIDATES.md + COVERAGE.md (+ REVERSE_STATE.md when applicable); links green
2. Report in the standard pattern (`docs/MIGRATION_REPORT.md` — **Mode:** reverse-layer (IMP-142)), with the
   candidate count per final status
3. Commit: `docs: reverse-layer <project> to reverse/ layout (IMP-142)`

## Important Rules

1. **Never move files that do not belong to the workflow** — only artifacts in the mapping
2. **Always read and rewrite the content** — it is not a simple `git mv`
   (references must be updated)
3. **Confirm before removing** old files
4. **Idempotent** — module already structured → report and do nothing
5. **Legacy mode first** — a project in `docs/projects/` migrates to
   `<module>/<project>/` before receiving the IMP-011 layout
6. **Merge mode for layers** — folders separated by layer (`-API`, `-FE`)
   must be unified into a single product before receiving the IMP-011 layout
7. **Rollback via Git** — the previous commit is the restore point;
   never force push
8. **Split-delivery mode (IMP-092)** — the one-way tasks→analysis
   dependency is preserved in the migration; the migrated analysis NEVER gains
   a mention of delivery

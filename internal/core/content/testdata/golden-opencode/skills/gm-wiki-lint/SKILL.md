---
name: gm-wiki-lint
description: >-
   Audits the integrity of the workflow artifacts: contradictions between sections, orphan artifacts, broken cross-references, invalid internal links and structure drift. Complements gm-validate (which validates the RNs → downstreams DAG) and gm-decision-audit (which validates DECISIONS.md) with a focus on the document integrity of the artifacts individually. Use when the user asks for "lint dos documentos", "verificar integridade dos artefatos", "wiki lint", "contradições nos docs" or "validar estrutura".
requires: [file, glob, grep, shell]
---


# gm-wiki-lint — Document Integrity Lint

Audits the workflow artifacts for integrity problems not covered by the other
validation skills: contradictions between sections,
orphan artifacts, broken cross-references, invalid internal links
and structure/templating drift.

**Differentiation:**

| Skill | Scope | What it validates |
|-------|--------|-------------|
| `gm-validate` | Document DAG | RNs without downstream, broken IDs in the DAG, stale CRs |
| `gm-decision-audit` | DECISIONS.md | Semantic conflicts, ID sequence, references |
| `gm-drift-detector` | Temporal quality | Degradation trend (baseline vs current) |
| `gm-wiki-lint` | Document integrity | Contradictions, orphans, links, structure, placeholders |

## References

- Artifact structure: IMP-011
- Artifact templates: `CONSTITUTION.md §4` (DAG)
- Artifact format: front matter and section conventions

## Path resolution (IMP-011)

Module artifacts follow the structure with subfolders (IMP-011):

- **Root:** PROJECT_CHARTER.md, CONSTITUTION.md, REQUIREMENTS.md, DECISIONS.md, CHANGELOG.md
- **`specs/`:** DATA_MODEL.md, API_CONTRACTS.md, ERROR_CATALOG.md, UI_SPEC.md, ARCHITECTURE.md, SECURITY.md, ACCEPTANCE_CRITERIA.md, USER_STORIES.md, US<NNN>.md, FIGMA_PROMPTS.md, COMPLIANCE.md
- **`quality/`:** TEST_STRATEGY.md, DEFINITION_OF_DONE.md, TRACEABILITY.md, VALIDATION_REPORT.md, PROPAGATION_STATUS.md, PROGRESS_REPORT.md
- **`delivery/`:** TASKS.md, TASKS_*.md, TASKS_AZURE_CONSOLIDADO.md, SCOPE_AGREEMENT.md, CLIENT_REQUIREMENTS.md, CLIENT_REPORT_*.md, HANDOVER_LOG.md
- **`support/`:** LEGACY_CONTEXT.md, KNOWN_ERRORS.md, MIGRATION.md, CHANGE_REQUESTS.md
- **`glossaries/`:** DEV_GLOSSARY.md, BUSINESS_GLOSSARY.md, USER_GLOSSARY.md, GLOSSARY.md
- **`docs/`:** howto/*.md and auxiliary documents
- **`meetings/`, `contracts/`:** checkpoints (unchanged)

**Fallback rule (transition):** when **READING** an artifact, check first
the new path (e.g., `specs/DATA_MODEL.md`); if it does not exist, use the legacy path
at the module root (e.g., `DATA_MODEL.md`). When **WRITING/GENERATING**, use
always the new path. Modules not yet migrated via `gm-restructure`
remain readable during the transition.

## Reads (upstream)

- All the workflow artifacts of the module (ROOT + specs/ + quality/ + delivery/ + support/ + glossaries/ + docs/)
- `~/.config/opencode/skills/*/SKILL.md` (to check the expected templates — optional)

## Generates (downstream)

- `<module>/<project>/quality/WIKI_LINT_<yyyy-MM-dd-hh:mm>.md` (lint report)

## Never edits

- No workflow artifact. **Absolute read-only.** It only diagnoses.

## Tools

- `glob` (list all the module artifacts)
- `read` (read the artifacts for analysis)
- `grep` (search for cross-references, placeholders, links)
- `write` (write WIKI_LINT_*.md)

## Error mode

`warn` — if an artifact cannot be read (encoding, permission),
include it in the report as "not evaluated" instead of failing. The report
must be generated even with partial data.

## Commit format

```
docs(quality): add wiki lint report <timestamp>
```

## Algorithm

### Step 1 — Discover the module

Use `glob` to find directories with `PROJECT_CHARTER.md`.

- If none → "No workflow module found. Inform the module path."
- If 1 → use it.
- If multiple → `question` to ask which module to analyze.

**Registry lint:** regardless of the module, if `registry.yaml` exists
at the config root, include the §9 check (registry vs views drift) in the
report — config scope, not module.

### Step 2 — Map the artifacts

Use `glob` to list all the `.md` files in the module directory and subfolders.
Classify each file by its location (root, specs/, quality/, etc.).

### Step 3 — Run the checks

Run the 8 lint categories below, in parallel when possible.

### Step 4 — Generate the report

Assemble the report with the template and save it to `quality/WIKI_LINT_<timestamp>.md`.

## Lint Categories

### 1. Orphan Artifacts

Artifacts that exist but are not referenced by **any** other artifact
in the module.

Method:
1. For each `.md` in the module, extract the base name (e.g., `DATA_MODEL.md`)
2. Search for that name in all the other `.md` files of the module (except itself)
3. If it is found in none → it is an orphan

- **Warning:** `specs/SECURITY.md` is not referenced by any other artifact
- **Info:** Root artifacts (REQUIREMENTS.md, DECISIONS.md) are naturally
  "root" — they are not orphans even without an explicit reference

### 2. Broken Cross-References

Artifacts that reference other artifacts that do not exist.

Method:
1. Search for reference patterns: `see DATA_MODEL.md`, `per API_CONTRACTS.md`,
   `described in UI_SPEC.md`, `defined in ARCHITECTURE.md`, etc.
2. For each reference found, check whether the referenced file exists
3. Consider both the new path (`specs/X.md`) and the legacy one (`X.md`)

- **Error:** `REQUIREMENTS.md` references "see specs/DATA_MODEL.md" but the file does not exist
- **Warning:** `API_CONTRACTS.md` references "per ERROR_CATALOG.md" using the legacy path

### 3. Contradictions between Sections

Detects conflicting statements within the same artifact or between artifacts.

Strategy:
1. For each artifact, extract factual statements (sentences with "is", "uses", "must", "contains")
2. Search for opposite terms: "use X" vs "do not use X", "mandatory" vs "optional",
   "yes" vs "no" on the same topic
3. Compare statements between complementary artifacts (e.g., ARCHITECTURE.md vs DATA_MODEL.md
   about the database technology)

- **Error:** `ARCHITECTURE.md` says "database: PostgreSQL" but `DATA_MODEL.md` says "database: MySQL"
- **Warning:** `REQUIREMENTS.md` says field X is "mandatory" but `API_CONTRACTS.md` says "optional"
- **Warning:** `TEST_STRATEGY.md` lists feature Y but `REQUIREMENTS.md` does not mention Y

### 4. Unfilled Placeholders

Searches for placeholder markers left in the final version.

Patterns searched:
- `TODO`, `FIXME`, `XXX`, `HACK`
- `<description>`, `<name>`, `<date>`, `<value>`
- `[NOT IMPLEMENTED]`, `[PENDING]`, `[TO BE DEFINED]`
- `{{variable}}` (except in legal templates that use Mustache)
- `PLACEHOLDER`, `CHANGEME`, `LOREM`

- **Error:** `API_CONTRACTS.md` contains `<endpoint description>` on line 45
- **Warning:** `UI_SPEC.md` contains `TODO: define validation` on line 120

### 5. Structure/Template Deviation

Checks whether the artifacts follow the expected structure (front matter + mandatory sections).

For each artifact type, check:

| Artifact | Front Matter | Mandatory Sections |
|----------|-------------|---------------------|
| REQUIREMENTS.md | ✅ | §1 Overview, §6 Business Rules, §8 PENDs |
| DATA_MODEL.md | ✅ | Tables, Columns, Relationships |
| API_CONTRACTS.md | ✅ | Endpoints, Methods, Request/Response |
| UI_SPEC.md | ✅ | Screens, Components, Validations |
| ARCHITECTURE.md | ✅ | Stack, Decisions, Patterns |
| DECISIONS.md | ✅ | DEC-XXX entries |
| TEST_STRATEGY.md | ✅ | Levels, Tools, Scenarios |
| TRACEABILITY.md | ✅ | RN → Artifacts Matrix |

- **Warning:** `DATA_MODEL.md` has no YAML front matter
- **Warning:** `UI_SPEC.md` has no "Validations" section

### 6. Inconsistent IDs

Checks whether the IDs used in an artifact are consistent with the expected format.

- RN-XXX must be 3-digit numeric (RN-001, not RN-1 or RN-0001)
- PEND-XXX must be 3-digit numeric
- DEC-XXX must be 3-digit numeric
- KE-XXX must be 3-digit numeric
- CR-XXX must be 3-digit numeric

- **Error:** `REQUIREMENTS.md` uses `RN-1` instead of `RN-001`
- **Warning:** `TRACEABILITY.md` references `PEND-7` instead of `PEND-007`

### 7. Artifacts with Minimal Content

Detects artifacts that exist but have insufficient content (possibly generated but not filled in).

Criteria:
- File with fewer than 10 lines (excluding front matter)
- File with only front matter and no content
- File with all sections empty

- **Warning:** `specs/SECURITY.md` has only 5 lines (front matter + title)
- **Warning:** `quality/TEST_STRATEGY.md` has front matter but no implemented section

### 8. Invalid Internal Links

If the artifacts contain markdown links to other files (`[text](path)` format),
check whether the paths point to existing files.

- **Error:** `howto/configuracao.md` contains `[see the model](../specs/DATA_MODEL.md)` but
  `specs/DATA_MODEL.md` does not exist
- **Warning:** `INDEX.md` contains `[DECISIONS](DECISIONS.md)` using a relative path
  that may break depending on the renderer

### 9. Registry.yaml vs Views (drift detection)

If the `registry.yaml` file exists at the OpenCode config root, validate
that the generated views (ARCHITECTURE.md, the primary agents' subagent tables)
are in sync with the manifest.

**Method:**
1. Read `registry.yaml` and extract the component list (primary_agents,
   subagents, skills) and their relations
2. Compare with the content of `ARCHITECTURE.md` inside the markers
   `<!-- BEGIN_REGISTRY -->` / `<!-- END_REGISTRY -->`
3. Drift detection:
   - **Component in the registry but not in the view:** error — re-render
   - **Component in the view but not in the registry:** error — obsolete manual view
   - **Divergent relation** (e.g., different delegated subagent): warning
4. **Skill without file:** for each skill in the registry, check whether
   `skills/<id>/SKILL.md` exists. If not → error
5. **Subagent without file:** for each subagent in the registry, check whether
   `agents/<id>.md` exists. If not → error
6. **Invalid ownership:** for each subagent, check whether `owner` exists in
   `primary_agents`, whether `available_to` contains only existing primaries and whether
   `registered_by` (when present) matches `owner`.
7. **Unavailable delegation:** for each primary, check whether every subagent
   in `delegates` appears in the corresponding `available_to`.

**Severity:** error (blocking for the builder — an inconsistent registry
generates orphan nodes in the next inference)

**Suggested corrective action:** run `gm-registry-render` to
regenerate the views, or fix registry.yaml manually if the physical
file was deleted.

## Template — WIKI_LINT_<timestamp>.md

```yaml
---
project: <MODULE_NAME>
module: wiki-lint
audience: [quality, governance]
status: draft
generated_at: "YYYY-MM-DDTHH:mm:ssZ"
artifacts_scanned: N
---
```

```markdown
# Wiki Lint — <module-name>

> **Generated on:** DD/MM/YYYY HH:MM
> **Artifacts analyzed:** N
> **Overall Result:** ✅ Clean | ⚠️ Warnings | ❌ Errors found

---

## Summary

| Category | Errors | Warnings | Info |
|-----------|-------|----------|------|
| 1. Orphan Artifacts | — | N | N |
| 2. Broken References | N | N | — |
| 3. Contradictions | N | N | — |
| 4. Placeholders | N | N | — |
| 5. Structure/Template | — | N | — |
| 6. Inconsistent IDs | N | N | — |
| 7. Minimal Content | — | N | — |
| 8. Invalid Links | N | N | — |
| **Total** | **N** | **N** | **N** |

---

## 1. Orphan Artifacts

| Artifact | Location | Note |
|----------|-------------|------------|

<or "✅ No orphan artifacts">

---

## 2. Broken Cross-References

| Source Artifact | Reference | Expected Artifact | Exists? |
|----------------|-----------|-------------------|---------|

<or "✅ All references are valid">

---

## 3. Contradictions between Sections

### <Artifact A> vs <Artifact B>

**<Artifact A>:** <statement found>
**<Artifact B>:** <conflicting statement>
**Topic:** <description of the conflicting topic>

<or "✅ No contradictions detected">

---

## 4. Unfilled Placeholders

| Artifact | Line | Placeholder | Context |
|----------|-------|-------------|----------|

<or "✅ No placeholders found">

---

## 5. Structure/Template

| Artifact | Front Matter | Mandatory Sections | Status |
|----------|-------------|---------------------|--------|

<or "✅ All artifacts follow the expected template">

---

## 6. Inconsistent IDs

| Artifact | Found ID | Expected ID | Line |
|----------|--------------|-------------|-------|

<or "✅ All IDs follow the pattern">

---

## 7. Minimal Content

| Artifact | Lines | Note |
|----------|--------|------------|

<or "✅ All artifacts have sufficient content">

---

## 8. Invalid Internal Links

| Source Artifact | Link | Path | Exists? |
|----------------|------|---------|---------|

<or "✅ All links are valid">

---

## Recommendations

| Priority | Action | Artifact |
|-----------|------|----------|
| ❌ High | <action> | <artifact> |
| ⚠️ Medium | <action> | <artifact> |
| ℹ️ Low | <action> | <artifact> |
```

## Edge Cases

- **Module with a single artifact:** run only the applicable checks
  (placeholders, structure, minimal content). Orphans and cross-references
  do not apply with only 1 artifact.
- **Pre-IMP-011 module (no subfolders):** check the artifacts at the root.
  In the report, note that the module has not been migrated yet.
- **Very large artifacts (>5000 lines):** run the checks in
  per-section batches to keep performance.
- **Ambiguous contradiction:** when automatic detection is not conclusive,
  mark it as "⚠️ Human review recommended" instead of classifying it as an error.
- **Legal artifacts with Mustache:** the legal templates (TERMO_DE_USO,
  POLITICA_DE_PRIVACIDADE) use `{{placeholder}}` intentionally —
  exclude them from the placeholder check.
- **Previous report exists:** do not overwrite — generate a new one with a
  different timestamp (allows diffing between runs).

---
name: gm-next
description: >-
   Inspects the real state of the workflow artifacts on the filesystem and recommends the next skill(s) to run. Read-only — never writes, edits or executes. Prioritizes stale artifacts (PROPAGATION_STATUS.md), client pendings (PEND-XXX), missing translation artifacts, and quality phases. Use when the user asks for "próxima skill", "o que fazer agora", "próximo passo do módulo" or "auto-routing".
requires: [file, glob, grep, shell]
---


# gm-next — Pipeline Auto-Routing

Inspects the active module and recommends which skill to run next, based on
the real state of the artifacts. It executes nothing — it only diagnoses.

## References

- Document DAG: `CONSTITUTION.md §4`
- Pipeline phases: `CONSTITUTION.md §2`
- Demand flow: `CONSTITUTION.md §8`
- RN-XXX, PEND-XXX IDs: `CONSTITUTION.md §1`

## Path resolution (IMP-011)

Module artifacts follow the structure with subfolders (IMP-011):

- **Root:** PROJECT_CHARTER.md, CONSTITUTION.md, REQUIREMENTS.md, DECISIONS.md, CHANGELOG.md
- **`specs/`:** DATA_MODEL.md, API_CONTRACTS.md, ERROR_CATALOG.md, UI_SPEC.md, ARCHITECTURE.md, SECURITY.md, ACCEPTANCE_CRITERIA.md, USER_STORIES.md, US<NNN>.md, FIGMA_PROMPTS.md, COMPLIANCE.md
- **`quality/`:** TEST_STRATEGY.md, DEFINITION_OF_DONE.md, TRACEABILITY.md, VALIDATION_REPORT.md, PROPAGATION_STATUS.md, PROGRESS_REPORT.md
- **`analysis/`:** `RN-NNN — <title>/` — folder per feature with 2 analyses (`RN-NNN — Analise-Funcional.md` + `RN-NNN — Analise-Tecnica.md` — IMP-092)
- **`delivery/<style-group>/`:** feature file `RN-NNN — <title> — Feature.md` per feature (IMP-093; legacy read fallbacks: `— Tasks.md` IMP-092, IMP-040 folder with 2 files, pre-IMP-040 flat, `RN-*.md` IMP-034, `TASKS*.md`)
- **`delivery/` (root):** TASKS.md, TASKS_*.md, TASKS_AZURE_CONSOLIDADO.md, SCOPE_AGREEMENT.md, CLIENT_REQUIREMENTS.md, CLIENT_REPORT_*.md, HANDOVER_LOG.md
- **`support/`:** LEGACY_CONTEXT.md, KNOWN_ERRORS.md, MIGRATION.md, CHANGE_REQUESTS.md
- **`glossaries/`:** DEV_GLOSSARY.md, BUSINESS_GLOSSARY.md, USER_GLOSSARY.md, GLOSSARY.md
- **`docs/`:** howto/*.md and auxiliary documents
- **`meetings/`, `contracts/`:** checkpoints (unchanged)

**Fallback rule (transition):** when **READING** an artifact, check the new
path first (e.g. `specs/DATA_MODEL.md`); if it does not exist, use the legacy
path at the module root (e.g. `DATA_MODEL.md`). When **WRITING/GENERATING**, use
always the new path. Modules not yet migrated via `gm-restructure`
remain readable during the transition.

**Organization container (METHODOLOGY §2):** the container does not run the RN
pipeline — its navigation is the root `INDEX.md` (IMP-012); recommend actions
per child workspace (`products:` from the container's golmet.yaml).

## Reads (upstream)

- `<module-root>/PROJECT_CHARTER.md` (project type, legacy, scope)
- `<module-root>/CONSTITUTION.md` (if it exists, module DAG)
- `<module-root>/REQUIREMENTS.md` (RNs, open PENDs)
- `<module-root>/support/CHANGE_REQUESTS.md` (active CRs; fallback: root)
- `<module-root>/quality/PROPAGATION_STATUS.md` (pending stale entries; fallback: root)
- `<module-root>/meetings/` (clarify checkpoints, for open PENDs)
- Translation artifacts (in `specs/`): `DATA_MODEL.md`, `API_CONTRACTS.md`, `UI_SPEC.md`,
  `ARCHITECTURE.md`, `ACCEPTANCE_CRITERIA.md`
- Glossaries (in `glossaries/`): `DEV_GLOSSARY.md`, `BUSINESS_GLOSSARY.md`,
  `USER_GLOSSARY.md`, `GLOSSARY.md`
- Quality artifacts (in `quality/`): `TEST_STRATEGY.md`,
  `TRACEABILITY.md`, `VALIDATION_REPORT.md`; and `delivery/SCOPE_AGREEMENT.md`
- Support artifacts: `support/LEGACY_CONTEXT.md`, `DECISIONS.md` (root),
  `support/KNOWN_ERRORS.md`, `support/MIGRATION.md`

> **Fallback (IMP-011 transition):** when checking artifact existence,
> try the subfolder path first (e.g. `specs/DATA_MODEL.md`); if
> it does not exist, check the legacy path at the root (e.g. `DATA_MODEL.md`).
> Consider the artifact existing if it is in either location.

## Generates (downstream)

- By default, nothing — the output is textual, shown to the user.
- Optional (`--save`): `<module-root>/quality/NEXT_RECOMMENDATION.md` — records
  the recommendation for history and diff between runs (same pattern as
  the `--save` of `gm-progress`; IMP-026 convention). Without `--save`, the
  behavior remains identical to the original (no file written).

## Never edits

- No module artifact — with or without `--save`, the skill is read-only
  regarding artifacts; the only file it writes (with `--save`) is the
  `quality/NEXT_RECOMMENDATION.md` report itself.

## Tools

- `glob` (discover modules, list existing artifacts)
- `read` (read artifact content to detect PENDs, RNs, CRs, staleness)
- `grep` (count RNs in REQUIREMENTS.md, detect PEND-XXX)
- `question` (if multiple modules, ask which one to inspect)

## Error mode

`warn` — if something fails on read (e.g. a corrupted artifact), it reports
it but continues with the data it managed to read.

## Routing Algorithm

### Step 1 — Discover module(s)

Use `glob` to find directories containing `PROJECT_CHARTER.md`.
A **module** is any directory with this file at the root.

- If no module is found → recommend `gm-charter` and stop.
- If exactly 1 module → use it.
- If multiple modules → use `question` to ask which one to inspect.
  If the user does not specify, analyze all and show recommendations
  separated by module.

### Step 2 — Artifact map

For the selected module, check the existence of each artifact
(paths follow IMP-011; in pre-IMP-011 modules, also check
the fallback at the module root):

**Phase 0 — Intake & Governance:**
| Artifact | File | Generating skill |
|----------|------|------------------|
| Project Charter | `PROJECT_CHARTER.md` | `gm-charter` |
| Constitution | `CONSTITUTION.md` | `gm-init` |
| Legacy Context | `support/LEGACY_CONTEXT.md` | `gm-reverse` |
| Clarify checkpoints | `meetings/*.md` | `gm-clarify` |

**Phase 1 — Requirements & Scope:**
| Artifact | File | Generating skill |
|----------|------|------------------|
| Requirements | `REQUIREMENTS.md` | `gm-requirements` |
| Change Requests | `support/CHANGE_REQUESTS.md` | `gm-change-request` |
| Propagation Status | `quality/PROPAGATION_STATUS.md` | `gm-cr-propagation-guard` |
| Scope Agreement | `delivery/SCOPE_AGREEMENT.md` | `gm-scope` |
| Client Requirements | `delivery/CLIENT_REQUIREMENTS.md` | `gm-clientreq` |

**Phase 2 — Technical Translation (6 artifacts):**
| # | Artifact | File | Generating skill |
|---|----------|------|------------------|
| T1 | Data Model | `specs/DATA_MODEL.md` | `gm-datamodel` |
| T2 | API Contracts | `specs/API_CONTRACTS.md` | `gm-apicontracts` |
| T3 | UI Spec | `specs/UI_SPEC.md` | `gm-uispec` |
| T4 | Architecture | `specs/ARCHITECTURE.md` | `gm-arch` |
| T5 | Glossary | `glossaries/DEV_GLOSSARY.md`, `glossaries/BUSINESS_GLOSSARY.md`, `glossaries/USER_GLOSSARY.md`, or `glossaries/GLOSSARY.md` | `gm-glossary` |
| T6 | Acceptance Criteria | `specs/ACCEPTANCE_CRITERIA.md` | `gm-criteria` |

**Phase 3 — Quality & Delivery:**
| Artifact | File | Generating skill |
|----------|------|------------------|
| Test Strategy | `quality/TEST_STRATEGY.md` | `gm-teststrategy` |
| Traceability | `quality/TRACEABILITY.md` | `gm-traceability` |
| Validation Report | `quality/VALIDATION_REPORT.md` | `gm-validate` |
| Features (analysis + delivery) | `analysis/RN-NNN — <title>/` + `delivery/<group>/RN-NNN — <title> — Feature.md` | `gm-taskspec` |
| Figma Prompt | `specs/FIGMA_PROMPTS.md` or via Q7 | `gm-figma-prompt` |
| How-to guides | `docs/howto/*.md` | `gm-howto` |

**Support Documents:**
| Artifact | File | Generating skill |
|----------|------|------------------|
| Decisions | `DECISIONS.md` | side effect of several skills |
| Known Errors | `support/KNOWN_ERRORS.md` | `gm-known-error` |
| Migration | `support/MIGRATION.md` | `gm-migration` |

### Step 3 — Collect indicators

For each existing artifact, collect:

1. **PROJECT_CHARTER.md**:
   - `legado: true/false` — if true and no LEGACY_CONTEXT.md → gap
   - Project status (active/draft)

2. **REQUIREMENTS.md**:
   - RN count (via `grep` for `RN-\d{3}`)
   - Open PEND count (via `grep` for `**PEND-`, excluding
     `[resolved]` or `[blocked]`)
   - Whether open PENDs exist in `REQUIREMENTS.md §11`

3. **CHANGE_REQUESTS.md**:
   - CRs with status `approved` or `implemented` (which can generate staleness)
   - CRs with status `pending` (which need approval)

4. **PROPAGATION_STATUS.md**:
   - Entries in the ## Pending section (active artifacts and CRs w/ staleness)
   - Copy the stale artifacts listed (e.g. `DATA_MODEL`, `API_CONTRACTS`)

5. **Clarify checkpoints** (`meetings/*.md`):
   - Items with score < 70 or marked as PEND-XXX
   - Items with `[blocked]` after 3 attempts

6. **Translation artifacts (T1-T7)**:
   - For each artifact, whether it exists or not
   - If it exists, whether it contains referenced RNs (via grep for `RN-\d{3}`)

7. **Quality artifacts**:
   - `TEST_STRATEGY.md` — whether it exists
   - `SCOPE_AGREEMENT.md` — whether it exists
   - `TRACEABILITY.md`, `VALIDATION_REPORT.md` — whether they exist

### Step 4 — Generate recommendations

Evaluate the conditions below in priority order. Each true condition
generates one recommendation. Limit to 5 recommendations at most
(if there are more, show the 5 highest-priority ones).

#### Priority 1 — Active staleness (PROPAGATION_STATUS.md)

**Condition:** `PROPAGATION_STATUS.md` exists and has entries in the
"## Pending" section.

**Recommendation:** For each pending entry, generate an action recommending
the translation skill that covers the stale artifact.

**Format:** `1. 🔴 Run workflow-{skill} — {RN} stale in {artifact} since {date} (CR-XXX)`

**Example:**
```
1. 🔴 Run `gm-datamodel` — RN-020 stale in DATA_MODEL.md since 28/07/2026 (CR-002)
2. 🔴 Run `gm-apicontracts` — RN-021 stale in API_CONTRACTS.md since 28/07/2026 (CR-002)
```

If multiple stale entries reference the same artifact (e.g. two different
RNs stale in the same DATA_MODEL.md), group them into a single recommendation:
"Run `gm-datamodel` — 2 RNs stale (RN-020, RN-021)".

#### Priority 2 — Client pending item (open PEND-XXX)

**Condition:** `REQUIREMENTS.md` §11 has open PENDs (without `[resolved]`
or `[blocked]`), or clarify checkpoints have items with score < 70.

**Recommendation:** Suggest `gm-clarify` to resolve the pending items,
listing how many PENDs are open.

**Format:** `2. 🟡 Run gm-clarify — {N} PEND(s) open awaiting client response`

**Example:**
```
2. 🟡 Run `gm-clarify` — 3 PENDs open (PEND-001, PEND-004, PEND-005)
```

#### Priority 3 — Blockage after exhausted attempts

**Condition:** There are PENDs with `[blocked]` after 3 clarify attempts.

**Recommendation:** Suggest proceeding with `gm-requirements` despite the
pending item, with a blockage note.

**Format:** `3. 🟡 Run gm-requirements — {N} PEND(s) blocked after 3 attempts, proceed with note`

#### Priority 4 — Missing translation artifacts

**Condition:** `REQUIREMENTS.md` exists and contains RNs, but one or more
T1-T7 artifacts are missing.

For each missing artifact, check:
- Whether the artifact's prerequisites are satisfied (e.g. `gm-glossary`
  can run at any time).
- If the artifact does not apply to the project → do not recommend. To detect
  applicability, use conventions (e.g. a project declared "API-only"
  may skip `gm-uispec` — by default, all are applicable).

**Suggested order within this priority:** T1 → T2 → T3 → T4 → T5 → T6
(following the natural DAG order: model first, then contracts,
then UI, etc.).

**Format:** `4. 🟢 Run workflow-{skill} — {artifact} missing, {N} RNs in REQUIREMENTS.md`

**Example:**
```
4. 🟢 Run `gm-apicontracts` — API_CONTRACTS.md missing, 50 RNs in REQUIREMENTS.md
5. 🟢 Run `gm-uispec` — UI_SPEC.md missing, REQUIREMENTS.md already has UI RNs
```

#### Priority 5 — Features (analysis/ + delivery/) missing

**Condition:** `REQUIREMENTS.md` exists with confirmed RNs and there is no
feature in the module: no `RN-NNN — *` folder in `analysis/` and
no `RN-NNN — <title> — Feature.md` in `delivery/` (recursive glob;
legacy fallbacks — IMP-040 folder with 2 files, pre-IMP-040 flat,
`RN-*.md` IMP-034, `TASKS*.md` — count as existing coverage).

**Recommendation:** Suggest `gm-taskspec` — generate the analysis
(`analysis/RN-NNN — <title>/`) + the feature file
(`delivery/<group>/RN-NNN — <title> — Feature.md` — IMP-092/093) per
anchor RN. Missing translation specs do not block (the skill marks the
affected tasks as "subject to review").

**Format:** `5. 🟢 Run gm-taskspec — {N} RNs in REQUIREMENTS.md without a feature in analysis/ + delivery/`

#### Priority 6 — Quality artifacts

**Condition:** At least T1 (DATA_MODEL), T2 (API_CONTRACTS), T3 (UI_SPEC)
and T7 (ACCEPTANCE_CRITERIA) exist (Q1 prerequisites).

**Recommendation:** Suggest `gm-teststrategy` if `TEST_STRATEGY.md`
is missing.

**Format:** `6. 🟢 Run gm-teststrategy — T1/T2/T3/T7 prerequisites present, TEST_STRATEGY.md missing`

#### Priority 7 — Support documents

**Condition:**
- `LEGACY_CONTEXT.md` indicates migration and `MIGRATION.md` is missing → suggest
  `gm-migration`
- `SCOPE_AGREEMENT.md` is missing and requirements are mature → suggest
  `gm-scope`
- `CLIENT_REQUIREMENTS.md` is missing and `REQUIREMENTS.md` exists → suggest
  `gm-clientreq`

**Format:** `7. 🔵 Run gm-migration — LEGACY_CONTEXT.md indicates migration, MIGRATION.md missing`

#### Priority 8 — Validation and Governance

**Condition:**
- `TRACEABILITY.md` is missing and multiple translation artifacts exist →
  suggest `gm-traceability`
- `VALIDATION_REPORT.md` never generated and several artifacts ready →
  suggest `gm-validate`

**Format:** `8. ⚪ Run gm-traceability — 4 translation artifacts generated, traceability matrix missing`

### Step 5 — Assemble output

Combine the recommendations in priority order (1 = highest).
Limit to **5 items**. If there are more than 5, show the first 5
plus a note: `"+ {N} additional recommendations. Run gm-next again after resolving the above."`

If **no recommendation** is generated (all artifacts exist,
no staleness, no open PENDs):

```
Nothing pending for module <name>.

✓ PROJECT_CHARTER.md — ok
✓ CONSTITUTION.md — ok
✓ REQUIREMENTS.md — {N} RNs, no open PENDs
✓ PROPAGATION_STATUS.md — no pending entries
✓ All translation artifacts (T1-T7) generated
✓ TEST_STRATEGY.md — ok
```

## Commit format

Not applicable — read-only skill, never writes files or generates a commit.

## Edge Cases

### Newly created project (only PROJECT_CHARTER.md)

Single recommendation: `gm-init` (to generate CONSTITUTION.md and structure),
then `gm-clarify` + `gm-requirements` in sequence.

```
1. 🟢 Run `gm-init` — CONSTITUTION.md missing, module without DAG structure
2. 🟢 Run `gm-clarify` — next step after CONSTITUTION.md is ready
```

### All artifacts complete

Do not invent an artificial recommendation. Show the "all ok" summary and
stop. If there are recently implemented CRs, suggest running
`gm-cr-propagation-guard` to check whether anything became stale. Before
declaring "all ok", confirm that the confirmed RNs have a corresponding
feature (`analysis/` + `delivery/`) — otherwise Priority 5
applies.

### Non-applicable translation artifact

If an artifact does not apply to the module (e.g. `gm-uispec` for an
API-only project, `gm-glossary` for an already-glossed module), do not
suggest it. To detect:

1. If the project directory is backend-only by declaration
   (`PROJECT_CHARTER.md` may contain an annotation like `ui: false` in
   the front matter — if absent, assume UI is applicable).
2. If the artifact already exists and contains RNs → already done, do not suggest it again.
3. If `meetings/` contains a checkpoint that explicitly says "no UI" →
   do not suggest.
4. For GLOSSARY: if at least one of the files
   (`DEV_GLOSSARY.md`, `BUSINESS_GLOSSARY.md`, `USER_GLOSSARY.md` or
   `GLOSSARY.md`) exists, consider T5 complete.

### Multiple pending items of different types

If there are stale entries AND open PENDs AND missing artifacts, list all
of them respecting the priority order. E.g.:

```
1. 🔴 Run `gm-datamodel` — RN-020 stale in DATA_MODEL.md (CR-002)
2. 🟡 Run `gm-clarify` — 3 open PENDs (PEND-001, PEND-004)
3. 🟢 Run `gm-apicontracts` — API_CONTRACTS.md missing, 50 RNs
4. 🟢 Run `gm-uispec` — UI_SPEC.md missing
5. 🔵 Run `gm-scope` — SCOPE_AGREEMENT.md missing
```

### REQUIREMENTS.md without RNs yet

If REQUIREMENTS.md exists but contains no RNs (only scope, actors),
do not suggest translation artifacts — the source is not mature yet.
Suggest `gm-requirements` to populate RNs first.

### Module with legacy but LEGACY_CONTEXT.md already generated

If `legado: true` and `LEGACY_CONTEXT.md` exists, do not suggest it again.
Move on to the Phase 1 or 2 recommendations according to the state.

### CHANGE_REQUESTS.md with pending but not approved CRs

CRs in `pending` do not trigger staleness. If there are no other
indicators, just record that there are CRs awaiting approval.

## Workflow

1. Discover module(s) with PROJECT_CHARTER.md (Step 1).
2. If multiple, ask the user which one to inspect.
3. For the selected module, build the artifact map (Step 2).
4. Collect indicators by reading each existing artifact (Step 3).
5. Generate recommendations by evaluating the conditions in priority order (Step 4).
6. Assemble the output with at most 5 items (Step 5).
7. Show the result to the user.
8. If `--save` was requested, record the recommendation in
   `<module-root>/quality/NEXT_RECOMMENDATION.md` (template below),
   creating the `quality/` directory if needed.

## Output format

```text
═══ gm-next — <module-name> ═══

1. 🔴 Run `gm-datamodel` — RN-020 stale in DATA_MODEL.md (CR-002)
   Since 28/07/2026. Regenerate DATA_MODEL.md reflecting the RN-020 change.

2. 🟡 Run `gm-clarify` — 2 open PENDs (PEND-001, PEND-005)
   Awaiting client response on: naming contradiction.

3. 🟢 Run `gm-apicontracts` — API_CONTRACTS.md missing
   REQUIREMENTS.md has 50 RNs, none referenced in API contracts yet.

4. 🟢 Run `gm-uispec` — UI_SPEC.md missing
   REQUIREMENTS.md has UI sections (screens, flows) not yet specified.

5. 🔵 Run `gm-teststrategy` — T1/T2/T3/T7 prerequisites complete
   DATA_MODEL, API_CONTRACTS, UI_SPEC and ACCEPTANCE_CRITERIA exist.

Tip: run each skill in the order above. After resolving the 🔴 items,
run gm-next again to see the next recommendations.
```

**Icon legend:**
| Icon | Meaning |
|------|---------|
| 🔴 | Staleness — active drift between requirement and artifact |
| 🟡 | Client pending item — awaiting external response |
| 🟢 | Natural next step of the DAG |
| 🔵 | Support or governance document |
| ⚪ | Validation / quality |

## Template — NEXT_RECOMMENDATION.md (for --save)

```yaml
---
project: <NAME>
module: next-recommendation
audience: [technical]
status: draft
generated_at: "YYYY-MM-DDTHH:mm:ssZ"
---
```

```markdown
# workflow Next Recommendation — <module-name>

> **Generated at:** DD/MM/YYYY HH:MM

## Recommendation

| # | Priority | Skill | Reason |
|---|----------|-------|--------|
| 1 | 🟢 | gm-datamodel | DATA_MODEL.md missing, 3 RNs in REQUIREMENTS.md |

## Analyzed State

- <key-indicators: RNs, open PENDs, staleness, missing artifacts>
```

## Query examples

### Single module

```text
Found 1 module: vaccination/
```

### Multiple modules (asks the user)

```
Found 3 modules with PROJECT_CHARTER.md:
1. vaccination/ (active — 50 RNs, 4 CRs, 1 stale)
2. blockers/ (draft — scope defined, no RNs yet)
3. gta/ (draft — only PROJECT_CHARTER.md)

Which module should I inspect?
```

## Deterministic complement — MCP `gm_next`

This skill is the **usage contract** of the deterministic MCP tool `gm_next`
(served by `golmet mcp`): the tool covers the deterministic reading of the
state and the scored recommendation; this skill guides the agent in
reasoning about the state and complements the cases that require judgment
(ambiguous drift, artifacts outside the DAG, pending client decisions).
Prefer the tool for the fast, deterministic answer.

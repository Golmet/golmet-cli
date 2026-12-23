---
name: gm-agent-health-monitor
description: >-
   Health monitor of the workflow components: registered subagents, skills with errors, orphan artifacts, staleness, propagation status, checklists, the AGENTS.md lazy index and PERMISSIONS.md coherence. Absolute read-only; the module report is committable, the root one is ephemeral.
requires: [file, glob, grep, ask, shell]
---

# gm-agent-health-monitor — Agents Health Monitor

Checks the integrity of the pipeline ecosystem: registered subagents,
skills with errors, orphan artifacts, staleness and propagation status.
Generates a health report usable for preventive maintenance.

**Differentiation:**

| Check | Scope |
|-------|--------|
| `gm-validate` | Document DAG integrity (RNs → downstreams) |
| `gm-progress` | Pipeline progress (coverage, drift, pending items) |
| `gm-agent-health-monitor` | Workflow component health (agents, skills, artifacts) |

## References

- Subagents and skills: `<config>/agents/*.md`, `<config>/skills/*/SKILL.md`
- PROPAGATION_STATUS.md: `quality/PROPAGATION_STATUS.md`
- TRACEABILITY.md: `quality/TRACEABILITY.md`

## Path resolution

Module artifacts follow the subfolder structure:

- **Root:** PROJECT_CHARTER.md, CONSTITUTION.md, REQUIREMENTS.md, DECISIONS.md, CHANGELOG.md
- **`specs/`:** DATA_MODEL.md, API_CONTRACTS.md, ERROR_CATALOG.md, UI_SPEC.md, ARCHITECTURE.md, SECURITY.md, ACCEPTANCE_CRITERIA.md, USER_STORIES.md, US<NNN>.md, FIGMA_PROMPTS.md, COMPLIANCE.md
- **`quality/`:** TEST_STRATEGY.md, DEFINITION_OF_DONE.md, TRACEABILITY.md, VALIDATION_REPORT.md, PROPAGATION_STATUS.md, PROGRESS_REPORT.md
- **`delivery/`:** TASKS.md, TASKS_*.md, SCOPE_AGREEMENT.md, CLIENT_REQUIREMENTS.md, CLIENT_REPORT_*.md, HANDOVER_LOG.md
- **`support/`:** LEGACY_CONTEXT.md, KNOWN_ERRORS.md, MIGRATION.md, CHANGE_REQUESTS.md
- **`glossaries/`:** DEV_GLOSSARY.md, BUSINESS_GLOSSARY.md, USER_GLOSSARY.md, GLOSSARY.md
- **`docs/`:** howto/*.md and auxiliary documents
- **`meetings/`, `contracts/`:** checkpoints (the product workspace keeps `meetings/`; the organization container writes to the kit's working zone — `.golmet/meetings/`, METHODOLOGY §2.3/M19)

**Fallback rule (transition):** when **READING** an artifact, check the
new path first; if it does not exist, use the legacy path at the module
root. When **WRITING/GENERATING**, always use the new path. Modules not
yet migrated remain readable during the transition.

## Reads (upstream)

- `<config>/agents/*.md` (registered subagents and primary agents)
- `<config>/skills/*/SKILL.md` (registered skills)
- `<config>/CHECKLISTS.md` (check F criteria)
- `<config>/PERMISSIONS.md` (check H)
- `<config>/AGENTS.md` + `<config>/rules/*.md` (check G)
- `<module>/<project>/quality/PROPAGATION_STATUS.md` (if it exists)
- `<module>/<project>/quality/TRACEABILITY.md` (if it exists)
- `<module>/<project>/` — all artifacts (for staleness and integrity checks)
- Boilerplate registries in the engine config: `packs/<id>/rules/stack-templates.yaml` (org, pack-first) and `profile/stack-templates.yaml` (kit fallback) — Check J
- DAG artifacts (specs/, quality/, delivery/, support/, glossaries/, docs/)

## Generates (downstream)

- `<module>/<project>/quality/AGENT_HEALTH_REPORT_<yyyy-MM-dd-hh:mm>.md`
  or at the workspace root if no module is in context

**Persistence policy (FULL):**

| Report scope | Destination | Commit? |
|---|---|---|
| **Module** health (formal gate) | module `quality/` | ✅ committable — product audit evidence (VALIDATION_REPORT standard) |
| **Workflow config** or **cross-module** health | workspace root / config | ❌ **ephemeral — NEVER commit** |

Root/workspace reports are regenerable snapshots that age with every
pipeline evolution (actionable content is distilled into the workflow
improvement record — versioned source; trend = scan history;
current state = deterministic config scan). When generating a root
report, deliver it in the session and flag it as ephemeral.

## Never edits

- No artifact, no agent, no skill. **Absolutely read-only.**

## Capabilities

- `glob` (list agents, skills, module artifacts)
- `file` (read metadata, PROPAGATION_STATUS, TRACEABILITY, artifacts)
- `grep` (search for parse errors, broken references)
- `ask` (ask which module to analyze when there are multiple — Step 1)
- `shell` (READ-ONLY): deterministic config scan (Step 0 pre-scan)

## Error mode

`warn` — if any component cannot be evaluated (e.g. a missing artifact),
include it in the report as "not evaluated" instead of failing. The report
must be generated even with partial data.

## Commit format

Only for **module** reports in `quality/` (FULL policy — the
root/workspace report is ephemeral, no commit):

```
docs(governance): add agent health report <timestamp>
```

## Algorithm

### Step 0 - Deterministic config pre-scan

Run the deterministic sweeps absorbed by the `golmet` kit and consume
their findings (the retired `gm-scan.mjs config` and the `golmet scan
config` command no longer exist):

```
golmet lint             # structural sweep L1-L15 (or the MCP gm_lint)
golmet doctor           # kit health checklist (or the MCP gm_doctor)
```

- Findings carry `severity` (`error|warning` — lowercase, kit-wide
  vocabulary) per check with an actionable `fix` — fold into the report
  as evidence; reassess context before escalating (the engine delivers
  candidates, not verdicts: e.g. a documented default path or a
  legitimate marker in a template are not violations).
- Semantic rules that remain yours: `description` quality (real
  triggers), ARCHITECTURE.md views drift vs the registry, staleness of
  module artifacts and PROPAGATION_STATUS.
- `error`-severity findings are the publishing gate (exit 2; warnings
  are advisory unless `lint --strict`).

### Step 1 — Discover module

Use `glob` to find directories with `PROJECT_CHARTER.md`.

- If none → generate the report at the workspace root (no module context).
- If 1 → use it.
- If multiple → `ask` which module to analyze (or "all").

### Step 2 — Check A: Registered Subagents

1. Use `glob` on `<config>/agents/*.md` to list all
   registered subagents.
2. For each subagent, read the front matter and check:
   - `name` present and valid
   - `description` present
   - `permission` defined and coherent with the role
3. Check for subagents referenced in primary agents that do not
   exist as files (broken reference).
4. Read the `registry` and validate, for each subagent, `owner`, `available_to`
   and the compatibility between the legacy registration and `owner`.
5. Check that every delegate of a primary is present in `available_to`.
6. Check that the primary→subagent edges in ARCHITECTURE.md are
   coherent with the registry (delegates ∪ available_to) —
   views drift = ⚠️.

### Step 3 — Check B: Skills with Errors

1. Use `glob` on `<config>/skills/*/SKILL.md` to list skills.
2. For each skill, check:
   - `name` == folder name (convention)
   - `description` present and not empty
   - Required sections present: `## Capabilities`/`## Tools`,
     `## Error mode`, `## Algorithm`/`## Workflow`
3. Search for common error patterns (case-insensitive): `TODO`, `FIXME`, `PLACEHOLDER`,
   `<description>`, `[NOT IMPLEMENTED]` in the body.

### Step 4 - Check C: Orphan Artifacts

1. List all artifacts in the module (subfolder structure).
2. For each artifact, check whether it is referenced by at least one
   other artifact (using `grep`).
3. Artifacts referenced by no one are "orphans".
4. **Temporary files in the container's `.golmet/` zone (escape valve —
   METHODOLOGY §2.3):** a file in `.golmet/` showing signs of earned function
   (structured content, stable name, cited by other artifacts) →
   suggest to the operator its **promotion to canonical structure** via
   the corresponding canonical writer (`gm-datamodel` specs ·
   `gm-rule-keeper` rules · `gm-doc` documentation); without signs, it
   stays temporary and dies ignored by Git.

### Step 5 — Check D: Artifact Staleness

1. For each artifact, check the last modification date
   (`git log -1 --format=%ai -- <file>` if in Git).
2. Classify by age:
   - < 7 days → ✅ Fresh
   - 7-30 days → ⚠️ Stale
   - > 30 days → ❌ Very stale

### Step 6 — Check E: Propagation Status

1. Read `quality/PROPAGATION_STATUS.md` (if it exists).
2. Count pending entries (approved CRs with no reflection).
3. Check for old CRs (> 7 days) still pending.

### Step 7 — Check F: CHECKLISTS.md Compliance

Automatically execute the verifiable items of the config checklists
against each component:

**For each skill:**
1. Front matter: `name` == folder, lowercase-hyphen, ≤ 64; `description`
   with triggers; forbidden field `tools:` absent
2. Required sections present (Reads/Generates/Never edits/Capabilities/Error
   mode/Algorithm or Workflow/Edge Cases)
3. Paths in the Reads section (subfolder first, root fallback)

**For each subagent (mode: subagent):**
4. `name` matches the file, ≤ 64 chars; `mode: subagent`; temp 0.1/0.2
5. Forbidden field `tools:` absent; `permission:` present
6. `edit`/`write` never broad `allow` (deny/ask/restricted)
7. **Portability:** no absolute machine path in the front
   matter (`C:/...`, `D:/...` patterns with user/system → violation)
8. **Skill references:** for each skill cited in the file (skills
   table, Reads section, Capabilities, Algorithm/Workflow) — from
   subagents AND primary agents:
   - Does the skill folder exist? **No** → is the citation
     qualified as conditional ("when it exists in the
     project", "(if it exists)")? Yes → ⚠️ record it as an
     external dependency; no → ❌ orphan reference
   - Exists but is NOT registered in the registry? → ❌ unregistered
   - In the registry but the folder does not exist (or vice versa)? → ❌ drift
8b. **Tool/MCP references — capabilities scope:** for each
    component (skills, subagents AND primary agents), extract the tools/MCP
    cited in the body and check:
    - Cited tool does not exist in the current session's catalog nor is
      configured → ⚠️
      **non-blocking**
      finding in the pending references section.
    - Tool is a **hard-dependency** of the flow without an availability
      guard (no documented fallback clause) → ⚠️ non-blocking finding.
    - Cited tool with documented guard/fallback or marked as optional
      → ✅.
    Note: textual check — compare against the capabilities actually
    available in the session where the report runs and record that context.

**For each primary (mode: primary):**
9. No `name:` field; `temperature: 0.3`; broad permission; sections
   (Identity, Precedence, Subagents, Routing, Behavior)

**Front matter structural integrity — cross-cutting to every agent and SKILL.md:**

10. **Intact delimiters:** the file's 1st line must be exactly
    `---` and there must be a closing line exactly `---` after the YAML
    block (before any content). Malformed (` --`, `—`, trailing
    space, missing) = ❌ FINDING **critical** (not warning): the
    engine parser silently discards the ENTIRE front matter — `permission:`,
    `mode` and `temperature` fall back to the runtime defaults, with no
    error at all.
    Documented real case: ` --` at the end of a primary's
    front matter knocked out the agent's `ask: allow`.
10b. **BOM at the start of the file:** the file must NOT start with a
    UTF-8 BOM (`EF BB BF` / U+FEFF) — the first readable byte must be the
    `---` of the front matter. BOM present = FINDING **critical** (same
    class: the parser may not recognize the `---` with BOM as a delimiter
    and silently discard the front matter). Documented real case: the 3
    primaries were rewritten by the runtime with a BOM during a
    skill installation. Cheap check: read the first 3 bytes.
11. **Parseable YAML:** the block between delimiters must have a consistent
    `key: value` structure — tabs, broken indentation or a bare key
    without a value where a mapping is expected = ❌ FINDING.
12. **Declared permissions (agents):** the `permission:` block must exist
    inside the delimiters, with the component's expected keys. Remember:
    checks 1-9 above read the FILE and may look compliant even
    when the runtime discards the front matter — checks 10-12 are what
    make the defect DETECTABLE in the text.
13. **Runtime confirmation (definitive proof, when available):**
    the engine's debug command for the agent — if the JSON's
    `prompt` field starts with the raw YAML (`---...`), the front
    matter was NOT parsed; if
    `mode` or `temperature` in the JSON diverge from what the file declares, same.
    Record as ❌ confirmed at runtime (applies only to
    loadable agents).

**Non-automatable items** (content quality, smoke test) stay
as "human review" in the report.

Output: table per component — ✅ compliant | ⚠️ item with an exception to
justify | ❌ violation.

### Step 7b — Check G: Global AGENTS.md lazy index

1. Read the global AGENTS.md and extract the entries of the
   "References Index — lazy loading" index (pattern: `` `profile/<file>.md` ``).
2. For each entry, check that the file exists in `profile/` →
   **broken reference = ❌**.
3. For each file in `profile/`, check that it is referenced in the
   index → orphan file = ⚠️ (it will never be loaded).
4. Check the "Convention Hierarchy" section → missing = ❌.
5. Global AGENTS.md size: > 60 lines = ⚠️ (ceiling: 40;
   absorbs local block variation).
6. Local block markers present (setup compat) → missing = ⚠️.

Output: entry ↔ file ↔ status table + line count.

### Step 7c — Check H: front matter ↔ PERMISSIONS.md coherence

1. Read `PERMISSIONS.md` (agent × permission matrix with justification and status).
2. For each agent, extract the `permission:` block from the front matter and compare
   with the matrix's corresponding row.
3. Divergence = finding:
   - `error` severity if the front matter is MORE restrictive than the
     documented matrix (stale matrix) OR if the matrix is MORE restrictive
     than the front matter (a real permission escaping the documented least privilege);
   - `warning` severity if it is only a note/justification divergence.
4. Missing `PERMISSIONS.md` = ⚠️ (matrix not maintained — create it via
   gm-workflow-improver).
5. Fix: update the matrix OR the front matter via gm-workflow-improver —
   never "fix" the matrix to reflect broad allow without justification.

### Step 7d — Check I: Structural sweep (`gm_lint`)

Structural sweep of the config/pack via the `gm_lint` tool (or CLI
`golmet lint --workspace .`): dead refs (L1), orphans (L3), stale manifest
(L4), off-pattern names (L5), ghost components (L6), canonical
structure (L7) and definitive↔template conformance (L8).

- **When:** run after structural changes (renaming/moving/deleting
  files, model death) and include the result in the health report.
- **User triggers:** "check for inconsistencies", "is everything
  structurally in order?" — any request along these lines runs the lint.
- **Fix:** the lint FLAGS it, the monitor fixes what is trivial
  (dead paths, kebab-case renames, stale manifest entries);
  decisions (deleting an orphan with data, widening an allowlist) → operator.
- Findings enter the health section of the report with severity + remediation.

### Step 7e — Check J: Boilerplate drift (stack-templates registry)

Agentic/optional check — compares each `ref` declared in the boilerplate
registries with the actual tags of the boilerplate repos. Without
authenticated `gh` → declare **"N/A — no gh"** in the report (never blocks).

1. Locate the registries in the engine config: `packs/<id>/rules/stack-templates.yaml`
   (org — pack-first) and `profile/stack-templates.yaml` (kit fallback).
   None existing → "Not evaluated — no boilerplate registry".
2. For each template with non-null `boilerplate` **AND** a declared `ref`:
   - Resolve `<org>/<repo>` from `boilerplate_org` (client-profile,
     IMP-105) + the `boilerplate` field value.
   - Compare the `ref` with the repo's tags:
     `gh api repos/<org>/<repo>/tags --jq '.[].name'`.
   - `ref` ≠ latest tag (semver) = ⚠️ **DRIFT** — remediation:
     "update the `ref` in the pack's `rules/stack-templates.yaml` +
     `golmet pack publish`; the team updates with `golmet pack update`".
   - Declared `ref` NONEXISTENT among the tags = ❌ (the deterministic
     clone of `gm-stack-boilerplate` will fail — create the tag or remove the field).
   - Template without `ref` = ✅ by definition (HEAD/main is the declared
     behavior — no conceivable drift).
3. Report per registry: N refs OK / N drift / N nonexistent refs / N skip
   (no gh), with the `repo ↔ ref ↔ latest tag` pair of the drifts.

### Step 8 — Assemble and save report

Combine the 10 checks (A-J) into a single report with an executive summary,
detailed sections and recommendations. Save to
`<module>/<project>/quality/AGENT_HEALTH_REPORT_<timestamp>.md`.

## Template — AGENT_HEALTH_REPORT_<timestamp>.md

```yaml
---
project: <MODULE_NAME>
module: agent-health-report
audience: [governance, technical]
status: draft
generated_at: "YYYY-MM-DDTHH:mm:ssZ"
---
```

```markdown
# Agent Health Report — <module-name>

> **Generated at:** DD/MM/YYYY HH:MM
> **Overall Result:** ✅ Healthy | ⚠️ Attention needed | ❌ Critical

---

## Summary

| Check | Status | Details |
|-------------|--------|----------|
| A. Subagents | ✅/⚠️/❌ | N/N/N |
| B. Skills | ✅/⚠️/❌ | N/N/N |
| C. Orphan Artifacts | ✅/⚠️/❌ | N orphans |
| D. Staleness | ✅/⚠️/❌ | N stale |
| E. Propagation | ✅/⚠️/❌ | N pending |
| F. Compliance (checklists) | ✅/⚠️/❌ | N compliant / N violations |
| G. Lazy index (AGENTS.md) | ✅/⚠️/❌ | N refs OK / N broken |
| H. PERMISSIONS.md coherence | ✅/⚠️/❌ | N coherent / N divergences |
| I. Structural lint (gm_lint) | ✅/⚠️/❌ | N findings by severity |
| J. Boilerplate drift | ✅/⚠️/❌/N/A | N refs OK / N drift / N skip |

---

## A. Registered Subagents

| Subagent | Name | Description | Permission | Status |
|----------|------|-------------|------------|--------|

**Broken references:** <list or "none">

---

## B. Skills

| Skill | Front Matter | Sections | Placeholders | Status |
|-------|-------------|--------|--------------|--------|

**Skills with problems:** <detailed list>

---

## C. Module Artifacts

| Artifact | Exists | Referenced | Last updated | Staleness |
|----------|--------|-------------|--------------------|-----------|

**Orphan artifacts:** <list>

---

## D. Staleness

| Band | Count | Artifacts |
|-------|-----------|-----------|
| ✅ < 7d | N | <list> |
| ⚠️ 7-30d | N | <list> |
| ❌ > 30d | N | <list> |

---

## E. Propagation Status

<if PROPAGATION_STATUS.md exists, list pending entries;
otherwise, "Not evaluated — PROPAGATION_STATUS.md not found">

---

## F. CHECKLISTS.md Compliance

| Component | Type | Front Matter | Permissions | Portability | Sections | Registry | Status |
|------------|------|--------------|------------|---------------|--------|----------|--------|

**Violations:** <list with component, checklist item, what to fix>
**Pending tool/MCP refs (non-blocking):** <list or "none">
**Non-automatable (human review):** <list>

---

## G. Global AGENTS.md lazy index

| Index entry | File exists | Size | Status |
|-------------------|----------------|---------|--------|

**Broken references:** <list or "none">
**Orphan rules/ files:** <list or "none">
**Global AGENTS.md:** <N> lines (ceiling: 40 + local blocks; ⚠️ if > 60)

---

## H. PERMISSIONS.md Coherence

| Agent | Front matter | Matrix | Status |
|-------|--------------|--------|--------|

**Divergences:** <list or "none">

## Recommendations

1. <suggested action 1>
2. <suggested action 2>
3. <suggested action 3>
```

## Edge Cases

- **No module found:** generate a generic report with only
  checks A and B (workspace agents and skills).
- **Module pre-subfolder structure:** check artifacts at the root
  and note in the report that the module has not been migrated yet.
- **Check D without Git:** skip the date-based staleness check
  and mark it "Not evaluated — no Git access".
- **Partial data:** generate the report even with incomplete checks.
  Each non-evaluated check is marked "N/A".
- **Previous report exists:** do not overwrite — generate a new one with
  a different timestamp (allows diffing between runs).

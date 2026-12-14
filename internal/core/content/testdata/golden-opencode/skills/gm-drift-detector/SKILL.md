---
name: gm-drift-detector
description: >-
   Quality drift detector: measures the temporal trend of artifacts (size, RN coverage, broken IDs, format, staleness) against a 3-measurement baseline and generates a DRIFT_REPORT with a 0-100 score per artifact.
requires: [file, glob, grep, write]
---


# gm-drift-detector — Quality Drift Detector

Detects temporal degradation in the quality of pipeline artifacts by comparing
the current state with a previous baseline. It measures *trend* — artifacts
getting shorter, losing RN coverage, drifting away from templates.

**Differentiation:**

| Check | Scope | Timing |
|-------|--------|---------|
| `gm-validate` | Point-in-time DAG integrity (RNs without downstream, broken IDs) | After technical translation |
| `gm-progress` | Pipeline progress (coverage, current phase) | Status meeting |
| `gm-drift-detector` | Temporal quality trend (baseline → current) | Periodically, before deliveries |

## References

- Document graph: `CONSTITUTION.md §4`
- Artifact structure: module folder map

## Path resolution

Module artifacts follow the subfolder structure:

- **Root:** PROJECT_CHARTER.md, CONSTITUTION.md, REQUIREMENTS.md, DECISIONS.md, CHANGELOG.md
- **`specs/`:** DATA_MODEL.md, API_CONTRACTS.md, ERROR_CATALOG.md, UI_SPEC.md, ARCHITECTURE.md, SECURITY.md, ACCEPTANCE_CRITERIA.md, USER_STORIES.md, US<NNN>.md, FIGMA_PROMPTS.md, COMPLIANCE.md
- **`quality/`:** TEST_STRATEGY.md, DEFINITION_OF_DONE.md, TRACEABILITY.md, VALIDATION_REPORT.md, PROPAGATION_STATUS.md, PROGRESS_REPORT.md
- **`delivery/`:** TASKS.md, TASKS_*.md, SCOPE_AGREEMENT.md, CLIENT_REQUIREMENTS.md, CLIENT_REPORT_*.md, HANDOVER_LOG.md
- **`support/`:** LEGACY_CONTEXT.md, KNOWN_ERRORS.md, MIGRATION.md, CHANGE_REQUESTS.md
- **`glossaries/`:** DEV_GLOSSARY.md, BUSINESS_GLOSSARY.md, USER_GLOSSARY.md, GLOSSARY.md
- **`docs/`:** howto/*.md and auxiliary documents
- **`meetings/`, `contracts/`:** checkpoints (unchanged)

**Fallback rule (transition):** when **READING** an artifact, check the
new path first; if it does not exist, use the legacy path at the module root. When
**WRITING/GENERATING**, always use the new path. Modules not yet migrated
remain readable during the transition.

## Reads (upstream)

- `<module>/<project>/` — all artifacts (root + specs/ + quality/ + delivery/ + support/ + glossaries/)
- `<module>/<project>/quality/DRIFT_BASELINE.md` (previous baseline, if it exists)

## Generates (downstream)

- `<module>/<project>/quality/DRIFT_REPORT_<yyyy-MM-dd-hh:mm>.md`
- `<module>/<project>/quality/DRIFT_BASELINE.md` (updates the baseline for future comparisons)

## Never edits

- Technical artifacts (DATA_MODEL, API_CONTRACTS, UI_SPEC, ARCHITECTURE, SECURITY)
- Requirements artifacts (REQUIREMENTS.md, DECISIONS.md)
- Quality artifacts (TRACEABILITY, VALIDATION_REPORT, PROPAGATION_STATUS)
- Delivery artifacts (TASKS, SCOPE_AGREEMENT, CLIENT_REQUIREMENTS)

## Capabilities

- `glob` (list module artifacts, check the baseline)
- `file` (read artifacts to measure metrics, read the previous baseline)
- `grep` (search RN-XXX IDs, cross-references, template patterns)
- `write` (write the DRIFT_REPORT and update the DRIFT_BASELINE)

## Error mode

`warn` — if the baseline does not exist, compare against a "zero"
baseline (no history) and generate the report as the initial baseline. Do not block
execution.

## Commit format

```
docs(governance): add drift report <timestamp>
```

## Algorithm

### Step 1 — Discover module

Use `glob` to find directories with `PROJECT_CHARTER.md`.

- If none → "No module found. Inform the module path."
- If 1 → use it.
- If multiple → `ask` to ask which module to analyze.

### Step 2 — Load the previous baseline

1. Check whether `<module>/<project>/quality/DRIFT_BASELINE.md` exists.
2. If it exists, read it and extract the baseline metrics (size, coverage,
   error counts, timestamps).
3. If it does not exist, mark it as the "inaugural baseline" — the first run
   establishes the baseline without comparison.

### Step 3 — Compute current metrics

For each relevant artifact (exclude CHANGELOG.md, CONSTITUTION.md):

#### Metric 1: Size (lines)

Count the number of lines in the artifact. Compare with the baseline:
- Decrease > 20% → 🔴 negative drift (artifact shrinking)
- Decrease 10-20% → 🟡 light drift
- Stable or growing → ✅ ok

#### Metric 2: RN coverage

Search the artifact for references to `RN-XXX`. Count how many unique RNs
are referenced. Compare with the baseline:
- Decrease > 10% → 🔴 negative drift (losing coverage)
- Decrease 5-10% → 🟡 light drift
- Stable or growing → ✅ ok

**Applicable artifacts:** DATA_MODEL, API_CONTRACTS, UI_SPEC,
ACCEPTANCE_CRITERIA, USER_STORIES, TRACEABILITY.

#### Metric 3: Broken IDs

Search the artifact for `RN-XXX`, `PEND-XXX`, `DEC-XXX`, `CR-XXX`.
Check that each referenced ID exists in the source document
(REQUIREMENTS.md, DECISIONS.md, CHANGE_REQUESTS.md).

Compare with the baseline:
- Increase in broken IDs → 🔴 negative drift
- Decrease → ✅ improvement
- Stable → ✅ ok

#### Metric 4: Format/Structure

Check that the artifact follows the standard template:
- Presence of YAML front matter (`---`)
- Presence of mandatory sections (varies per artifact)
- Absence of placeholders (`TODO`, `FIXME`, `<description>`, `[NOT IMPLEMENTED]`)

Compare with the baseline:
- More placeholders than the baseline → 🔴 negative drift
- Fewer placeholders → ✅ improvement
- Stable → ✅ ok

#### Metric 5: Update Frequency

If the module is in Git, check the date of the last modification
of each artifact via `git log -1 --format=%ai -- <file>`.

Classify:
- Updated in the last 7 days → ✅
- 7-30 days without update → 🟡 (stale)
- > 30 days → 🔴 (very stale)

Compare with the baseline (if available): if an artifact that was "fresh"
is now "stale" → drift.

### Step 4 — Compute the drift score

For each artifact, compute the **drift score** (0-100):

- Each 🔴 metric = 25 drift points
- Each 🟡 metric = 10 drift points
- Each ✅ metric = 0 points

**Artifact drift score** = sum of points (max 100).

Classification:
- 0 → ✅ No drift
- 1-25 → 🟡 Light drift
- 26-50 → 🟠 Moderate drift
- 51-75 → 🔴 Severe drift
- 76-100 → ❌ Critical drift

**Global drift score** = average of the artifact drift scores.

### Step 5 — Generate report

Assemble the report from the template below. Include an executive summary with
the global drift score, a per-artifact table, the metric breakdown,
the trend compared to the baseline and recommended actions.

### Step 6 — Update the baseline

Save the current metrics as the new baseline in
`<module>/<project>/quality/DRIFT_BASELINE.md`. Keep the last
3 baselines for trend analysis.

## Template — DRIFT_REPORT_<timestamp>.md

```yaml
---
project: <MODULE_NAME>
module: drift-report
audience: [governance, technical]
status: draft
generated_at: "YYYY-MM-DDTHH:mm:ssZ"
baseline_date: "YYYY-MM-DD" or "inaugural baseline"
---
```

```markdown
# Drift Report — <module-name>

> **Generated at:** DD/MM/YYYY HH:MM
> **Baseline:** DD/MM/YYYY (or "Inaugural baseline — first run")
> **Global Drift Score:** 0-100 — ✅ Stable | 🟡 Light drift | 🟠 Moderate | 🔴 Severe | ❌ Critical

---

## Executive Summary

<2-3 sentences: overall state of the module, whether there is a degradation trend,
main findings>

| Metric | Baseline | Current | Trend |
|---------|----------|-------|-----------|
| Artifacts analyzed | N | N | — |
| Global drift score | — | 0-100 | ✅/🟡/🟠/🔴/❌ |
| Artifacts with drift > 25 | — | N | ↑/↓/→ |

---

## Drift Score per Artifact

| Artifact | Size | RN coverage | Broken IDs | Format | Staleness | **Score** |
|----------|---------|--------------|---------------|---------|-----------|-----------|

**Legend:** ✅ ok (0) | 🟡 light drift (10) | 🔴 negative drift (25)

---

## Breakdown per Artifact

### <Artifact> — Score: N

**Size:** N lines (baseline: N lines, -N%) → ✅/🟡/🔴
**RN coverage:** N of N RNs referenced (-N%) → ✅/🟡/🔴
**Broken IDs:** N → ✅/🔴
**Format:** Template OK / N placeholders → ✅/🔴
**Staleness:** Last updated: DD/MM/YYYY (N days) → ✅/🟡/🔴

**Recommendation:** <suggested action>

---

## Artifacts Without Baseline (First Run)

<list of artifacts that had no previous baseline>

---

## Recommendations

| Priority | Action | Artifact | Corrective skill |
|-----------|------|----------|-----------------|
| 🔴 High | <action> | <artifact> | gm-<skill> |
| 🟠 Medium | <action> | <artifact> | gm-<skill> |
| 🟡 Low | <action> | <artifact> | gm-<skill> |
```

## Template — DRIFT_BASELINE.md

```yaml
---
project: <MODULE_NAME>
module: drift-baseline
generated_at: "YYYY-MM-DDTHH:mm:ssZ"
---
```

```markdown
# Drift Baseline — <module-name>

> Baseline kept for trend comparison. Last 3 measurements.

---

## Baseline #3 (most recent) — DD/MM/YYYY HH:MM

| Artifact | Lines | RNs covered | Broken IDs | Placeholders | Last updated |
|----------|--------|-------------|---------------|--------------|--------------------|

---

## Baseline #2 — DD/MM/YYYY HH:MM

| Artifact | Lines | RNs covered | Broken IDs | Placeholders | Last updated |
|----------|--------|-------------|---------------|--------------|--------------------|

---

## Baseline #1 — DD/MM/YYYY HH:MM

| Artifact | Lines | RNs covered | Broken IDs | Placeholders | Last updated |
|----------|--------|-------------|---------------|--------------|--------------------|
```

## Edge Cases

- **First run (no baseline):** generate the report as the "inaugural
  baseline" — all metrics are marked ✅ (no comparison is possible).
  Save the baseline for future comparisons.
- **Module predating the subfolder structure:** check artifacts at the root.
  In the report, note that the module has not been migrated yet.
- **Baseline with more than 3 measurements:** when updating, remove the
  oldest measurement (keep only the 3 most recent).
- **New artifact (did not exist in the baseline):** mark it as "new — no
  trend". Do not generate a drift score for it.
- **Deleted artifact (was in the baseline but is no longer):** mark it as
  "removed" — drift score = 100 (critical, unless the removal
  was intentional via a CR).
- **Module with a single artifact:** analyze only that artifact.
  The global drift score is the score of that single artifact.

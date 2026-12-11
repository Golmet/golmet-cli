---
name: gm-incident-postmortem
description: >-
   Structured post-mortem of real incidents (timeline, root cause, impact, corrective actions, lessons learned). Upstream of gm-known-error — suggests a known error entry as follow-up.
requires: [file, glob, write, ask]
---


# gm-incident-postmortem — Post-Incident Documentation

Generates a structured post-mortem for real support incidents.
Creates `<module>/<project>/support/INCIDENT_<module>_<yyyy-MM-dd-hh:mm>.md`
with timeline, root cause, impact, corrective actions and lessons learned.

**Relationship with gm-known-error:** the post-mortem is upstream — it documents the
incident in depth. At the end, it suggests an entry for
`gm-known-error` as follow-up (the known error is the persistent record
of the error while the post-mortem is the analysis of the one-off event).

## References

- ERROR_CATALOG vs KNOWN_ERRORS boundary: `docs/CONSTITUTION.md §7`
- Support structure: `support/` folder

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
new path first; if it does not exist, use the legacy path at the module
root. When **WRITING/GENERATING**, always use the new path. Modules not
yet migrated remain readable during the transition.

## Reads (upstream)

- `<module>/<project>/PROJECT_CHARTER.md` (module context, affected systems)
- `<module>/<project>/REQUIREMENTS.md` (business rules, to understand impact)
- `<module>/<project>/support/KNOWN_ERRORS.md` (if it exists — check whether the error is already known)
- Incident description provided by the user (via `ask`)

## Generates (downstream)

- `<module>/<project>/support/INCIDENT_<module>_<yyyy-MM-dd-hh:mm>.md`

## Never edits

- `KNOWN_ERRORS.md` (only suggests an entry — creation is done by `gm-known-error`)
- Technical artifacts (DATA_MODEL, API_CONTRACTS, UI_SPEC, etc.)
- `REQUIREMENTS.md`

## Capabilities

- `file` (read PROJECT_CHARTER.md, REQUIREMENTS.md, existing KNOWN_ERRORS.md)
- `ask` (collect incident details: timeline, impact, perceived cause —
  without native ask: ask in chat and STOP)
- `write` (create the INCIDENT_*.md file)
- `glob` (check whether KNOWN_ERRORS.md exists, discover the module)

## Error mode

`warn` — if PROJECT_CHARTER.md or REQUIREMENTS.md do not exist, generate
the post-mortem with limited context (do not block documenting
an urgent incident over missing upstream artifacts).

## Commit format

```
docs(support): add post-mortem for <short-symptom>
```

## Algorithm

### Step 1 — Discover the module

Use `glob` to find directories with `PROJECT_CHARTER.md`.

- If none → "No module found. Provide the module path."
- If 1 → use it.
- If multiple → `ask` which module was affected.

### Step 2 — Collect incident details

Use `ask` to collect the following information (in a single block or
iteratively, depending on urgency):

1. **Incident date/time** (when it started, when it was detected)
2. **Severity** (critical / high / medium / low)
3. **Total duration** (time between detection and resolution)
4. **Description of what happened** (symptom reported by the user or by monitoring)
5. **Summary timeline** (detection → containment → resolution — milestones)
6. **Affected users/features** (impact)
7. **Perceived cause** (initial hypothesis from the person in charge)
8. **Immediate actions taken** (what was done to contain it)
9. **Planned corrective actions** (short and long term, with owner)
10. **Lessons learned** (what worked, what could be better)

### Step 3 — Check existing known errors

Read `KNOWN_ERRORS.md` (if it exists). If the error already has a matching
`KE-XXX` entry, reference it in the post-mortem instead of duplicating.

### Step 4 — Assemble the post-mortem

Use the template below. Fill in every section — never leave placeholders
unanswered (use "Not provided" or "N/A" if the data is unavailable).

### Step 5 — Suggest the KNOWN_ERROR follow-up

At the end of the post-mortem, include the "Follow-up" section with an entry
suggested for `gm-known-error` in the KNOWN_ERRORS.md format. Guidance
to the user: "Run `gm-known-error` to record this error
as known."

## Template — INCIDENT_<module>_<timestamp>.md

```yaml
---
project: <MODULE_NAME>
module: incident-postmortem
audience: [support, technical]
status: draft
incident_date: "YYYY-MM-DD"
severity: <critical|high|medium|low>
duration: <Xh Ymin>
---
```

```markdown
# Post-Mortem — <Incident short title>

> **Incident date:** DD/MM/YYYY HH:MM
> **Severity:** Critical | High | Medium | Low
> **Affected module:** <module-name>
> **Total duration:** Xh Ymin (detection → resolution)
> **Status:** Resolved | Under investigation

---

## 1. Executive Summary

<2-3 sentences: what happened, main impact, how it was resolved>

---

## 2. Incident Timeline

| Time | Event | Owner |
|------|-------|-------|
| HH:MM | Detection — <how it was detected> | <name/team> |
| HH:MM | Containment — <containment action> | <name/team> |
| HH:MM | Diagnosis — <identified cause> | <name/team> |
| HH:MM | Resolution — <applied fix> | <name/team> |
| HH:MM | Verification — <stability confirmation> | <name/team> |

---

## 3. Impact

**Affected users:**
- <description: e.g.: "all users of the traceability module">

**Impacted features:**
- <list of features that became unavailable or degraded>

**Impact period:**
- From HH:MM to HH:MM (total: Xh Ymin)

**Affected data:**
- <if there was data loss, corruption or unavailability>

---

## 4. Root Cause

**Technical:**
<detailed description of the technical cause — what in the code/infra/configuration
caused the incident>

**Organizational (if applicable):**
<description of process causes — lack of monitoring, deploy without
rollback, etc.>

---

## 5. Corrective Actions

### Short term (up to 1 week)

| # | Action | Owner | Due date | Status |
|---|--------|-------|----------|--------|
| 1 | <action> | <name> | DD/MM | Pending |
| 2 | <action> | <name> | DD/MM | Pending |

### Long term (up to 1 month)

| # | Action | Owner | Due date | Status |
|---|--------|-------|----------|--------|
| 1 | <action> | <name> | DD/MM | Pending |
| 2 | <action> | <name> | DD/MM | Pending |

---

## 6. Lessons Learned

**What went well:**
- <list>

**What could have been better:**
- <list>

**Preventive actions going forward:**
- <list>

---

## 7. Follow-up: Known Error

> **Recommended action:** Run `gm-known-error` to record this
> error as known in KNOWN_ERRORS.md.

**Suggested entry:**

- **Incident date:** DD/MM/YYYY
- **Status:** open
- **Symptom:** <short description of what the user sees>
- **Cause:** <summarized root cause>
- **Workaround:** <if any; otherwise: "No workaround available at this time">
- **Definitive resolution:** <in progress — see corrective actions>
```

## Edge cases

- **Incident without an identified root cause:** document "Under investigation"
  in section 4 and leave section 5 with diagnostic actions (e.g.: "Add
  logs", "Configure alert").
- **Multiple affected modules:** create a unified post-mortem listing
  all modules in the "Affected module" section and a consolidated impact.
- **KNOWN_ERRORS.md does not exist:** generate the post-mortem normally. In
  section 7, note that `gm-known-error` will also create the file.
- **Recurring incident (same error):** reference the previous post-mortem
  in the "Executive Summary" section and note that previous corrective actions
  may have been insufficient.

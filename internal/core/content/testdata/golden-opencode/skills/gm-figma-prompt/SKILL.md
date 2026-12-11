---
name: gm-figma-prompt
description: >-
   Generates the prompt for a visual prototype in Figma Make from REQUIREMENTS.md, UI_SPEC.md, DATA_MODEL.md and API_CONTRACTS.md. RN→screen mapping, component tree, incremental delta via git diff and append-only persistence in FIGMA_PROMPTS.md. Continue mode.
requires: [file, glob, shell, ask]
degrades: [edit, write]
---


# gm-figma-prompt — Prompt for Figma Make

Generates a ready-to-paste textual prompt for Figma Make, describing the interface
to be prototyped — screens, components, fields, visual states and behaviors.
When `UI_SPEC.md` exists, uses its rich structure of screens, components and states.
When it does not exist, falls back to `REQUIREMENTS.md` only (same behavior
as the legacy Figma prompt).

## References

- Front matter: `CONSTITUTION.md §2`
- DAG: `CONSTITUTION.md §4`

## Path resolution (IMP-011)

Module artifacts follow the subfolder structure (IMP-011):

- **Root:** PROJECT_CHARTER.md, CONSTITUTION.md, REQUIREMENTS.md, DECISIONS.md, CHANGELOG.md
- **`specs/`:** DATA_MODEL.md, API_CONTRACTS.md, ERROR_CATALOG.md, UI_SPEC.md, ARCHITECTURE.md, SECURITY.md, ACCEPTANCE_CRITERIA.md, USER_STORIES.md, US<NNN>.md, FIGMA_PROMPTS.md, COMPLIANCE.md
- **`quality/`:** TEST_STRATEGY.md, DEFINITION_OF_DONE.md, TRACEABILITY.md, VALIDATION_REPORT.md, PROPAGATION_STATUS.md, PROGRESS_REPORT.md
- **`delivery/`:** feature files, SCOPE_AGREEMENT.md, CLIENT_REQUIREMENTS.md, CLIENT_REPORT_*.md, HANDOVER_LOG.md
- **`support/`:** LEGACY_CONTEXT.md, KNOWN_ERRORS.md, MIGRATION.md, CHANGE_REQUESTS.md
- **`glossaries/`:** the 3 glossaries and variations
- **`docs/`:** howto/*.md and auxiliary documents
- **`meetings/`, `contracts/`:** checkpoints (unchanged)

**Fallback rule (transition):** when **READING** an artifact, check the new path
first (e.g. `specs/DATA_MODEL.md`); if it does not exist, use the legacy path at
the module root (e.g. `DATA_MODEL.md`). When **WRITING/GENERATING**, always use
the new path. Modules not yet migrated via `gm-restructure`
remain readable during the transition.

## Reads (upstream)

- `<module>/<project>/REQUIREMENTS.md` (required — §1 Scope, §2 Actors, §5 UI RNs, §7 Use Cases, §8 Outputs, §10 Decisions/Out of Scope)
- `<module>/<project>/specs/UI_SPEC.md` (required if it exists — screens, components, fields, states, component tree, conditional rules; fallback: root)
- `<module>/<project>/specs/DATA_MODEL.md` (optional — enriches field types; fallback: root)
- `<module>/<project>/specs/API_CONTRACTS.md` (optional — enriches frontend validations; fallback: root)
- `<module>/<project>/specs/DESIGN_BRIEF.md` (optional — visual identity/style of the product; fallback: root)

## Generates (downstream)

- Textual prompt **in the response** (shown to the user)
- `<module>/<project>/specs/FIGMA_PROMPTS.md` (append-only, with timestamp/version) — for traceability

## Never edits

- `REQUIREMENTS.md`
- `UI_SPEC.md`
- `DATA_MODEL.md`
- `API_CONTRACTS.md`

## Tools

- `file` (read REQUIREMENTS.md, UI_SPEC.md, DATA_MODEL.md, API_CONTRACTS.md)
- `ask` (ask scope: full vs. incremental)
- `shell` (git log/diff for the incremental delta)

## Error mode

`continue` — if the prompt is not generated, the design team loses agility but development is not blocked.

## Commit format

```
docs: add figma prompt for <project>
```

## Workflow

1. Read `REQUIREMENTS.md` — extract scope, actors, UI RNs, use cases, visual outputs, out of scope
2. Check whether `specs/UI_SPEC.md` exists in the same module (fallback: `UI_SPEC.md` at the root):
   - **If it exists:** use it as the main source for screens, components, fields, states, component tree
   - **If it does not exist:** fall back to extracting from REQUIREMENTS.md only
3. Read `DATA_MODEL.md` (if it exists) — enrich field types in the prompt
4. Read `API_CONTRACTS.md` (if it exists) — enrich validations that affect the UI
5. Ask the scope via `ask`:

```
Full or incremental?
- "Complete documents (new prototype)"
- "Only recent changes (existing prototype)"
```

6. Run the chosen mode (full or delta)
7. Update the module sync state file (`.opencode/figma-prompt-state.json` or the project config equivalent)

## Sync tracking

State file (`figma-prompt-state.json` in the project config directory):

```json
{ "last_synced_commit": "<hash>", "last_synced_at": "DD/MM/YYYY" }
```

Rules:
- **Full mode:** generates the prompt from all documents. Updates the state with the current commit of `REQUIREMENTS.md`.
- **Delta mode:** if the state does not exist, warn and offer full mode. If it exists, run `git diff` on `REQUIREMENTS.md` and `UI_SPEC.md` between `last_synced_commit` and `HEAD`. Generate the prompt from the delta only.
- If the Git repository is not available, inform and offer full mode.

## What goes into the prompt (and what does not)

**Include:**
- Screens/flows with purpose, URL, access permission per actor — from UI_SPEC.md §2 or REQUIREMENTS.md §7
- Form fields with input type (text, date, select, checkbox), required flag and conditional behavior — from UI_SPEC.md §2.4 or REQUIREMENTS.md §6
- Visual states (loading, empty, error, success) — from UI_SPEC.md §2.6
- Component tree (hierarchical screen layout) — from UI_SPEC.md §2.3
- Conditional display rules (show/hide based on value) — from UI_SPEC.md §2.5
- Navigation flow between screens — from UI_SPEC.md §4 or REQUIREMENTS.md §7
- Global UI rules (formatting, confirmations, toasts) — from UI_SPEC.md §5
- User roles and what each one sees in the interface — from REQUIREMENTS.md §2
- Interface texts and labels (button, field and message names) — from REQUIREMENTS.md §8

**Never include:**
- Technical identifiers (database field names, endpoints, internal enums) — translate to the label the user sees
- Internal rule IDs (`RN-XXX`, `PEND-XXX`)
- Backend/infrastructure details (layers, services, system integrations, persistence)
- Content of "Decisions and Out of Scope" — instead of omitting, include an explicit "Do not include" section telling Figma Make not to prototype those features

## Mode: full

Single structured prompt covering:

1. **Context** — product goal (1-2 sentences, from REQUIREMENTS.md §1)
2. **Actors and visual permissions** — who sees what in the interface (REQUIREMENTS.md §2)
3. **Screen list** — for each screen:
   - Name, URL, purpose
   - Layout / component tree
   - Fields with input type, required flag, conditionals
   - Visual states
   - RNs that originated the screen (numbers only, no description)
4. **Navigation flow** between screens
5. **Global UI rules** — formatting, confirmations, toasts
6. **"Do not include" section** — Decisions and Out of Scope items relevant to the interface
7. **Style instruction** — derived from the module's design sources (UI_SPEC.md §5 and DESIGN_BRIEF.md when they exist) so Figma Make generates visually compatible components — NEVER from the implementation stack (frameworks, component libraries)

## Mode: delta (recent changes)

Shorter prompt assuming Figma Make already has the existing prototype's context:

1. **Context:** "Update of the existing prototype based on requirement changes."
2. **Change list:** new, changed or removed screens/fields/states — each item concise (edit instruction, not re-description)
3. **Explicit removals:** if something was removed from scope, include "remove X from the prototype"

## Expected output

Produce the prompt as text ready to copy and paste into Figma Make, directly in the response.
After delivering the prompt, **save it to `<module>/<project>/specs/FIGMA_PROMPTS.md`** in the append-only format:

```markdown
## Prompt — DD/MM/YYYY HH:MM (mode: full/delta)

> **Documents version:** <commit hash>
> **Source documents:** REQUIREMENTS.md, UI_SPEC.md, DATA_MODEL.md, API_CONTRACTS.md

<generated prompt>

---
```

If the file already exists, add the new entry at the end (append). If it does not exist,
create it with front matter:

```yaml
---
project: <NAME>
module: figma-prompts
audience: [design]
status: draft
---
```

After saving, update the local state file and briefly report that the
marker was updated and that the prompt was persisted to FIGMA_PROMPTS.md.

Then point to the natural next step: with the module's spec set closed, the next
DAG layer is features — propose generating it with
`gm-taskspec` (analysis `analysis/RN-NNN — <title>/` +
feature file `delivery/<group>/RN-NNN — <title> — Feature.md`) or confirm
the order with the golmet kit (`next`).

---
name: gm-jev-setup
description: >-
   Jev runtime (TypeSafe System One) verification wizard for the workflow — confirms the presence of the `jev_classify` tool in the session catalog, runs a smoke test with a trivial input (typed JSON response with probabilities = functional runtime) and, if absent, diagnoses the cause (jev-tool.js plugin missing in the runtime OR TYPESAFE_API_KEY not set) and records a NON-blocking pending item (IMP-080 pattern) with the correct remediation — copy `plugins/jev-tool.js` (versioned in core since 28/10/2026) and/or create the key at console.typesafe.ai/keys — listing the consumers that degrade to fallback (gm-decision-audit, gm-quality-gates, gm-prompt-gate). Idempotent and executed on demand; delegated by gm-setup (Step 5d). Use when the user asks for "configurar o jev", "setup jev", "verificar o jev" or reports "jev_classify ausente".
requires: [file, edit, glob, grep, shell, ask]
---

# gm-jev-setup — Jev Runtime Verification Wizard (TypeSafe System One)

Setup of the Jev runtime for the workflow: confirms that the `jev_classify`
tool is available in the session, validates it with a smoke test and, if
absent, diagnoses the cause and records a NON-blocking pending item with
the correct remediation. Jev is the skills' second semantic layer (typed
probability-aware judgments — contradictions in gm-decision-audit,
severity in gm-quality-gates, prompt qualification in gm-prompt-gate).
Idempotent — can be re-run; nothing is installed nor written.

## Ground truth (investigation of 2026-10-28 — reviewed the same day; do NOT reopen without new evidence)

The `jev_classify` tool is registered by a **local OpenCode plugin**. The
first investigation (incomplete — did not scan `plugins/`) concluded "session-provided
with no local route"; the review with the operator found the missing piece:

| Layer | Evidence |
|--------|-----------|
| **OpenCode plugin** | `plugins/jev-tool.js` — plugins API V2 (`Plugin.define` + `ctx.tool.transform`); auto-loaded from the `plugins/` directory (which is why it does NOT appear in the `mcp` block of `opencode.jsonc` — cause of the false negative in the 1st search) |
| **Transport** | **Not MCP** — direct HTTPS call: `POST https://api.typesafe.ai/v1/systemone`, body `{ state, model: "jev-latest", questions }` (`jev-latest` → `jev-1.14.0` server-side) |
| **Credential** | env var `TYPESAFE_API_KEY` (Bearer; key at `console.typesafe.ai/keys`) — NEVER logged nor versioned |
| **Distribution** | `plugins/` versioned in the core and published to the public subset since 2026-10-28 (operator's decision) — adopters receive the plugin; the key is individual |

**Design consequence:** the remediation for an absent runtime is **real and
local** — the two possible diagnoses are (a) plugin missing from the runtime →
copy `plugins/jev-tool.js` (ships with the core) and restart OpenCode;
(b) `TYPESAFE_API_KEY` not set → create the key and write the env var
(User scope). NEVER log nor version the key. There is no Jev MCP server —
NEVER invent an entry in `opencode.jsonc`.

## Differentiation

| Component | Scope |
|------------|--------|
| `gm-jev-setup` (this one) | Validates the **runtime** (tool presence + smoke test); thin wizard — does NOT embed Jev usage knowledge |
| `@gm-jev-classifier` (subagent) | **Consumer** — calibrated classification for Requirements/Dev domain skills (second validation layer) |
| `gm-typesafe-ai` (skill) | TypeSafe domain knowledge — building software with AI units (System One, Jev); cites live docs |
| `gm-setup` | Delegator — calls this skill at Step 5d (only when the tool is absent from the session) |

Mirror of `gm-aws-setup` (which validates AWS access): same thin wizard
pattern — validates, does not install.

## Reads (upstream)

- `plugins/jev-tool.js` — reference for the mechanism (plugin that registers the
  tool; source of the remediation — core version, 2026-10-28)
- Environment: presence of the `TYPESAFE_API_KEY` env var (the executor confirms;
  NEVER prints the value)
- Session tool catalog — presence of the `jev_classify` tool (the executor
  confirms it in the catalog available to the session)
- Smoke test response — typed JSON (`model`, `answers` with
  type/choice/confidence/probabilities) = functional runtime

## Generates (downstream)

- Compact textual report (does not persist a file): runtime status,
  smoke test result, ok/degraded consumers
- Nothing is installed, written or edited — absence becomes a pending item
  in the caller's report (gm-setup, Step 6), never an artifact

## Never edits

- `opencode.jsonc` — NEVER adds a jev/typesafe MCP server (Jev is not
  MCP — it is a plugin; inventing an entry would break OpenCode startup)
- `plugins/jev-tool.js` — reads it as reference; NEVER edits the plugin
- `TYPESAFE_API_KEY` — NEVER prints, logs, commits or writes the value; only
  guides the operator to set it
- Workflow module artifacts and application code
- Remote — never commits nor pushes

## Tools

- Session tool catalog (detection: is `jev_classify` present?)
- `jev_classify` tool (smoke test with trivial input — Step 2)
- `question` (GROUPED questions — IMP-043; only if the operator asks something
  out of scope, e.g. "install" → explain the ground truth)
- `read` (optional: re-check the ground truth if the operator doubts it —
  opencode.jsonc and file search; NEVER edit)

## Error mode

`strict` on its own steps: detection must be confirmed in the tool catalog
(not assumed) and the smoke test must return typed JSON to declare the
runtime functional. **Mandatory exception:** an absent runtime is a
PENDING ITEM, not an error — record it in the report with the correct
remediation and proceed (IMP-080 pattern); workflow setup never blocks
over missing Jev.

## Commit format

None — this wizard does not edit versioned artifacts and never commits.

## Algorithm

### Synchronous flow (mandatory)

```
Step 1 (detection) → Step 2 (smoke test) → Step 3 (pending item, if absent) → Step 4 (report)
                          ↓ present                ↓ absent
                     [validates typed JSON]    [records and proceeds]
```

### Step 1 — Detection

Confirm in the session tool catalog whether the `jev_classify` tool is
available. The executor confirms it directly in the catalog — there is no
file-based installation route (ground truth above).

| State | Action |
|--------|------|
| Present | proceed to Step 2 (smoke test) |
| Absent | jump to Step 3 (pending item) |

### Step 2 — Smoke test (runtime present)

Invoke `jev_classify` with trivial input:

- **text:** `The system rejected the registration due to an invalid taxpayer ID`
- **questions:** `{"severity":{"type":"choice","criteria":{"high":"High","low":"Low"}}}`

**Response interpretation:**

| Response | Verdict |
|----------|----------|
| Typed JSON (`model` + `answers.severity` with `type: choice`, `choice` and `probabilities`) | ✓ functional runtime |
| Error, empty or response without a typed structure | ⚠️ runtime present but degraded — record the raw error in the report and treat it as a pending item (Step 3) |

NEVER send client/real data in the smoke test — always trivial test
input.

### Step 3 — Runtime absent (or degraded): diagnosis + NON-blocking pending item

Diagnose the cause in order — the two failures are independent:

| Check | Diagnosis | Remediation |
|-------|-------------|------------|
| Does `plugins/jev-tool.js` exist in the runtime? | Plugin missing → the tool is not registered | Copy `plugins/jev-tool.js` from the core to the runtime's `plugins/` and **restart OpenCode** |
| `TYPESAFE_API_KEY` set (User scope)? (the executor confirms presence; NEVER prints the value) | Key missing → the tool fails to run | Operator creates the key at `console.typesafe.ai/keys` and writes the User-scope env var; NEVER log/commit the value |

Record the pending item in the report (IMP-080 pattern) with the diagnosis
found and the corresponding remediation + the fallback note:

> consumer skills degrade to fallback without Jev (model opinion)

List the affected consumers:

| Consumer | Jev usage | Without Jev |
|------------|-----------|---------|
| `gm-decision-audit` | validates semantic contradictions in DECISIONS.md | skips the second layer; structural audit proceeds |
| `gm-quality-gates` | severity triage of findings | severity by model opinion |
| `gm-prompt-gate` | typed judgment of the operator's prompt | bands by heuristic |

Then PROCEED — the pending item does not block the caller (gm-setup moves
on to Step 6).

### Step 4 — Compact report

```text
═══ gm-jev-setup — <RESULT> ═══

Jev runtime: ✓ present (jev_classify in the session) | ✗ absent — NON-blocking pending item
Smoke test: ✓ typed JSON (model <version>, choice + probabilities) | ⚠️ <error> | — not executable (tool absent)
Consumers: ok/degraded — gm-decision-audit, gm-quality-gates, gm-prompt-gate

Diagnosis (if absent): <jev-tool.js plugin missing — copy from core and restart
| TYPESAFE_API_KEY not set — create at console.typesafe.ai/keys and write the
User-scope env var> (NEVER log/commit the value). Consumer skills degrade to
fallback without Jev.

Suggested next step: continue gm-setup (Step 6 — environment
validation), or carry on with the session (absent Jev does not block).
```

## Edge Cases

- **Re-run (idempotent):** runtime present re-validates the smoke test and
  returns the same report — nothing changes in the environment.
- **Operator asks to "install Jev":** point to the real route — the plugin
  `plugins/jev-tool.js` already ships with the core (versioned since
  2026-10-28); if the tool does not appear in the session, check the file in
  the runtime and the env var `TYPESAFE_API_KEY` (key at
  `console.typesafe.ai/keys`), then restart OpenCode. NEVER invent an MCP
  server in `opencode.jsonc` (Jev is not MCP — it is a plugin).
- **Smoke test fails with the tool present:** degraded runtime — pending
  item with the raw error reported; affected consumers as in Step 3.
- **Delegated by gm-setup (Step 5d):** when done, return the report
  so the parent wizard can move on to Step 6 — the pending item (if any)
  goes into the setup's final report.
- **Jev absent in a consuming session:** consumer skills
  (gm-decision-audit, gm-quality-gates, gm-prompt-gate) already have
  fallback — this skill only diagnoses; it does not reconfigure anything.

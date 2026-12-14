---
name: gm-ui-capture
description: >-
   Captures runtime visual evidence of the legacy system for migration (UI golden master) via MCP Playwright — screenshots per route/state + aria snapshots (dual parity P-17), observed requests and console errors, recorded in reverse/ui/ with the reverse/UI_CAPTURE.md manifest and candidates in the reverse/CANDIDATES.md queue. NEVER production — hard line. Runtime complement of gm-reverse-orchestrator.
requires: [file, write, glob, grep]
degrades: [edit, shell, webfetch]
---

# gm-ui-capture — Legacy Runtime Visual Capture (UI Golden Master)

Captures the legacy system's "before" at runtime — screen states (visual AND
semantic), behavior transitions, fired validations and real requests — that
static code does not reveal. Feeds the TWO halves of the UI parity harness
(KNOWLEDGE.md P-17 — dual parity) for the future
`migration/PARITY_CHECKLIST.md`: the PNG is the VISUAL half ("how it looks")
and the aria snapshot is the SEMANTIC half ("what it means") — an
old-vs-new STRUCTURAL comparison artifact that survives redesign (a
label/accessible profile that gets lost moves zero pixels). It is the
runtime complement of static reverse engineering
(`gm-reverse-orchestrator`). The skill is **capture + queue**: candidate
grading is human (owner + date — KNOWLEDGE.md P-12).

## Prerequisites (all mandatory — without them: abort with guidance)

1. **System RUNNING at a dev/staging URL declared in the prompt.** The URL must come
   explicitly in the operator/primary prompt. **NEVER production — hard line**
   (the capture fires real requests against the system).
2. **Test credentials** (synthetic dev/staging user) — never real
   credentials.
3. **MCP Playwright configured in the project** — if absent, point the setup
   to the `gm-mcp-playwright-setup` skill and abort this run.

## Reads (upstream)

- Operator/primary prompt: dev/staging URL, routes to capture (from the static
  Slice 3 of `gm-reverse-orchestrator` or listed by the operator) and
  test credentials.
- MCP Playwright configured in the project (engine config).
- (Optional) existing `reverse/CANDIDATES.md` — the queue is updated in
  delta, same P-12 pattern as static reverse.

## Generates (downstream)

- `<product-docs>/<Product>/reverse/ui/<route-slug>/<state>.png` — screenshots
  per route × state (VISUAL half of parity).
- `<product-docs>/<Product>/reverse/ui/<route-slug>/<state>.aria.yml` —
  accessibility snapshot (AX tree in YAML) per captured state — SEMANTIC
  half of dual parity (P-17): old-vs-new STRUCTURAL comparison that
  survives redesign and detects a lost label/accessible profile (moves
  zero pixels).
- `<product-docs>/<Product>/reverse/UI_CAPTURE.md` — capture
  manifest (provenance header + table per route/state; append per round).
- `<product-docs>/<Product>/reverse/CANDIDATES.md` — new VISUAL
  candidates (status `pending`, date, evidence `[screenshot: reverse/ui/...]`).

## Never edits

- REQUIREMENTS.md, specs/, source code, tests — capture + queue; grading is human.
- Any file outside `reverse/ui/**`, `reverse/UI_CAPTURE.md` and
  `reverse/CANDIDATES.md`.
- `knowledge/` (the foundation is `gm-domain-research`'s role).

## Tools

MCP Playwright tools (project catalog):

| Tool | Use in capture |
|------|----------------|
| `browser_navigate` | Navigate to the declared route |
| `browser_resize` | Switch viewport (mobile 390×844 / desktop 1280×800) |
| `browser_snapshot` | Verify the page's accessible state before the screenshot AND record the AX snapshot (accessibility tree) as `<state>.aria.yml` — semantic half of parity (P-17) |
| `browser_take_screenshot` | Record the state's PNG |
| `browser_click` | Trigger states (submit a form, open a modal) |
| `browser_type` | Fill forms with synthetic data |
| `browser_console_messages` | Collect console errors/warnings per screen |

Plus `file`, `write` (only in the Generates paths), `glob` (existing
queue/manifests) and `grep`.

## Algorithm

1. **Receive inputs:** routes (from static Slice 3 or listed by the operator) +
   test credentials + dev/staging URL. Any missing prerequisite →
   abort (Error mode).
2. **Authenticate:** navigate to the URL, log in with the test user and
   confirm authentication (snapshot).
3. **Per route, capture the standard states:** empty (initial state); filled
   (valid synthetic data); validation error (submit an invalid form and
   capture the message); open modal (if any); mobile (viewport 390×844) AND
   desktop (1280×800) for each state.
4. **Capture behavioral transitions in multi-step flows (Logic Drift —
   KNOWLEDGE.md P-17/AP-12):** beyond per-screen states, capture TRANSITIONS —
   fill step N → advance → capture step N+1 and RECORD what was
   cleared/persisted between steps; fields with onBlur vs onClick validation —
   fire each event when detectable; data that reappears when going back.
   Each observed behavior → a **behavioral** candidate in
   `reverse/CANDIDATES.md` with evidence
   `[screenshot: reverse/ui/flow-<name>/step-N+1.png]` + a description of the
   transition (e.g. "advancing from step 2 to 3 clears field X").
5. **Record PNGs + aria snapshots** at `reverse/ui/<route-slug>/<state>.png` and
   `<state>.aria.yml` (e.g. `reverse/ui/services-new/validation-error-mobile.png`
   + `validation-error-mobile.aria.yml`) — PNG and aria for EVERY captured
   state (dual parity — P-17).
6. **Capture observed network requests + console errors** per screen
   (`browser_console_messages`; requests listed in the manifest).
7. **Record `reverse/UI_CAPTURE.md`** (template below): provenance
   header + deterministic capture note (P-18) on the first run and new rounds
   APPENDED by date (the capture series is comparable across rounds).
8. **Generate visual and behavioral candidates** in `reverse/CANDIDATES.md` —
   observed form validations, flow transitions (step 4), anomalous
   states, console errors with business behavior — entering the live queue
   with status `pending`, the round's date and evidence
   `[screenshot: reverse/ui/...]`.

## Guards (hard lines)

- **Synthetic/anonymized data whenever possible** — never insert real
  personal data into the captured system's forms.
- **Every image with possible personal data** (even on an unrelated screen —
  e.g. a listing with names/national IDs) is marked `⚠️ PII` in the
  manifest. Only flag — handling triage is `gm-compliance`'s role;
  NEVER opine on legal basis, anonymization or compliance.
- **NEVER navigate to a URL not declared in the prompt** (includes external
  links found on screens) and **NEVER production**.
- **Writing restricted** to `reverse/ui/**`, `reverse/UI_CAPTURE.md` and
  `reverse/CANDIDATES.md`.

## Template — reverse/UI_CAPTURE.md

```markdown
# UI Capture — <Product Name> (visual golden master of the legacy)

> **Date:** YYYY-MM-DD HH:mm
> **URL:** <dev/staging URL declared in the prompt>
> **Test user:** <synthetic user> (credentials NEVER recorded here)
> **Resolutions:** mobile 390×844 · desktop 1280×800
> **Round:** N (append by date — previous captures preserved)
> **Deterministic capture (KNOWLEDGE.md P-18):** fixed viewport + synthetic
> fixture are preconditions of series comparability (old-vs-new without
> recapture); dynamic regions (timestamps, animations) masked/excluded
> from the capture when possible. Parity threshold annotated PER SCREEN (default
> `≤0.5% pixels`) for future comparison without recapture.

| Route | State | Evidence type | PNG file | Aria .yml | Masked dynamic regions | Parity threshold | Observed requests | Console | ⚠️ PII | Candidates generated |
|---|---|---|---|---|---|---|---|---|---|---|
| `/services/new` | validation-error-mobile | state | `reverse/ui/services-new/validation-error-mobile.png` | `reverse/ui/services-new/validation-error-mobile.aria.yml` | header clock | ≤0.5% pixels | POST /api/services (400) | 1 error (TypeError) | no | CAND-V-003 |
| `/signup` | step-2→3 | transition | `reverse/ui/flow-signup/step-3.png` | `reverse/ui/flow-signup/step-3.aria.yml` | — | ≤0.5% pixels | POST /api/signup/step2 (200) | — | no | CAND-V-004 (behavioral — "advancing from step 2 to 3 clears field X") |
```

## Error mode

`abort` — missing prerequisite (URL not declared, test credentials
missing, MCP Playwright not configured, URL pointing to production): do NOT
capture anything, explain the missing prerequisite with the correction
guidance (e.g. run `gm-mcp-playwright-setup`) and stop WITHOUT writing
artifacts.

## Edge Cases

- **Route inaccessible after login (404/403/runtime error):** record the row in the
  manifest with state `inaccessible` + reason and capture what is possible —
  never invent a screen state.
- **System with anti-automation (captcha, mandatory MFA):** record in the
  manifest the limitation and capture only what is reachable with the test
  user; do not circumvent security mechanisms.
- **CANDIDATES.md queue in a BC-staged layout:** update the CANDIDATES.md of the
  BC corresponding to the captured route (resolve it via `reverse-index.md`) —
  never create a parallel queue.
- **Existing capture for the route/state:** a new round APPENDS (append by
  date) — never overwrite the previous round's evidence (comparable series).

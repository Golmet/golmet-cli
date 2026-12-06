
# gm-ui-audit — Visual/UX Audit of Implemented Screens (dif and baseline)

Dedicated visual audit layer of the Design domain — an **agentic** review
guided by the domain's canonical base (T1), not an automated scanner. It
applies the principles P-01..P-10, the checklist and the anti-patterns
AP-01..AP-10 of the active pack's base
`packs/<active-pack>/domains/design-ux/KNOWLEDGE.md` (NN/g heuristics
H1-H10, basic WCAG 2.2 via WAI Easy Checks, deceptive patterns,
visual+semantic parity P-10) to produce **actionable findings**
(screen/state — principle — severity — evidence — suggested fix). In dif
mode, it is the **visual axis** specialist of the `gm-dev-reviewer`; in
baseline mode, it is a module's reference sweep (post-implementation of a
large feature, visual onboarding, pre-release).

Dual parity (P-10 of the base): the audit compares the VISUAL half
(ephemeral screenshot — "how it looks") with the SEMANTIC half (YAML aria
snapshot — "what it means"). A screenshot alone doesn't prove semantics;
aria alone doesn't prove pixels. The durable evidence is ALWAYS the report
— no PNG/aria is recorded in the module.

Two modes: (a) **dif** — audits the screens of the current task/PR against
UI_SPEC.md and DESIGN_BRIEF.md and produces findings classified by the
base's severity table (Critical/High **block** the `gm-dev-reviewer`
verdict; Medium/Low become pendings/backlog), in the chat; (b)
**baseline** — sweeps the screens of the whole module (large delivered
feature, visual onboarding, pre-release), recording
`quality/DESIGN_AUDIT_<timestamp>.md` in the module + summary in the chat.
Emits no approve/request-changes verdict (that is the `gm-dev-reviewer`'s
role); never edits code, specs or the knowledge base.

## Differentiation

| Skill | Role | Timing | Depth |
|-------|-------|-------|--------------|
| `gm-ui-audit` (this one) | Visual specialist — findings with severity (consistency × spec, anti-patterns, basic a11y) | post-implementation (dif) and audit (baseline) | deep — P-01..P-10 + checklist + AP-01..AP-10 |
| `gm-dev-frontend` (Step 7.5) | Executor's in-place visual check, task's screen during the cycle | implementation | spot — UI_SPEC item by item for the task's screen |
| `gm-design-system-check` | Design token/design system/brand rules check vs DESIGN_BRIEF | implementation and audit | tokens/components/brand — complementary (consume together in the baseline) |
| `gm-ui-capture` | Golden master of LEGACY UI in migration (reverse/ui, P-17) | reverse engineering | intake domain — captures, doesn't audit |

## Prerequisites

1. **Screen(s) RUNNING at a dev/staging URL declared in the prompt**
   (browser mode). **NEVER production** (the audit fires real interactions
   against the system). Synthetic test credentials when the screen
   requires login.
2. **MCP Playwright configured in the project** (tools
   `playwright_browser_*`) — LIGHT precondition: if absent, dif mode
   reports runtime-dependent items as `not-verified (needs-playwright-mcp)`
   and evaluates the rest by code reading; baseline mode **aborts with
   guidance** to run the `gm-mcp-playwright-setup` skill in the project.
3. **The module's UI_SPEC.md or REQUIREMENTS.md** — without a spec, dif
   mode runs only the T1 base axes that don't depend on a spec (basic
   a11y, anti-patterns) and flags `needs-spec` on compliance findings.

## Reads (upstream)

- **T1 base `packs/<active-pack>/domains/design-ux/KNOWLEDGE.md` of the
  active pack — canonical source of criteria** (P-01..P-10, checklist,
  AP-01..AP-10, NN/g severity table 0-4; NN/g heuristics, WCAG 2.2 + WAI
  Easy Checks, deceptive.design, parity P-10). No criterion is improvised
  outside it.
- `<module>/<project>/specs/UI_SPEC.md` — the module's source of truth
  (screens, components, fields, validations, conditional display,
  navigation)
- `<module>/<project>/specs/DESIGN_BRIEF.md` — the product's identity and
  style (visual consistency reference)
- `<module>/<project>/specs/ACCEPTANCE_CRITERIA.md` and affected RNs
  (REQUIREMENTS.md §6) — business rule context for grading severity
- `<module>/<project>/specs/FIGMA_PROMPTS.md` (optional) — prototype
  reference for visual comparison
- Dif mode: task (`delivery/**/RN-NNN — <title> — Feature.md`) to delimit
  the screens in scope
- Code of the screens in scope (read-only) — complement to the runtime
  reading (e.g.: verifying the associated label programmatically, heading
  structure)

## Generates (downstream)

- Dif mode: **findings report in the chat** (screen/state — principle —
  severity — evidence — suggested fix), as input for the
  `gm-dev-reviewer` verdict — no file by default
- Baseline mode: **`quality/DESIGN_AUDIT_<timestamp>.md` in the module**
  (SECURITY_AUDIT/PERF_REPORT pattern) + summary in the chat
- Prioritized visual pendings/backlog (Medium/Low) for the flow owner to
  route
- **Never records PNG, aria snapshot or any binary evidence in the
  module** — screenshots are ephemeral (session temp directory); the
  durable evidence is the description in the report (P-17 pattern)

## Never edits

- Source code, tests, REQUIREMENTS.md, specs/ and DECISIONS.md — the audit
  reports, it doesn't fix; an RN/CR change goes through the requirements
  flow
- `quality/` outside the DESIGN_AUDIT_<timestamp>.md file it records
- Engine config, `knowledge/` and T1 bases (foundation is the
  `gm-domain-research`'s role)
- `reverse/` — reverse engineering territory (gm-ui-capture)

## Tools

The project's MCP Playwright (project catalog — light precondition, see
Prerequisites):

| Tool | Use in the audit |
|------|------------------|
| `browser_navigate` | Navigate to the declared route |
| `browser_resize` | Switch viewport (mobile 390×844 / desktop 1280×800) and check 200% zoom |
| `browser_snapshot` | Capture the aria snapshot (YAML accessibility tree) per state — semantic half (P-10) |
| `browser_take_screenshot` | Capture the state's PNG — visual half, ephemeral (P-10) |
| `browser_click` / `browser_type` | Trigger states (submit, validate, modal, conditional) |
| `browser_console_messages` | Collect console errors/warnings per screen |

Fallback (MCP absent): dif mode degrades to a static audit by reading the
code of the screens in scope (labels/heading/contrast via CSS, component
structure) and marks runtime-only-verifiable items as
`not-verified (needs-playwright-mcp)`; baseline mode aborts with guidance
to run `gm-mcp-playwright-setup`.

Plus `file`/`read` (specs, T1), `glob` (locate module, screens), `grep`
(search patterns in code), `write` (ONLY the baseline report in
`quality/`), `ask` (scope, credentials, target screen).

## Error mode

`strict` on the foundation and on recording — without a valid T1
design-ux base (`proxima_revisao` in the future) the audit doesn't run
(reports the reason); a baseline report with an invalid path doesn't
record. Browser degradation is CONTROLLED (dif continues with
`not-verified`; baseline aborts with guidance) — degradation is never
silent, always declared in the report.

## Commit format

```
chore(quality): add DESIGN_AUDIT_<timestamp> of module <project>
```

## Algorithm

### Step 1 — Interpret the request and the mode

| If the request is... | Mode |
|--------------------|------|
| "audit the screens of task/PR <ref>", pre-PR screen review | **dif** — scope: screens cited in the task (UI_SPEC) or the diff |
| "visual audit of the module", "baseline audit" | **baseline** — scope: the module's screens (UI_SPEC lists screens; ask if in doubt) |

No clear scope → `ask`. Baseline mode → confirm with the operator
(creates a new file in `quality/`).

### Step 2 — Load the T1 base and the sources

Read the `design-ux` base (P-01..P-10, checklist, AP-01..AP-10, severity
table). Base missing/stale → report and stop (strict). Then read the
relevant sections of UI_SPEC.md (grep the screens in scope — not the whole
doc), DESIGN_BRIEF.md and the affected RNs' criteria.

### Step 3 — Capture (dual parity)

For each screen × relevant state (initial, validation, conditional,
loading, error, success):

1. `browser_navigate` to the declared route (dev/staging URL; desktop
   viewport and repeat mobile when the spec defines responsive behavior).
2. `browser_snapshot` — record the state's aria snapshot (semantics).
3. `browser_take_screenshot` — ephemeral PNG (visual) for immediate
   comparison.
4. `browser_console_messages` — collect errors/warnings.

Trigger the states with `browser_click`/`browser_type` using synthetic
data. MCP absent → degrade per Prerequisites/Tools (never set up MCP
yourself).

### Step 4 — Evaluate against the T1 base (checklist)

Apply the base's checklist per screen/state, marking each item
compliant/violated/not verifiable:

- **Usability** (P-01..P-05): feedback, language, errors/recovery,
  consistency, recognition.
- **Basic accessibility** (P-06): title, headings, alt, contrast, focus,
  labels, form errors, zoom; cross-check the aria snapshot against the
  expected structure (P-10).
- **Spec compliance** (P-09): component tree, fields/validations,
  conditional display, navigation — item by item against the UI_SPEC.
- **Honesty** (P-07): deceptive patterns in flows that expose
  transaction/cancellation (AP-01..AP-03).
- **Visual consistency** (P-04 + DESIGN_BRIEF): the screen respects the
  declared identity (token detail belongs to `gm-design-system-check` —
  an obvious divergence here becomes a referral to that skill).

Violated item → finding candidate. Ambiguous severity doubt → choose by
the base's table and declare the criterion used in the evidence (manual
judgment calibrated by the table's order).

### Step 5 — Classify severity and assemble findings

Each finding in the format: `screen/state — principle (P-XX/AP-XX) —
severity — evidence (screenshot/aria/code description with path when
static) — suggested fix`. Severity by the base's table (Critical/High
**block**; Medium/Low backlog). A finding suggesting an RN/CR change →
flag it for the requirements flow, don't classify it as a visual finding.

### Step 6 — Report

- **dif**: findings in the chat in the output format — direct input for
  the `gm-dev-reviewer`'s visual axis (Critical/High block its verdict;
  this skill emits no verdict).
- **baseline**: record `quality/DESIGN_AUDIT_<timestamp>.md` in the module
  (header with provenance: date, URL, mode, T1 base version; findings
  table per screen; Medium/Low pendings; declared `not-verified` items) +
  summary in the chat.

## Output format

```text
═══ gm-ui-audit — <mode> ═══
module: <project> · screens in scope: <list or N>
source: UI_SPEC.md · DESIGN_BRIEF.md · T1 design-ux v<version>
runtime: <MCP Playwright (N states captured) | not-verified (needs-playwright-mcp)>
findings: <N> — Critical <n> · High <n> · Medium <n> · Low <n>
   1. <screen/state — P-XX — severity — evidence ≤15 words — fix>
pendings: <Medium/Low backlog or "none">
artifact: <quality/DESIGN_AUDIT_<ts>.md | chat (dif)>
blocking: <yes — Critical/High present | no>
```

## Edge Cases

- **MCP Playwright absent**: dif degrades with
  `not-verified (needs-playwright-mcp)` and continues by code reading;
  baseline aborts with guidance to run `gm-mcp-playwright-setup` — never
  configures MCP nor spins up infrastructure on its own.
- **Production URL received**: refuse and ask for a dev/staging URL —
  hard line.
- **UI_SPEC absent**: run the spec-independent axes (basic a11y,
  anti-patterns) and mark compliance as `needs-spec` — never invent a
  spec.
- **Multiple modules**: `glob` for `**/specs/UI_SPEC.md` and ask which
  module.
- **DESIGN_BRIEF vs UI_SPEC divergence**: record it as a consistency
  finding and flag it for the `gm-doc` flow — don't decide which one
  wins.
- **T1 base stale/missing**: report `foundation: stale/missing` and stop —
  re-research belongs to `gm-domain-research`.
- **Screen requires credentials**: only synthetic test credentials
  provided in the prompt; without them, audit what is accessible without
  login and declare the rest `not-verified (credentials)`.

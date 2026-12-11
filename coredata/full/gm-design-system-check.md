
# gm-design-system-check — Design Tokens, Design System and Brand Verification

**Style consistency** verification layer of the Design domain: a product's
style has TWO sources of truth — the declared design system/tokens and the
DESIGN_BRIEF.md (brand identity, the workflow's single source of style) —
and the implemented code must materialize both. This skill cross-checks
the screens' code (read-only) against those sources, guided by the
principles P-04 (consistency), P-08 (tokens as the single source of style
— stable W3C DTCG 2025.10 reference vocabulary and Material 3) and P-09
(spec as truth) of the active pack's base
`packs/<active-pack>/domains/design-ux/KNOWLEDGE.md`, and produces
**actionable findings** (file/component — principle — severity — evidence
— suggested fix).

Two modes: (a) **dif** — checks the files/screens of the current task/PR
and reports findings in the chat, as input for the `gm-dev-reviewer`'s
visual axis (Critical/High **block** its verdict; Medium/Low backlog); (b)
**baseline** — sweeps the whole module recording
`quality/DESIGN_SYSTEM_CHECK_<timestamp>.md` + summary in the chat. Emits
no approve/request-changes verdict; never edits code, specs or tokens.

Complementary to `gm-ui-audit` (which audits screens at runtime against
UI_SPEC/DESIGN_BRIEF): this skill is static and semantic
(tokens/components/brand in the code); running both together in the
baseline gives the complete visual axis.

## Differentiation

| Skill | Role | Method | Scope |
|-------|-------|--------|--------|
| `gm-design-system-check` (this one) | Tokens/design system/brand in code | static (reading) | task files/screens (dif) or module (baseline) |
| `gm-ui-audit` | Screen consistency/anti-patterns/a11y at runtime | runtime (MCP Playwright) | running screens |
| `gm-dev-frontend` (Step 7.5) | Executor's spot visual check | runtime, task's screen | during the task cycle |
| `gm-quality-gates` | Broad code gates (KISS/SOLID/perf) | static | general checklist — no design system criteria |

## Reads (upstream)

- **T1 base `packs/<active-pack>/domains/design-ux/KNOWLEDGE.md` of the
  active pack — canonical source of criteria** (P-04, P-08, P-09, AP-08;
  DTCG 2025.10 vocabulary and Material 3). No criterion is improvised
  outside it.
- `<module>/<project>/specs/DESIGN_BRIEF.md` — the product's declared
  identity and style (palette, typography, visual tone, voice) — single
  source of style
- `<module>/<project>/specs/UI_SPEC.md` — global UI rules (shared
  components, declared patterns)
- **Target repo's design system/tokens** (read-only): token files (DTCG
  JSON format, Sass/CSS custom properties, theme/tailwind config — locate
  via the stack playbook's glob), shared components and the repo's
  AGENTS.md (local conventions — precedence over general heuristics)
- Code of the screens/components in scope (dif: task/diff files; baseline:
  whole module, with declared exclusions — vendor, generated)
- Pattern library (`packs/<active-pack>/accumulation/patterns/INDEX.md`) —
  `ui` patterns accumulated by the org, when they exist

## Generates (downstream)

- Dif mode: **findings report in the chat** (file:line — principle —
  severity — evidence — suggested fix) — no file by default
- Baseline mode: **`quality/DESIGN_SYSTEM_CHECK_<timestamp>.md` in the
  module** (SECURITY_AUDIT/PERF_REPORT pattern) + summary in the chat
- Prioritized style pendings/backlog (Medium/Low) for the flow owner to
  route; token/component extraction candidates when the same magic value
  repeats 3+ times (the org's rule-of-three criterion for a pattern)

## Never edits

- Source code, tokens, styles, specs, REQUIREMENTS.md and DECISIONS.md —
  reports, doesn't fix
- `quality/` outside the DESIGN_SYSTEM_CHECK_<timestamp>.md file it
  records
- Engine config, `knowledge/` and T1 bases
- DESIGN_BRIEF.md — updating it is the `gm-design-brief` skill's job

## Tools

- `glob` — locate the module, token files, screens and components in scope
- `read`/`file` — read DESIGN_BRIEF.md, tokens, code (read-only)
- `grep` — hunt magic values (hex/rgb, px/rem outside a variable,
  hardcoded fonts) and shared component usages
- `write` — ONLY the baseline report in the module's `quality/`
- `ask` — scope (dif vs baseline, screens/files), baseline exclusions
- Code graph MCP (when configured — `search_graph`/`trace_path`):
  complementary structural navigation (who uses the token/component);
  absent → glob/grep (never a precondition, the workflow's graph-first
  pattern)

## Error mode

`strict` on the foundation and on recording — without a valid T1
design-ux base the check doesn't run (reports the reason); a baseline
report with an invalid path doesn't record. Missing style source (no
declared tokens AND no DESIGN_BRIEF.md) → report `needs-style-source` and
stop the brand axis (magic-value findings without a reference are not
classified — there is no source to judge against).

## Commit format

```
chore(quality): add DESIGN_SYSTEM_CHECK_<timestamp> of module <project>
```

## Algorithm

### Step 1 — Interpret the request and the mode

| If the request is... | Mode |
|--------------------|------|
| "check the files of task/PR <ref>", pre-PR style review | **dif** — scope: diff/task files |
| "audit the module's design system", "token baseline" | **baseline** — whole module (confirm exclusions with the operator) |

### Step 2 — Load the T1 base and the style sources

Read the `design-ux` base (P-04, P-08, P-09, AP-08). Stale/missing → stop
(strict). Then: DESIGN_BRIEF.md (declared identity), glob of the target
repo's token/design system files, UI_SPEC global rules and the repo's
AGENTS.md (local conventions). With no style source at all →
`needs-style-source` and stop the brand axis.

### Step 3 — Map the repo's style system

Inventory: declared tokens (colors, typography, spacing, elevation, motion
— adapting the DTCG vocabulary to the repo's format), shared components
and usage patterns (the repo's AGENTS.md + the org's pattern library).
This map is the yardstick for the following checks — cite the paths in the
report.

### Step 4 — Check the code in scope

For each file/screen in scope (dif: diff/task; baseline: module):

1. **Tokens vs magic values (P-08)**: grep for hex/rgb/font name/px where
   an equivalent token exists in the Step 3 map → AP-08 (Medium). A value
   repeating 3+ times without a token → token extraction candidate
   (Medium + backlog).
2. **Shared components (P-04)**: reinvented UI duplicating an existing
   shared component (confirm usages with grep/graph) → High finding when
   the duplicate diverges visually, Medium when parallel.
3. **Brand vs DESIGN_BRIEF (P-04 + P-08)**: the code's
   palette/typography/visual tone contradicts the declared identity →
   High finding (breaks the single source of style); declared identity but
   not materialized in tokens → backlog with a token proposal.
4. **UI_SPEC global rules (P-09)**: a global UI pattern violated (e.g.:
   table format, form behavior) → High if it breaks a declared rule;
   Medium if a style divergence.

Severity doubt → the base's table, criterion declared in the evidence.

### Step 5 — Report

- **dif**: findings in the chat (output format) — input for the
  `gm-dev-reviewer`'s visual axis; emits no verdict.
- **baseline**: record `quality/DESIGN_SYSTEM_CHECK_<timestamp>.md` in the
  module (header with provenance: date, module, T1 base version, style
  sources used with paths; findings table; style system map; backlog and
  token/component candidates) + summary in the chat.

## Output format

```text
═══ gm-design-system-check — <mode> ═══
module: <project> · scope: <files/screens or whole module>
style sources: <DESIGN_BRIEF.md | tokens: <paths> | none → needs-style-source>
findings: <N> — Critical <n> · High <n> · Medium <n> · Low <n>
   1. <file:line — P-XX/AP-XX — severity — evidence ≤15 words — fix>
token/component candidates: <list 3+ occurrences or "none">
pendings: <Medium/Low backlog or "none">
artifact: <quality/DESIGN_SYSTEM_CHECK_<ts>.md | chat (dif)>
blocking: <yes — Critical/High present | no>
```

## Edge Cases

- **No tokens and no DESIGN_BRIEF**: `needs-style-source` — don't judge
  style without a source; suggest generating the brief via
  `gm-design-brief` (the domain's skill).
- **Multiple repos in the module**: ask for the target repo (ask) — the
  style map is per repo.
- **Stack without a clear token system**: record the state as a structure
  finding (Medium) and compare against the repo's AGENTS.md — local
  convention precedes general heuristic.
- **T1 base stale/missing**: `foundation: stale/missing` and stop —
  re-research belongs to `gm-domain-research`.
- **DESIGN_BRIEF × repo tokens divergence**: record the divergence as a
  finding and flag it for `gm-doc`/`gm-design-brief` — don't decide which
  one wins.
- **Generated/vendor code**: exclude by default from the baseline (declare
  in the header); in dif, only if the diff touches it.

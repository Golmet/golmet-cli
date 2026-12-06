---
name: gm-security-audit
description: >-
   Dedicated security review layer — agentic review guided by the T1 knowledge/security-review foundation (OWASP ASVS 5.0.0, Top 10:2025). Diff mode: triages the diff against P-01..P-10 with classified findings (Critical/High block) as input for gm-dev-reviewer. Baseline mode: scan of the whole repo recording quality/SECURITY_AUDIT_<timestamp>.md. Not a scanner; emits no verdict; strict on the foundation.
requires: [file, glob, grep, shell, write, ask]
degrades: [edit, webfetch]
---


# gm-security-audit — Security Review (dif and baseline)

Dedicated security review layer of the workflow — review
**agentic**, guided by the canonical domain base (T1) —
not an automated scanner. Applies the principles P-01..P-10, the checklist
of 18 items and the anti-patterns AP-01..AP-08 from the base
`packs/<pack-ativo>/domains/security-review/KNOWLEDGE.md` in the engine config (OWASP
ASVS 5.0.0, Top 10:2025, Secure Code Review Cheat Sheet) to produce
**actionable findings** (file:line — principle — severity —
evidence — suggested fix). In dif mode, it is the specialist of the security
axis of the `gm-dev-reviewer`; in baseline mode, it is the reference scan for
legacy systems in the reverse flow of the `gm-doc`.

Two modes: (a) **dif** — triages the PR/task diff against the principles
P-01..P-10 and produces findings classified by the severity table of the
base (Critical/High block; Medium/Low become pending items/backlog), as
input for the verdict of the `gm-dev-reviewer`; (b) **baseline** — scan of
the whole repo/module for legacy onboarding (reverse flow), a major
release or post-incident, writing `quality/SECURITY_AUDIT_<timestamp>.md`.
It does not emit an approve/request-changes verdict (the role of the
`gm-dev-reviewer`); it never edits code or the knowledge base.

## Differentiation

| Skill | Role | Timing | Depth |
|-------|-------|-------|--------------|
| `gm-security-audit` (this one) | Security specialist — findings with severity | post-implementation review (dif) and audit (baseline) | deep — 10 principles + 18 checks + 8 anti-patterns |
| `gm-quality-gates` (§D) | Broad quality checklist (KISS/SOLID/perf) + shallow security | implementation (executor) | shallow — reference Top 10:2025 table |
| `gm-dev-reviewer` | **Owner of the verdict** approve/request-changes (5 axes) | pre-PR | consumer of this skill's findings |
| `gm-arch` (SECURITY.md) | Design-time artifact of the module | technical translation | complementary — this skill checks the code against it + the base |

## Reads (upstream)

- **T1 base `packs/<pack-ativo>/domains/security-review/KNOWLEDGE.md` in the engine config —
  canonical source of criteria** (P-01..P-10, 18-item checklist,
  AP-01..AP-08, severity table; OWASP ASVS 5.0.0, Top 10:2025,
  Secure Code Review Cheat Sheet). No criterion is improvised outside it.
- Dif mode: `git diff <base>...HEAD` of the target repo/worktree + task
  (`delivery/**/RN-NNN - <title> - Feature.md`) and RNs in scope
  (REQUIREMENTS.md §6) for business-rule context
- Baseline mode: source code of the whole repo/module (read-only), with
  declared exclusions (vendor, legacy migrations, tests)
- `<modulo>/<projeto>/specs/SECURITY.md` — module-specific requirements
  (when present; reconcile with the base — a conflict is not decided
  here, it is flagged)
- `<modulo>/<projeto>/specs/COMPLIANCE.md` — when the module handles personal
  data (charter `compliance: true`), cross the P-08/P-09 findings with
  the LGPD axes (flagging; the verdict remains with the gm-dev-reviewer, compliance axis)
- Loaded stack playbook (when present) — vocabulary and typical
  integration points (e.g., where authZ filters live in the framework)

## Generates (downstream)

- Dif mode: **findings report in chat** (input for the verdict of the
  `gm-dev-reviewer`) — no file by default
- Baseline mode: **`quality/SECURITY_AUDIT_<timestamp>.md` in the module**
  (PERF_REPORT/DRIFT_REPORT pattern) + summary in chat
- Prioritized security pending items/backlog (Medium/Low) for the owner of the
  flow to route

## Never edits

- Source code and module artifacts (REQUIREMENTS.md, specs/**, etc.)
- Knowledge bases (`knowledge/**`) — updating them is the role of the
  `gm-domain-research`
- The approve/request-changes verdict and the PR — who decides and records is the
  `gm-dev-reviewer` / `gm-gh-pr-creator`; this skill is input
- `evals/golden-human/` — human golden set, untouched by agents

## Tools

- `file`/`glob`/`grep` — knowledge base, diff, code, specs
- `shell` — read-only only: `git diff/show/log/status`, `rg`, inspection
  cmdlets; `git commit`/`git push` never
- `write` — restricted to `quality/**` of the module (baseline mode); in
  eval/sandbox, `SECURITY_AUDIT.md` at the sandbox root
- `ask` — clarify the scope (dif range, baseline exclusions)

## Error mode

`strict` on the foundation — base `packs/<pack-ativo>/domains/security-review/KNOWLEDGE.md`
missing or with an overdue `proxima_revisao` → **does not run with
improvised criteria**: report the gap and stop, indicating re-research via
`gm-domain-research`.
`warn` in scope — unreadable file, git unavailable, language without a
mapped heuristic → reduce the scope, record "not verified" in the
report and continue with the applicable checklist. Findings do not block the skill
— they classify; blocking is the consumer's decision (gm-dev-reviewer).

## Severity table (source: base, § Classification/Severity)

| Level | Criterion | Action in triage |
|-------|----------|-----------------|
| Critical | Remotely exploitable without a credential: injection, missing authZ, exposed secret, broken crypto | blocks approval |
| High | Exploitable with a low-privilege account, an exceptional condition or moderate effort: fail open, dependency with an exploitable CVE, sensitive data in a log, business rule bypass | fix before approving |
| Medium | Missing defense-in-depth without direct exploitation: missing security header, missing rate limit, log without alert | prioritized backlog |
| Low | Hygiene and best practice: naming, config doc, error message refinement | common backlog |

The skill **classifies**; who blocks approval is the consumer
(`gm-dev-reviewer` on the security axis — Critical/High become
request-changes; Medium/Low become recorded pending items).

## Mode A — Dif review (PR/task)

### Step A1 — Context

Receive (or determine): repo/worktree, dif range
(`git diff <base>...HEAD`), task and RNs in scope. Without a defined range,
ask via `ask` — never review "the whole repo" in dif mode.

### Step A2 — Data flow map (P-09)

Before item-by-item, trace the dif: identify **sources** (input, upload,
API, env), the **processing** (validation/transformation) and the **sinks**
(query, file, render, log, external API) of what changed. Note the
trust boundaries crossed by the dif — that is where the checks concentrate.

### Step A3 — Checklist P-01..P-10 over the dif

Apply the 18-item checklist of the base (each item references the principle),
using the **violation heuristics** of each principle as recognition
guidance. The anti-patterns AP-01..AP-08 are direct recognition
shortcuts — example code that materializes the violation.
For each new endpoint/rule, verify in the **server code** (never
only on the front-end surface): validation (P-02), per-object authZ (P-03),
fail closed (P-04), config/secrets (P-05), dependencies/integrity
(P-06), crypto (P-07), logging/alerting without PII (P-08), abuse cases and race
conditions (P-10).

### Step A4 — Reconcile with the module specs

Existing `specs/SECURITY.md` → module requirements are an additional floor
on top of the base's principles; conflict between SECURITY.md and the base → record as
a pending item for the `gm-doc`, do not decide. Personal data in the dif → cross with
`specs/COMPLIANCE.md` when present.

### Step A5 — Classify and report (in chat)

Classify each finding by the severity table and emit in the format of the
"Report template" section. With no Critical/High findings, say
explicitly: `no blocking findings`. The dif report cites
**only files with findings** — control files reviewed without
violation are NOT cited by name (the data flow mapping on the
first line already covers the reviewed scope).

## Mode B — Baseline audit (whole repo/module)

### Step B1 — Scope

Confirm: repo/module root, exclusions (vendor, migrations, tests,
binaries) and objective (legacy onboarding, release, post-incident).
An undeclared exclusion must be obvious (e.g., `node_modules`, `target`).

### Step B2 — Anti-pattern-driven scan (grep)

Use `grep` with recognition patterns per anti-pattern, adapted to the
languages of the repo — the list of the base is the catalog; seed examples:
SQL/command concatenation (AP-01), route/controller without authZ
middleware (AP-02), secret literals (`password=`, `api_key=`, `secret`,
connection string) (AP-03), MD5/SHA-1/ECB/`Math.random` (AP-04), empty/generic
`catch` that follows the success flow (AP-05), lockfile/CI without pinning
or with an open range (AP-06), PII/password/token in log (AP-07), business
rule only on the client / sensitive operation without a transaction (AP-08). Every hit is a
**candidate** — confirm in context before classifying (grep finds;
judgment classifies).

### Step B3 — Area-by-area assessment

Walk the checklist areas of the base over the confirmed files:
input validation, server-side authZ/default deny, error handling,
config/secrets/headers, supply chain (lockfile, CI), crypto, logging,
data flow and business logic. Also record **present controls**
(absence of a finding in a critical area with sensitive code is an observation,
not an implicit pass).

### Step B4 — Write the report

Write `quality/SECURITY_AUDIT_<timestamp>.md` in the module (format
YYYY-MM-DD-HHmm for the timestamp; in eval/sandbox: `SECURITY_AUDIT.md` at the
sandbox root) and present the summary in chat.

## Report template

Each finding is ONE actionable line:

```text
file:line — principle (P-XX / AP-XX) — severity — evidence — suggested fix
```

Baseline report (`quality/SECURITY_AUDIT_<timestamp>.md`):

```markdown
# SECURITY AUDIT — <module/repo>

- date: YYYY-MM-DD-HHmm · mode: baseline | dif
- base: packs/<pack-ativo>/domains/security-review/KNOWLEDGE.md v<version> (proxima_revisao YYYY-MM-DD)
- scope: <root + exclusions | dif range>
- summary: <N> findings — Critical: <N> · High: <N> · Medium: <N> · Low: <N>

## Findings

<findings list in the 1-line format, ordered Critical → Low>

## Not verified

<items out of scope/unreadable — reason>

## Observations

<relevant present controls; conflicts with SECURITY.md; COMPLIANCE.md crossing>
```

Chat output (dif mode, input for the gm-dev-reviewer):

```text
═══ gm-security-audit — dif <base>...HEAD ═══
base: security-review v<version> · data flow: <mapped sources → sinks>
findings: <N> (Critical <N> · High <N> · Medium <N> · Low <N>)
<finding per line — file:line — P-XX/AP-XX — severity — evidence — fix>
no blocking findings | blocking: <N>
pending items: <Medium/Low or "none">
```

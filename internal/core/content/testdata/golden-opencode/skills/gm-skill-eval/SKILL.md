---
name: gm-skill-eval
description: >-
   Runs regression tests (evals) on skills from fixtures stored in evals/<skill>/fixture-N/. Each fixture contains a sample input and a criteria.yaml with expected checks. The target skill is invoked with the fixture inputs, the generated output is verified against the criteria, and an EVAL_REPORT_<skill>_<ts>.md report is generated with PASS/FAIL per check. Use when the user asks for "testar skill X", "rodar evals", "verificar regressão", "golden path", or automatically via @gm-workflow-improver and @gm-workflow-builder after skill edits.
requires: [file, glob, grep, shell]
---


# gm-skill-eval — Regression Tests for skills

Runs evals (regression tests) on skills. Each skill has
fixtures in `evals/<skill>/fixture-N/` with:
- `input/` — sample files the skill reads (REQUIREMENTS.md, etc.)
- `criteria.yaml` — checks the generated output must satisfy

## Deterministic runner

Check verification does NOT need an agent. Preference order:

1. **Kit MCP (canonical in session):** `gm_eval` — runs the fixture and writes the
   markdown report to `~/.golmet/eval-reports/`, returning checks +
   `report_path`:
   `gm_eval({ fixture_dir: "…/fixture-001", workspace: "…/output-expected" })`
   (the `workspace` is where the check paths resolve). Check the
   results of recent evals with `gm_eval_reports` — BEFORE looking for
   EVAL_REPORT on the filesystem.
2. **CLI (terminal/CI):** `golmet eval <fixture-dir> --workspace <dir>`
   — the same deterministic checker (DR-017), with the report in
   `~/.golmet/eval-reports/` (clean stdout, report on stderr).

Running the target SKILL inside the sandbox remains an agent flow.

Consistency validation of `registry.yaml` against the disk (ids of
primary_agents/subagents/skills vs files in `agents/`/`skills/`,
resolved references — IMP-027) is the role of the deterministic structural
sweep: `gm_lint` (MCP) / `golmet lint` (CLI) — dead refs (L1),
orphans (L3), stale manifest (L4), ghost components (L6), independent
of fixtures.

## Reads (upstream)

- `evals/<skill>/fixture-N/input/*.md` — sample inputs for the skill
- `evals/<skill>/fixture-N/criteria.yaml` — evaluation criteria
- The target skill (e.g. `skills/gm-datamodel/SKILL.md`) — to understand the workflow
- (Optional) `evals/<skill>/fixture-N/output-expected/` — reference outputs

## Generates (downstream)

- `~/.golmet/eval-reports/EVAL_REPORT_<skill>_<timestamp>.md` — same
  destination as the `golmet eval` CLI (kit machine state, outside the config;
  retention of 50 reports by mtime)
- `~/.golmet/eval-trends/trends.json` (append-only, score history —
  outside the reports folder so it does not suffer the CLI retention)
- Temporary sandbox in
  `~/.local/state/opencode-eval/sandboxes/<skill>/<fixture>/` (destroyed
  after the eval; %TEMP% is unstable — see Edge Cases)

## Never edits

- Skills or agents (read-only)
- Fixtures (they are versioned, never altered by the eval)
- Workflow module artifacts
- registry.yaml
- **`evals/golden-human/` (IMP-100) is untouched by agents** — human golden set: reading ok; writing ONLY by the human operator; single exception (initial seed) already consumed. Agent fixtures live in `evals/<skill>/fixture-N/`.

## Tools

- `read` (read fixtures, criteria.yaml, target skills)
- `glob` (list fixtures per skill)
- `grep` (check presence/absence of patterns in the output)
- `question` (confirm dry-run or execution mode)
- `write` (write the eval report)
- `skill` (optional — invoke the target skill with the fixture inputs)

## Error mode

`interactive` — if a fixture has no criteria.yaml or inputs, skip with
warning. If the target skill does not exist, error. If the gh CLI fails (for
gm-gh-* skills), guide but do not block.

## Execution modes

| Mode | How to run | Behavior |
|------|-----------|---------------|
| Specific fixture | MCP `gm_eval` or CLI `golmet eval <fixture-dir> --workspace <dir>` | Runs the exact fixture |
| Specific skill | glob on `evals/<skill>/fixture-*/criteria.yaml` → `gm_eval` per fixture | Runs only the skill's fixtures |
| Full corpus | CLI `golmet eval --all --fixtures-root <root> --workspaces-root <root>` (mirrored workspaces) — or `gm_eval` in a loop | Runs fixtures of all skills with evals |
| Only changed | Agentic: `git diff` detects modified skills → `gm_eval` on their fixtures (no dedicated flag) | Runs only what changed |
| Human golden set (IMP-100) | Fixtures `evals/golden-human/case-*` when the corpus exists in this installation — writing ONLY by the human operator | Included in the full corpus when present |

## Workflow

### Step 1 — Determine the target

Use `glob` to list `evals/<skill>/fixture-*/criteria.yaml`.
Filter according to the mode ("Execution modes" table above).

### Step 2 — For each fixture, execute:

#### 2a. Read criteria.yaml

Read the criteria file. Identify:
- `inputs_required`: files that must exist in `input/`
- `checks`: list of checks

#### 2b. Read inputs

Confirm all `inputs_required` exist in `input/`.
If any is missing, the fixture is SKIPPED (it does not abort the whole eval).

#### 2c. Run the target skill in a sandbox (MANDATORY)

Every executable fixture runs in an **isolated sandbox**. NEVER invoke the skill
pointing at real module artifacts. For skills with an inaccessible
external dependency (gh CLI without auth, etc.), use dry-run declared in the report.

**Sandbox algorithm:**

1. **Create the sandbox:** `SANDBOX = ~/.local/state/opencode-eval/sandboxes/<skill>/<fixture>/module`
   - Remove the directory if it exists (previous run)
   - Copy ALL the content of `input/` into `SANDBOX`
     preserving the structure (REQUIREMENTS.md sits at the sandbox module root)
2. **Invoke the skill:** load the target skill via the `skill` tool and instruct:
   - Module root = `SANDBOX` (absolute workdir)
   - Read inputs from `SANDBOX`/`<file>`
   - Write outputs relative to the module root (e.g. `SANDBOX/specs/DATA_MODEL.md`)
   - Non-interactive mode: do NOT use `question`; on ambiguity, generate a PEND-XXX
     in the output as the skill would in production
3. **Collect outputs:** everything that exists in `SANDBOX` and did not exist in `input/`
4. **Verify checks:** resolve the `criteria.yaml` paths against `SANDBOX`
5. **Preserve on FAIL:** if there is a broken `error` check, move the
   sandbox to `~/.golmet/eval-reports/sandbox-<skill>-<fixture>-<ts>/` for
   debugging; otherwise, destroy the sandbox

**Check paths are always relative to the module root** (`specs/DATA_MODEL.md`
means `SANDBOX/specs/DATA_MODEL.md`).

#### 2d. Verify checks

For each check in `criteria.yaml`, evaluate:

| Type | Verification method |
|------|----------------------|
| `file_exists` | The output file was generated at the specified path |
| `section_exists` | The output contains the exact markdown section |
| `contains` | The output contains the text/pattern (grep) |
| `not_contains` | The output does NOT contain the text/pattern (grep) |
| `table_has_columns` | The markdown table has the listed columns |
| `no_todos` | Output contains none of the patterns (TODO, FIXME, etc.) |
| `frontmatter_valid` | Output starts with `---\n` and ends with `\n---` |
| `reference_match` | Output differs from the baseline in `output-expected/` beyond tolerances |
| `id_sequence` | IDs (RN-XXX etc.) appear in ascending order of first appearance |
| `cross_ref` | Every ID cited in the output exists in the source files |
| `mermaid_valid` | Mermaid blocks have a declared type, closed fences and balanced braces |
| `line_count_range` | Output has between min and max lines (catches truncation and hallucination) |
| `section_order` | Mandatory sections exist AND appear in the specified order |
| `dir_has_files` | The directory contains at least 1 file (for outputs with a date in the name, e.g. meetings/YYYY-MM-DD-NN.md) |
| `not_file_exists` | The file was NOT generated (abort/non-invention contract: the skill must refuse to create the artifact) |

**`reference_match` rules:** line-by-line comparison after normalization —
remove timestamps and dates in any common format (`\d{4}-\d{2}-\d{2}`,
`\d{2}/\d{2}/\d{4}`, `\d{2}:\d{2}`), trailing spaces, multiple consecutive blank lines
(collapse to 1) and key order in YAML front matter.
Differences beyond that = FAIL. If there is no baseline (`output-expected/`
absent), the check is SKIPPED with warning.

**Parameters of the semantic checks (layer 2):**

```yaml
# Ordem crescente de primeira aparição dos IDs no output.
# Uso: documentos onde as RNs são documentadas em sequência (DATA_MODEL,
# ACCEPTANCE_CRITERIA). NÃO aplicar em docs ordenados por dependência
# (TASKS) — lá a ordem das tasks não é a ordem das RNs.
- type: id_sequence
  path: "specs/DATA_MODEL.md"
  pattern: "RN-(\\d+)"        # regex com capture group do número
  allow_gaps: true            # false = não pode pular números entre aparições
  severity: error

# Todo ID citado no output deve existir em pelo menos um arquivo de origem.
# Pega RN alucinada (ex: RN-999 que não existe no REQUIREMENTS).
- type: cross_ref
  path: "specs/DATA_MODEL.md"
  pattern: "RN-(\\d+)"
  sources: ["REQUIREMENTS.md"]   # paths relativos ao module root do sandbox
  severity: error

# Blocos ```mermaid no output: tipo declarado na 1ª linha do bloco
# (erDiagram, flowchart, sequenceDiagram, etc.), cercas fechadas,
# chaves/colchetes balanceados. Não é parser completo — pega quebras óbvias.
# IMPORTANTE: linhas de relacionamento mermaid (contêm `--`, ex:
# `A }o--|| B : label`) usam `}` na sintaxe — EXCLUIR da contagem de chaves.
- type: mermaid_valid
  path: "specs/DATA_MODEL.md"
  severity: error

# Quantidade de linhas do output dentro da faixa. Pega truncamento
# (abaixo do min) e inflação/alucinação de conteúdo (acima do max).
# Definir faixa com folga a partir do baseline.
- type: line_count_range
  path: "specs/DATA_MODEL.md"
  min: 100
  max: 400
  severity: warning

# Seções obrigatórias existem E na ordem especificada (primeira aparição
# de cada seção deve ser crescente). Subconjunto de section_exists + ordem.
- type: section_order
  path: "specs/DATA_MODEL.md"
  sections:
    - "## 1. Diagrama Entidade-Relacionamento"
    - "## 2. Tabelas"
    - "## 3. Decisão de armazenamento"
  severity: error
```

(criteria.yaml example kept verbatim as a code block — the `sections:` values are fixture data checked against existing artifacts.)

Each check may have severity `error` (blocking) or `warning` (non-blocking).

#### 2e. Collect the result

For each check: PASS, FAIL (error), WARN (warning), or SKIPPED.

### Step 3 — Generate the report

Write `~/.golmet/eval-reports/EVAL_REPORT_<skill>_<ts>.md`:

```markdown
# EVAL REPORT — <skill>

> **Date:** DD/MM/YYYY HH:MM
> **Mode:** <all | skill | fixture>
> **Overall result:** ✅ PASS | ⚠️ WARNINGS | ❌ FAILURES

## Results per skill

### <skill> (<N> fixtures)

#### fixture-001: <name>

| # | Check | Type | Result | Severity |
|---|-------|------|-----------|------------|
| 1 | file_exists: specs/DATA_MODEL.md | file_exists | ✅ PASS | error |
| 2 | contains: RN-001 | contains | ✅ PASS | error |
| 3 | contains: RN-002 | contains | ❌ FAIL | error |

**FAIL #3 details:**
Pattern `RN-002` not found in `specs/DATA_MODEL.md`

---

#### fixture-002: <name>
...
```

### Step 4 — Update trends.json

Append to `~/.golmet/eval-trends/trends.json` (never rewrite old entries):

```json
{
  "<ISO-8601-timestamp>": {
    "trigger": "manual | workflow-improver | workflow-builder | pre-publish",
    "mode": "all | skill | fixture | changed",
    "skills": {
      "<skill>": { "score": 0.92, "passed": 11, "failed": 1, "skipped": 0 }
    }
  }
}
```

`score = passed / (passed + failed)` — SKIPPED checks do not enter the calculation.

### Step 5 — Display the summary

Display in the compact format:

```
══════ gm-skill-eval — report ══════

gm-datamodel: 2 fixtures, 8/8 PASS ✅
gm-taskspec: 1 fixture, 6/6 PASS ✅
gm-gh-issue-creator: 1 fixture, 3/5 PASS, 2 SKIPPED ⚠️

Overall: 4 fixtures, 17/19 PASS, 2 SKIPPED
```

If there are FAILs with severity `error`, suggest reverting the change in the skill
or fixing the prompt. FAILs with severity `warning` are informational.

## Edge Cases

- **Skill without fixtures:** warn that there is no eval coverage for the skill
- **Fixture without criteria.yaml:** SKIP with warning
- **Missing input:** SKIP with warning (specify which input)
- **Multiple skills in the same eval:** process in sequence, one at a time
- **Skill that cannot be executed** (external dependency without auth, e.g. gh CLI):
  record `execution: SKIPPED (dry-run)` in the report and evaluate only the
  structural checks of the input — never invoke real external systems
- **Skill refuses to run in the sandbox** (e.g. requires the root CONSTITUTION.md):
  copy minimal support files into the sandbox; if it still fails,
  record `execution: FAILED (sandbox-unsupported)` — do not bypass by running
  outside the sandbox
- **"Only changed" mode without git diff available:** warn and run the full corpus (or the target skills indicated by the operator)
- **Orphan previous sandbox:** sandbox creation always starts by removing
  the previous directory — execution is always idempotent
- **Encoding:** read ALL .md files as explicit UTF-8 (PowerShell 5.1
  without a flag decodes as ANSI and corrupts "ã/ç/é", falsely breaking
  section and reference_match checks)
- **Regex in a PowerShell array literal:** `"a","b","c" + [char] + "d"` inside
  `@()` produces separate elements (comma precedes `+`) — build
  composite strings into a variable before the array
- **PowerShell variables are case-insensitive:** `$R` (results) and `$r`
  (file content) are THE SAME variable — a `Get-Content` overwrites
  the checks array and `String += PSObject` fails with `op_Addition`. Use
  distinct names (e.g. `$CKS` for checks, `$doc` for content)
- **NEVER name functions after native alias names** (`rd`, `ri`, `gc`,
  `gi`, `sc`, `gw`, `sal`, `saps`...): **aliases beat functions** in
  PowerShell — `function Rd {...}` is IGNORED and `Rd file` executes
  `Remove-Item file`, DELETING the file (real incident: 1 fixture input
  deleted; recovered via git checkout). Safe names: `ReadDoc`,
  `AddCheck`, `GetIdList`. After any "impossible" script
  behavior, suspect an alias collision BEFORE blaming the environment
- **Sandbox in %TEMP% can be unstable** (sync/AV may revert files
  between invocations, identity-specific). Default sandbox base:
  `~/.local/state/opencode-eval/sandboxes/` (outside %TEMP%). Workaround
  for a stubborn file: write with a `.staging` name and `Rename-Item`
- **Documentation fallback:** if the sandbox is unavailable, the checks
  can run against `output-expected/` as module root (same frozen
  content) — record `execution: baseline-mode` in the report

## Commit format

```
test(eval): add skill eval report for <skill>
```

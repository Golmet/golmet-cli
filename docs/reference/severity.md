<p align="center">English | <a href="severity.pt-br.md">Português (Brasil)</a></p>

# The severity contract (error | warning | info)

Every deterministic finding of the kit — `golmet validate`, `golmet lint`,
`golmet doctor` and the MCP mirrors (`gm_validate`, `gm_lint`, `gm_doctor`)
— carries ONE of three severities, always lowercase:

| Severity | Semantics | Verdict |
|---|---|---|
| `error` | breaks the contract or the render | **changes the verdict in strict mode** — `golmet validate` exits 1; `golmet lint` exits 2 (and also exits 2 on `warning` when `--strict` is on) |
| `warning` | quality/state drift that does not break the flow | **advisory + worklist** — reported, never blocks by default; `lint --strict` promotes warnings to blocking (opt-in) |
| `info` | purely informative observation | **never changes the verdict** — present so agents can attach context without noise policing |

The vocabulary is kit-wide: all JSON outputs of the core emit exactly
`"error"`, `"warning"` or `"info"` (never `Error`, `WARNING`, `critical`,
emoji glyphs). Skill-side components that classify findings
(`gm-decision-audit`, `gm-drift-detector`, ...) MUST adopt the same
lowercase vocabulary in their outputs — this document is the contract they
follow; the core cannot enforce them (they run in the engine layer).

## Compatibility aliases (1 release)

Consumers that receive findings from third-party or legacy sources can
normalize labels with `core.NormalizeSeverity` (kit internal) or the table
below. The kit never EMITS anything but lowercase; the aliases exist so
filters keep working during the transition and are removed after one
release cycle:

| Incoming label | Canonical |
|---|---|
| `error`, `Error`, `ERROR`, `err` | `error` |
| `warning`, `Warning`, `WARNING`, `warn` | `warning` |
| `info`, `Info`, `INFO`, `inf` | `info` |
| emoji-severity glyphs (🟢/🟡/🔴 — skill-side prose) | not aliased — skills must migrate to the lowercase vocabulary |

Unknown labels normalize to empty — the caller decides the default;
severity is never invented.

## The verdict flags

- `golmet validate` — **strict by default**: any `error` → exit 1.
  `--tolerant` degrades H4/H7 to `warning` (worklist suffix on the
  message). `--tolerant` and explicit `--strict` are mutually exclusive.
- `golmet lint` — tolerant by default: only `error` blocks (exit 2);
  warnings are advisory. `--strict` (opt-in) makes `warning` block too.
  The kit's own CI consumes lint as data and greps for errors — same
  semantics.
- `golmet doctor` — read-only checklist; everything it surfaces from the
  validate engine arrives as warning (it runs the scan in tolerant mode);
  `doctor` never blocks.
- MCP tools have no exit code: `gm_validate.ok = (0 errors)`;
  `gm_lint.ok = (0 errors)` — warnings are consultive counts.

## validate — the §9 grammar (H1–H10 hard · S1–S6 soft · C1 container)

| Rule | Severity | Statement | Emitted by |
|---|---|---|---|
| H1 | error | a PEND never anchors a Feature (`anchor: PEND-XXX`) | validate |
| H2 | error | IDs unique and immutable (duplicate / renamed with ID) | validate |
| H3 | error | Feature `ready`/`done` requires an `active` anchor RN | validate |
| H4 | error → **warning** under `--tolerant` | RN `active` requires ≥1 parseable evidence | validate |
| H5 | error | required front matter present and parseable (Charter, Feature, `golmet.yaml`) | validate |
| H6 | error (grammar) / **warning** (index unreadable or write-failed — cache, prose is canonical) | states in the vocabulary; only legal transitions | validate |
| H7 | error → **warning** under `--tolerant` | every piece of evidence parses; the hash resolves in exactly 1 charter repo | validate |
| H8 | error | an accepted ADR is immutable (section hash ≠ index) | validate |
| H9 | error | a `stale` Spec requires `reason: CR-XXX` | validate |
| H10 | error | cross-references resolve — every cited `RN/PEND/CR/ADR/CAND/IMP` exists | validate |
| S1 | warning | CR `implemented` with a `stale` Spec (overdue propagation) | validate · doctor |
| S2 | warning | evidence hash ≠ repo HEAD (refresh worklist) | validate · doctor |
| S3 | warning | a skill's `requires` not satisfied by the detected engine | validate |
| S4 | warning | legacy evidence without a hash | validate |
| S5 | warning | a kit capability (`kit.jev`/`kit.graph`) declared and absent | validate |
| S6 | warning | `PROPAGATION_STATUS.md` carries pending propagation entries — reconcile with the gm-cr-propagation-guard | validate |
| C1 | error | container: product declared in `products:` without a dir on disk | validate (container context only) |

## lint — the structural layers (L1–L15)

| Check | Severity | Statement |
|---|---|---|
| L1 | error | dead reference: path cited in backticks/link that exists in no known root |
| L3 | warning | orphans: config files with no provenance |
| L4 | error | stale content-manifest entry (file no longer exists) |
| L4 | warning | `.golmet/manifest.json` unreadable (state can't be checked) |
| L5 | warning | structural names outside kebab-case ASCII |
| L6 | error in `coredata/full` / warning in docs & AGENTS.md | ghost `gm-*` component cited but not in the registry (live contract vs historical prose) |
| L7 | error | folder structure outside the declared canonical tree |
| L7-size | warning | oversized single aggregate (DATA_MODEL > 800 lines; early-candidate thresholds) — split recommendation, no grammar yet |
| L8 | warning | definitive lost the declared structural minimum vs its kit template |
| L8 | error | kit template missing from the binary embed (environment error) |
| L9 | error | stack-templates registry schema violation (materialized + in-pack registries) |
| L10 | error / warning | state-pack internals: working copy without `pack.yaml` = error; rule without trigger, pattern type outside the EN taxonomy, `domains/` without INDEX/KNOWLEDGE = warning |
| L11 | warning | broken/malformed Mermaid diagram (heuristic, render quality) |
| L12 | error | encoding/broken text: invalid UTF-8, U+FFFD, double-encoded accents, UTF-16 BOM |
| L12 | warning | UTF-8 BOM (IMP-096 — no BOM) |
| L13 | warning | language anchors: PT-BR doc linking an EN destination when the PT counterpart exists |
| L14 | error | i18n reinforcement: full agents missing the artifact-locale/language obligation markers |
| L15 | error | front matter YAML not parseable (the unquoted `X: Y` value pattern) |

## The JSON envelope (report shape v1)

The JSON outputs of validate and lint share one versioned envelope:

```json
{
  "report": {
    "kind":    "validate | lint",
    "version": "1.0",
    "scope":   "<absolute workspace path>",
    "summary": { "...kind-specific counters..." }
  },
  "findings": [ { "severity": "error|warning|info", "...": "..." } ]
}
```

- `kind` — `"validate"` (the §9 grammar over a workspace/container) or
  `"lint"` (the structural sweep). One engine = one kind.
- `version` — the envelope+finding shape version. It changes only when a
  field is removed or re-typed; additive changes bump the minor.
- `scope` — the absolute path of the swept root.
- `summary` — per-kind counters (validate: context, files, entity counts,
  errors/warnings/info; lint: errors/warnings/by_check).
- `findings` — every finding with the lowercase `severity` and a
  non-empty actionable `fix` (for `error`/`warning` — the fix-consistency
  suite enforces it in CI; `info` may omit it).

### Deprecation of the previous shapes (removed after 1 release)

| Surface | Old shape (v0) | Now | Consumers |
|---|---|---|---|
| `golmet validate --json` | flat JSON **array** of findings | envelope (`kind: validate`); findings flattened `errors → warnings` in order | migrate to `.findings`; the old array is gone |
| `golmet lint --json` | flat report object (workspace/findings/errors/warnings/by_check at the root) | envelope (`kind: lint`); the flat fields moved into `report.summary` | migrate to `.report.summary` + `.findings` |
| MCP `gm_validate` / `gm_lint` | own payload shapes (`ok`, capped lists, totals) | **unchanged legacy fields kept** + additive `report` envelope field | keep reading the legacy fields — they stay; adopt `report` when convenient |

The MCP payloads keep their legacy fields indefinitely (the agent-facing
contract is stable); the CLI flags are the versioned surface — breaking
shape changes there happen only with a `version` bump and a deprecation
note here, never silently.

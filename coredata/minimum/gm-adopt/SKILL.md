---
name: gm-adopt
description: Leads the adoption of the GOLMET format by an existing workspace — 7-step handshake with the kit (dry-run → judgment → gates → apply → validate tolerant → correction → strict), agent leads and kit executes.
requires: [file, shell, kit]
degrades:
  ask: chat-stop
kit:
  checkpoints: each-step validate
---
# gm-adopt — GOLMET format adoption for an existing workspace

Leads the migration of an existing product workspace (prior documentation in
any arrangement) to the GOLMET METHODOLOGY, using the kit handshake. The central
rule: **agent leads, kit executes** — the agent investigates, proposes and
asks gates (judgment); the kit executes the deterministic transforms and
validates (sole writer of the index and the scaffold).

## References

- States and transitions of each entity: METHODOLOGY §7 (§7.1 Charter — §7.9 Candidate)
- Evidence grammar: METHODOLOGY §5
- Structured errors with `fix:`: METHODOLOGY §11
- Two-level enforcement (H/S): METHODOLOGY §9

## Reads (upstream)

- `<Product>/PROJECT_CHARTER.md` and the other existing workspace documents (read-only in this phase)
- Code repos registered in the charter — for evidence re-pin (current hash)
- The workspace `golmet.yaml` (if it already exists)

## Generates (downstream)

- `golmet.yaml` + `golmet.index.json` — ALWAYS via the kit (`golmet adopt --apply`), never written directly by the agent
- Surgical edits to the prose (directives `> state:`, hash-backed evidence, charter front matter) — written by the agent, validated by the kit
- Migration tracking table per product (record of the owner and the state)

## Never edits

- `golmet.index.json` — the sole writer is the kit (D2); the agent edits the directive in the prose and the kit rebuilds the index
- Business decisions without a gate — no state changes without human confirmation when there is reasonable doubt
- The prose beyond what adoption requires — migration is not content rewriting

## Capabilities

- `file` — read the existing prose, edit directives/evidence/front matter
- `shell` — run the kit commands (`golmet adopt`, `golmet validate`, `golmet doctor`) and query the repos' Git (hash/HEAD for evidence re-pin)
- `kit` — the kit is an operational precondition of this skill (`adopt`/`validate`/`doctor` commands); without the kit installed, instruct installation and stop — never improvise a manual transform
- `ask` — human confirmation gates (no native ask: ask in the chat and STOP — never guess)

## Error mode

`strict` — a pending judgment is never resolved by inference; each unanswered
gate interrupts the step with the pending item recorded. Never run `--apply`
with unconfirmed gates (assisted mode). The kit's structured errors carry
`fix:` — follow the suggested correction in the loop.

## The handshake (7 steps)

The migration unit is the **PRODUCT** (workspace), not the person — each
product crosses over when its owner opts in; coexistence of workspaces in a
migration window is normal state, not exception.

```
1. KIT     golmet adopt --dry-run      → conformance report (pure read, ZERO writes)
2. AGENT   leads: prioritizes gaps, investigates code to re-pin evidence,
           proposes states (superseded by which? ready or not?) — judgment
3. HUMAN   confirms gates (ask/PR): charter confirmed? RN becomes dropped? normalize layout?
4. KIT     golmet adopt --apply --charter-status confirmed --keep-legacy-layouts
           → executes the deterministic transform of the DECLARED choices (golmet.yaml + index)
5. KIT     golmet validate --tolerant  → window bridge (evidence rules degraded to WARNING)
6. AGENT   fixes what validate flagged — kit loop (agent writes, kit checks)
7. CI      validate --strict enters the product's Action ONLY when the owner declares the
           migration complete (human gate, recorded in the tracking table)
```

### Step 1 — Dry-run (pure read)

Run `golmet adopt --dry-run` on the workspace. The report lists: charters
without `status:`, evidence without hash, active RNs without parseable
evidence, duplicated IDs, legacy layout variants detected (e.g. a feature in
its own folder). **No writes happen in this step.** Present the report to
the product owner in direct language: what is compliant, what needs
judgment, what the kit resolves on its own.

### Step 2 — Steering (agent judgment)

With the report in hand, steer the prioritization:

- **Prioritize gaps** that block the `--apply` (missing charter front
  matter, duplicated IDs) before the cosmetic ones.
- **Evidence re-pin:** for each piece of evidence without hash or stale,
  investigate the code in the repo (Git) and build the canonical evidence
  `[path:line @hash]` — the kit NEVER picks the hash on its own (re-pin is
  judgment: which is the right line supporting the RN?).
- **Propose states:** for each RN/PEND/CR/ADR in the old prose, propose the
  initial directive (`> state: draft`, `> state: open`, ...) and, where a
  rule is superseded, propose `> state: superseded → RN-XXX` — choosing the
  successor is the agent's job, confirming it is human.
- Mark what is mechanical (the kit resolves it in the `--apply`) vs what
  needs a decision (becomes a gate in step 3).

### Step 3 — Human gates

Confirm via `ask` (no native ask: ask in the chat and STOP — never guess)
— group ALL pending gates into a single question block:

- May the charter be born `confirmed`? (METHODOLOGY §7.1 precondition: §1
  registers each repo with path + branch + frozen HEAD)
- RNs out of force: `dropped` (with reason in the body) or `superseded`
  (citing the successor)? `dropped` never reverts.
- Legacy layout variants: normalize now or keep (validate accepts both and
  recommends normalization)?
- RNs without sufficient evidence: remain `draft` (the H4 requirement only
  hits `active`) or go to the step 6 worklist?

No gate confirmed, no `--apply`.

### Step 4 — Apply (kit executes)

With the gates confirmed, run the apply declaring the choices:

```
golmet adopt --apply --charter-status confirmed --keep-legacy-layouts
```

The kit executes the deterministic transform of the DECLARED choices: it
creates `golmet.yaml` + `golmet.index.json` from the prose. The agent never
writes the index or the scaffold directly — if a choice was missing in the
apply, go back to step 3 and re-apply; never edit the index by hand.

### Step 5 — Validate tolerant (window bridge)

Run `golmet validate --tolerant`: evidence rules (H4/H7) stay degraded to
WARNING with a worklist while the product is in the migration window. This
lets the product stay alive during adoption without blocking the whole flow
over still-unresolved gaps.

### Step 6 — Correction loop

For each item on the tolerant worklist: the agent fixes the prose
(directive, evidence with re-pinned hash, front matter), the kit validates
again. Repeat until the worklist of blocking items empties. Structured
errors carry `fix:` — follow it. **Kit checkpoint (`each-step: validate`):**
every step that writes prose is followed by `golmet validate` — never
accumulate many edits without validating.

### Step 7 — Strict (completion gate)

When the owner declares the migration complete (human gate), the
`golmet validate --strict` enters the product's Action/CI — from then on the
evidence rules become HARD again. The kit imposes no deadline: the gate is
human and recorded in the tracking table.

## Assisted vs unassisted mode

| Mode | How it works |
|---|---|
| **Assisted** (default) | The agent leads the 7 steps with human gates at every judgment decision |
| **Unassisted** | `golmet adopt --apply` without an agent works (for those who just want in fast): pending judgments stay in the kit's report and the `validate` lists the remaining gaps — the owner resolves them later, still with a human gate to conclude |

This skill operates the assisted mode. If the operator asks for
unassisted, point to the direct command and do not run gates — but never
declare the migration complete (step 7) without human confirmation.

## Per-product tracking table

Keep (in the migration window team/owner's record) the state of each
product:

| Product | Owner | State (coexisting · migrated · cut off) |
|---|---|---|
| *(product)* | *(owner)* | coexisting |

- **coexisting** — in the window: tolerant active, strict not yet in
- **migrated** — owner declared completion; strict in CI
- **cut off** — legacy of the previous format removed (physical removal of
  the previous workflow only after proven disuse, never calendar)

## Post-migration proof

Before declaring completion, run `golmet doctor` and confirm: behavioral
parity with the previous flow (same states, same rules), coherent `format`
version, kit capabilities (`kit.jev`/`kit.graph`) declared present or
degraded with warning, and zero errors in the validate strict.

## Edge Cases

- **Workspace without a charter** — adopt creates the minimal scaffold; the
  charter is born `draft` and only rises to `confirmed` at the step 3 gate
  (with §1.1 filled in).
- **Duplicated IDs in the old prose** — the kit reports it; disambiguation
  is the agent's job (IDs are unique and immutable — H2): renaming a section
  with an ID breaks the history; if two contents shared an ID, separate
  them and cite the provenance.
- **Evidence pointing to a repo outside the charter** — H7 requires the hash
  to resolve in exactly 1 charter §1 repo; fix the charter (gate) or the
  evidence before the apply.
- **Product without a defined owner** — do not start: adoption is opt-in
  per product with an owner; record the pending item and move on to the
  next product.
- **Kit missing or old version** — stop with installation/update
  instructions (`golmet update`); never simulate the transform by hand.
- **Unanswered questions** — record the pending item and interrupt the
  step; resumption restarts from the dry-run (idempotent, pure read).

## Commit format

```
docs: adopt golmet format for <product> (dry-run → apply → tolerant)
```

---

compatibility: multi-engine

> **Checkpoint degradation:** the `each-step: validate` checkpoints depend on the golmet kit being available — without the kit this skill does NOT operate (the deterministic transform is the kit's exclusive role; the agent never simulates it). Install/update the kit (`golmet update`) before leading the adoption.

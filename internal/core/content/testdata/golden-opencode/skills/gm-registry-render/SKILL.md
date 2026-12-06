---
name: gm-registry-render
description: >-
   Generates the ARCHITECTURE.md views (Mermaid diagrams, agent/skill/domain tables) and the subagent tables of the primary agents from the canonical registry.yaml manifest (T5). Reads the YAML, builds the delegation graphs and replaces the blocks delimited by BEGIN_REGISTRY/END_REGISTRY. Idempotent. T5 source of truth.
requires: [file, edit, glob, grep, ask]
degrades: [webfetch]
---


# gm-registry-render — Registry View Renderer

Reads `registry.yaml` and regenerates the structural sections of `ARCHITECTURE.md`
and the subagent tables of `agents/gm-req.md`, `agents/gm-doc.md`,
`agents/gm-dev.md` and `agents/gm-devops.md` inside the
`<!-- BEGIN_REGISTRY -->` / `<!-- END_REGISTRY -->` markers.

## Reads (upstream)

- `<config-root>/registry.yaml` — canonical manifest (essential)
- `<config-root>/ARCHITECTURE.md` — target file (to locate the markers)
- `<config-root>/agents/gm-req.md` — target file (to locate the markers)
- `<config-root>/agents/gm-doc.md` — target file (to locate the markers)
- `<config-root>/agents/gm-dev.md` — target file (to locate the markers)
- `<config-root>/agents/gm-devops.md` — target file (to locate the markers)

## Generates (downstream)

- Replaces blocks in `<config-root>/ARCHITECTURE.md`:
  - Layer diagram (Mermaid flowchart BT) §1
  - Interaction diagram (Mermaid flowchart LR) §2
  - Primary agents table §3
  - Subagents table §4
  - Skills-per-domain table §5
  - Domain taxonomy §6
- Replaces blocks in `<config-root>/agents/gm-req.md`, `gm-doc.md`, `gm-dev.md` and `gm-devops.md`:
  - Subagents table

## Never edits

- Narrative sections outside the `<!-- BEGIN_REGISTRY --> / <!-- END_REGISTRY -->` markers
- Skills, agents, or any other configuration file
- Module artifacts

## Tools

- `file` (read registry.yaml, ARCHITECTURE.md, gm-req.md, gm-doc.md, gm-dev.md)
- `edit` (replace delimited blocks)
- `ask` (confirm dry-run or apply)

## Error mode

`interactive` — shows the diff between the current block and the generated one before applying.
If registry.yaml does not exist, aborts with the instruction to create it first.
If the markers are not found in the target files, aborts and guides.

## Edge Cases

- **Unparseable registry.yaml (invalid YAML):** **ABORTS** without touching any view — report the parse line/error and guide fixing the manifest first; outdated views are preferable to corrupted views.
- **Missing `BEGIN_REGISTRY`/`END_REGISTRY` markers in a target file:** aborts and guides — never create blocks on your own; if only one target lacks the markers, abort the whole batch and report which files are irregular.
- **Duplicate id within the same collection** (`subagents` or `skills`): aborts and reports — the render does not decide which entry prevails. Double registration ACROSS collections (same id in `subagents` and `skills` — e.g., next) is a legitimate pattern and is not an error.
- **Mermaid node ID collision (two nodes with the same `S<N>`):** the second `S<N>` overwrites the first node's label and the diagram renders wrong. The render NEVER emits a repeated ID: IDs are regenerated from the full list in one deterministic pass (View A rule); when detecting a collision with the previous view, renumber nodes, edges and class in the same pass and report the correction.
- **Manual content outside the blocks:** narrative sections outside the markers (incl. manual edits inside the ARCHITECTURE.md) are **preserved** — the render replaces ONLY the content between `BEGIN_REGISTRY`/`END_REGISTRY`.
- **Registry outdated vs. disk (skill/agent on disk without a record):** render what exists and report the orphans (`registry:agentes_em_disco_registrados` / `registry:skills_em_disco_registradas`) — registering a new component is `gm-workflow-builder`'s job, not this render's.
- **Pending reference (delegates/invokes points to a nonexistent id):** report as dangling and abort the gate (`registry:referencias_resolvem`) — never silence the broken reference.
- **Double registration in the skills layer (§1):** skills also registered as subagents (next, progress, cr-propagation-guard, tasks-pending) do NOT get their own node in the diagram's L5 layer — they count in the `<N> skills` label and are represented by the corresponding subagent (L4). Every other registered skill gets a node.
- **Self-invokes (double-registration legacy):** self-referencing `invokes` renders `—` in the §4 "Invokes skills" column and does NOT generate an edge — never emit an empty edge (`X --> ` with no target).
- **§5 numbering:** number the sub-tables `### 5.<N>` sequentially following the display order in the document (5.1, 5.2, …) — never reuse the registry's internal order.
- **Encoding:** always write UTF-8 without BOM; NEVER produce mojibake (`ÔÇ—`, `'`, `€`, `§`). Pre-existing mojibake inside the block is sanitized in the same pass.

## Workflow

### Step 1 — Read registry.yaml

Read the `registry.yaml` file. Identify:

- `primary_agents` — each with `id`, `delegates`, `invokes_direct`
- `subagents` — each with `id`, `owner`, `available_to`, `registered_by` (legacy), `invokes`
- `skills` — each with `id`, `domain`, `description`
- `domains` — each with `orchestrator`, `skills`

Build the graphs internally:
- `primary → subagents` (via `delegates`)
- `subagent → skills` (via `invokes`)
- `domain → skills` (via grouping)

### Step 2 — Generate views

Generate each view in the format specified below, using the registry data.

#### View A — Layer diagram (Mermaid flowchart BT)

```
flowchart BT
    subgraph L5["5. Skills (<N> skills)"]
        direction TB
        S1["gm-xxx (Domain)"]
        S2["gm-yyy (Domain)"]
    end
    subgraph L4["4. Subagents (<N>)"]
        direction TB
        SA1["@gm-xxx<br/>short desc"]
    end
    subgraph L3["3. Primary Agents"]
        REQ["gm-req.md"]
        DOC["gm-doc.md"]
        DEV["gm-dev.md"]
        OPS["gm-devops.md"]
    end
    REQ --> SA1
    DOC --> SA2
    SA1 --> S1 & S2
```

**Skill node ID assignment (`S<N>`) — deterministic anti-collision rule:**

1. Build the full node list BEFORE assigning any ID: all registered skills except the double-registered ones (edge case above), ordered by the order of the `domains:` keys in registry.yaml and, within each domain, by the order of the domain's `skills:` list.
2. Assign `S1..SN` sequentially over that list in a SINGLE pass — strictly unique IDs.
3. NEVER derive an ID from the previous view ("next free ID" against a stale snapshot) — the numbering is ALWAYS regenerated from the full list: same tree, same output (idempotency).
4. Before applying, validate: (a) node count = N; (b) no repeated `S<N>`; (c) the edges and the `class ... skill` line reference exactly the IDs of the final list — no duplicates, no omissions.

#### View B — Interaction diagram (Mermaid flowchart LR)

```
flowchart LR
    User((User))
    subgraph Primary["1. Primary Agents"]
        REQ["gm-req.md"]
        DOC["gm-doc.md"]
        DEV["gm-dev.md"]
        OPS["gm-devops.md"]
    end
    subgraph Subagents["2. Subagents"]
        NEXT["@gm-next"]
    end
    subgraph Skills["3. Skills"]
        S1["gm-xxx"]
    end
    subgraph External["4. Systems"]
        FS["Project Filesystem"]
        GITHUB["GitHub Issues/PRs"]
    end
    User --> REQ & DOC
    REQ --> SA1
    DOC --> SA2
    SA1 --> S1
    S1 -.->|"writes"| FS
```

#### View C — Primary Agents Table

```
| Primary | Description | Delegates to | Invokes directly |
|---------|-------------|--------------|------------------|
| `gm-req` | ... | subagents list | skills list |
| `gm-doc` | ... | subagents list | skills list |
| `gm-dev` | ... | subagents list | skills list |
| `gm-devops` | ... | subagents list | skills list |
```

#### View D — Subagents Table

```
| Subagent | Description | Invokes skills | Owner | Available to |
|----------|-------------|----------------|-------|----------------|
| `@gm-xxx` | ... | skills | `gm-yyy` | `gm-yyy`, `gm-zzz` |
```

#### View E — Skills-per-Domain Table

Generate one sub-table per domain, with header `### <N>.<M> <Domain>`.

```
| Skill | Description | Accessed via |
|-------|-----------|--------------|
| `gm-xxx` | ... | `@gm-orchestrator` |
```

#### View F — Domain Taxonomy

```
| Domain | Default orchestrator | Skills |
|---------|---------------------|--------|
| intake | `@gm-intake-orchestrator` | charter, init, reverse |
```

#### View G — Subagents table of the primary agents (gm-req.md, gm-doc.md, gm-dev.md, gm-devops.md)

```
| Subagent | When to invoke |
|----------|----------------|
| `@gm-xxx` | short description |
```

### Step 3 — Dry-run

Read the target files and locate the `<!-- BEGIN_REGISTRY -->` / `<!-- END_REGISTRY -->` blocks.
Compare the current block with the generated one. Show the diff via `ask`.

Ask: "Apply changes? (yes/no/detail)"

### Step 4 — Apply

For each target file (including `agents/gm-devops.md`):
1. Locate `<!-- BEGIN_REGISTRY -->` ... `<!-- END_REGISTRY -->`
2. Replace the inner content with the generated blocks
3. Report which sections were changed

### Step 5 — Confirm

Show the summary:
- ARCHITECTURE.md: <N> sections updated
- gm-req.md / gm-doc.md / gm-dev.md / gm-devops.md: subagent tables updated
- Total diff: <N> lines changed

## Commit format

```
ops(registry): render views from registry.yaml
```

---
name: gm-knowledge-graph
description: >-
   Generates a navigable graph visualization of the knowledge base (T1-T5 stores of knowledge-routing) — interactive self-contained HTML (force-directed, filters, file:// offline) + Mermaid fallback + graph.json. REAL edges derived from the metadata: registry.yaml (T5), knowledge/INDEX.md (T1 staleness), patterns INDEX (T2), lazy index + rules/ (T3) and T4 modules. Global and delta mode (--scope). Read-only on sources; idempotent on output; strict only in the registry.
requires: [file, glob, shell, ask]
degrades: [edit, write, webfetch]
---

# gm-knowledge-graph — Navigable Knowledge Base Graph (T1-T5)

Generates a typed graph (nodes categorized by store/layer, labeled edges) from the
workflow's REAL metadata sources — not invented links — and emits it as self-contained
HTML (Obsidian graph view style, but with true hierarchy and edges), a Mermaid
fallback in Markdown, and graph.json (raw nodes/edges, consumable by other tools).

Motivation: opening the repos as an Obsidian vault turned out poorly — loose
files, no links, no hierarchy. This skill derives the edges from structures that ALREADY
exist (registry, indexes, TRACEABILITY, front matter) instead of requiring manual links.

## Differentiation

| Component | What it generates | Why it doesn't replace |
|---|---|---|
| gm-registry-render | STATIC Mermaid of delegation only (registry → views) | Doesn't cover T1-T4; not interactive; registry views only |
| golmet kit `progress` | TEXTUAL pipeline report (coverage, drift, pending items) | No visualization; no knowledge nodes |
| gm-knowledge-auditor | Knowledge CONSUMPTION metrics (hit rate, tokens) | Measures usage, not structure |
| Code graph MCP | CODE graph (tree-sitter/LSP) | Source-code domain, not knowledge-base domain |
| gm-knowledge-graph (this one) | UNIFIED navigable graph of the T1-T5 stores | — |

## Knowledge foundation

- Canonical base consumed (T1): packs/<active-pack>/domains/knowledge-management/KNOWLEDGE.md (v1.5.0 — architecture
  of the T1-T5 stores, memory/knowledge graph patterns) — VALID base (proxima_revisao
  2027-04-21), direct reuse, do NOT re-found.
- Foundation decision (builder, 2026-11-05): visual graph rendering patterns
  (d3/vis-network/cytoscape) are an IMPLEMENTATION DETAIL of this skill — the force-directed
  layout is embedded in vanilla JS (zero dependencies, offline file://) and the skill makes
  no domain judgment about visualization. No new foundation; if the skill starts emitting
  visual judgments (e.g.: semantic clustering), then found a domain via gm-domain-research.

## Reads (upstream)

Read-only sources (tolerant parsing — a missing source becomes a warning, not an abort, except the registry):

- **T5 (workflow)**: registry.yaml in the engine config (MANDATORY — delegation, invokes, domains),
  AGENTS.md of the config (lazy index of rules/ + mentions of knowledge/packs)
- **T1 (knowledge)**: packs/<active-pack>/domains/INDEX.md of the config (domains, version, data_pesquisa,
  proxima_revisao → stale flag)
- **T3 (rules)**: rules/*.md of the config (except *.template.md) + lazy index of AGENTS.md
- **T2 (accumulation)**: packs/<active-pack>/accumulation/patterns/INDEX.md (table of the
  Index: `padrão`, `tipo`, `categoria`, `projetos`, `maturidade`, `data_ultima_revisao`, `status`)
- **T4 (modules)**: under <projects-root> (e.g.: the diretorio_projetos from AGENTS.md), per product:
  REQUIREMENTS.md (RNs/PENDs + PEND→RN promotion), DECISIONS.md (ADRs/DECs and refs),
  quality/TRACEABILITY.md (RN x downstream matrix with OK/FALHA),
  delivery/**/RN-NNN — <title> — Feature.md (front matter status + anchor; fallback
  "— Tasks.md" IMP-092), specs/*.md
- Textual references knowledge/<domain>/KNOWLEDGE.md in agents/*.md and skills/*/SKILL.md
  → fundado_em edges
- Foundation: packs/<active-pack>/domains/knowledge-management/KNOWLEDGE.md (T1)

## Generates (downstream)

Reading artifact for the operator — NEVER writes to the engine config directory outside the
skill's own (rule from the accumulation block of AGENTS.md). Default destination: <cwd>/knowledge-graph/ (parameterizable via --out).

- knowledge-graph/graph.json — raw graph: { meta, nodes[{id,type,label,store,attrs}], edges[{from,to,type,attrs}] }
- knowledge-graph/knowledge-graph.html — self-contained visualization (inline JS/CSS, force-directed
  canvas, filter by store/type, search, neighbor highlight, attribute panel,
  viewport auto-fit post-layout (bbox + 40px margin) with a "reset view" button, asynchronous
  chunked layout with progress indicator in #stats (graphs >= 200 nodes; < 200
  synchronous), smooth pan to the selected node and click that selects the node (a 4px
  threshold distinguishes click from drag; click/pan/zoom also work during the asynchronous layout))
  — opens in the browser via file://, no network
- knowledge-graph/knowledge-graph.md — summary (count by type, stale T1 bases, warnings) + top-N Mermaid
- Useful node attributes: T1 versao/stale; T2 status/projects; T4 feature status/ancora_legada

## Never edits

- Any read source (read-only on the sources)
- The engine config directory (the skill writes nothing to the config)
- Module artifacts; evals/golden-human/ (human golden set — untouched by agents)

## Available tools

- `golmet graph` via `shell` (deterministic engine embedded in the kit binary — ADR-019) OR the MCP tool `gm_graph` (thin wrapper, read-only on the sources)
- `file` (point inspection of the sources and the output for the report)
- `glob` (locate modules/docs repo)
- `ask` (confirm global vs delta mode and destination when ambiguous)

> **Embedded engine (ADR-019):** the deterministic part lives in the CLI/tool — `golmet
> graph` runs on any machine with the kit binary, WITHOUT Node and WITHOUT network.
> Strict only on the registry (exit 1); a missing T1-T4 source = warning + partial graph;
> integral output (all 3 artifacts or nothing). The `--what` selector picks the
> content: `workflow` (T5) · `pack` (T1+T2+T3) · `docs` (T4) · `all` —
> combinable with `+` (e.g.: `workflow+pack`); cross edges only enter when both
> origin and destination are selected. Noise judgment remains yours
> (Step 3 — agentic).

## Error mode

warn — missing or unparseable T1-T4 source: warning, partial graph (the graph shows what
exists). strict for ONE exception: missing/invalid registry.yaml ABORTS (without it there is no
T5 layer, which is the graph's backbone). Output always integral: either writes the 3
artifacts, or nothing (writes only after assembling the graph in memory).

## Commit format

    docs(knowledge): regenerate knowledge base graph

## Algorithm

### Step 1 — Resolve parameters

- --config-root (default: engine config directory), --packs-root (default config-root),
  --projects-root (e.g.: the diretorio_projetos from AGENTS.md — without it, T4 is skipped with a warning),
  --out (default <cwd>/knowledge-graph/), --scope <module> (delta: restricts docs to the
  named module), --what workflow|pack|docs|all (content selector — COMBINABLE with '+':
  workflow=T5 · pack=T1+T2+T3 · docs=T4 · all=everything, default; cross edges only with origin
  and destination selected), --max-nodes (default 3500), --from-json (frozen graph).
- Global vs delta: if the operator did not specify it and there is ambiguity (many modules), ask
  (1 grouped question — IMP-043). Delta for work focused on one product; `--what pack`
  to inspect only the pack; `--what workflow` for Golmet's own structure.

### Step 2 — Run the deterministic engine (ADR-019 — the deterministic part lives in the CLI)

Command (one line) — CLI or MCP tool `gm_graph`:

    golmet graph --config-root <config> --projects-root "<projects-directory>" --out <target> [--scope <module>] [--what workflow|pack|docs|all]

The engine parses the sources (closed list of parsers — registry.yaml, INDEX.md,
lazy index, patterns INDEX, REQUIREMENTS/DECISIONS/TRACEABILITY/Feature.md front matter),
dedupes and sorts nodes/edges deterministically, applies the node cap (--max-nodes, default
3500 — prunes global-mode RN/PEND first and reports it in meta.podado) and writes the 3 artifacts.

Regeneration without re-parsing (frozen graph — data unchanged): to reapply a template
fix to already-generated artifacts, use --from-json pointing to an existing graph.json:

    golmet graph --from-json <path>/graph.json --out <target>

### Step 3 — Noise judgment (what is NOT automatic)

The script is deterministic; the judgment is yours, reading graph.json + warnings:

- Check suspicious orphan nodes (e.g.: a rule outside the lazy index is a valid SIGNAL — report
  it, don't delete it; a superseded pattern keeps its node with attr status: superado).
- If a parser produced evident garbage (e.g.: prose RNs counted as nodes), adjust the
  --scope/flags or report the skill bug to gm-workflow-improver — NEVER edit the
  output by hand (idempotency dies).

### Step 4 — Deliver

- Open the HTML: start <target>\knowledge-graph\knowledge-graph.html (Windows).
- Short report: node/edge count per store, stale T1 bases, warnings, mode used.

## Output template

    knowledge-graph/
    ├── graph.json            # { meta: {modo, escopo, fontes, avisos, podado}, nodes, edges }
    ├── knowledge-graph.html  # self-contained — open in the browser
    └── knowledge-graph.md    # summary + top-N Mermaid + warnings

Node types: t1_dominio, t1_indice, t2_pack, t2_pattern, t3_rule, t5_config (AGENTS.md),
t5_primary, t5_subagent, t5_skill, t5_dominio, t4_modulo, t4_rn, t4_pend, t4_adr, t4_feature,
t4_spec.
Edge types: indice, indice_lazy, agrega, aplica_em, delega, invoca, invoca_direta,
owner, disponivel_para, pertence, orquestra, fundado_em, define, abre_questao, promove
(PEND→RN, IMP-094), ancora (RN→feature), cobre (RN→spec, attrs from TRACEABILITY),
decide (ADR→RN/PEND), artefato.

## Edge Cases

- **Missing registry.yaml/invalid YAML**: ABORTS (exit 1) with the parse error — the T5 layer is
  the graph's backbone.
- **Module without QUALITY/TRACEABILITY.md**: T4 spec/RN nodes without cobre edges — partial
  graph with warning.
- **Feature with legacy PEND anchor (pre-IMP-094)**: t4_feature node with ancora_legada
  attr flagged; the promove edge is NOT invented (promotion is gm-requirements' role — IMP-094).
- **Graph above 3500 nodes**: deterministic pruning (global-mode RN/PEND first) with
  meta.podado in graph.json — doesn't fail.
- **Engine config on a new machine (without knowledge/)**: graph with only T3/T5 and T1 warnings.

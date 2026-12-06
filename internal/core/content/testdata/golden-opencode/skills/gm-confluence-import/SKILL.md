---
name: gm-confluence-import
description: >-
   READ-ONLY import of Confluence pages as markdown snapshots with mandatory provenance (URL, space, page id, version) recorded in <Product>/import/confluence/ in the destination module of the docs workspace, via the Atlassian Remote MCP Server (read tools only). Non-negotiable boundaries: NEVER writes to reverse/ (evidence-governed) nor specs/ (avoids a 2nd source of truth — docs-in-repo is the long-term direction). EXPLICIT operator trigger — never called by other agents (transitory by design: candidate for removal when the migration to docs-in-repo completes). Inputs: page ids or Confluence space + destination module. Outputs: markdown snapshots + batch summary (count, pages, conflicts/errors). T1 foundation: mcp-atlassian. Use when the operator asks for "importar do confluence", "importar páginas do confluence", "snapshot de páginas do confluence" or "puxar páginas do confluence para o módulo".
requires: [file, write, glob, grep, ask, mcp]
degrades: [edit, shell]
---


# gm-confluence-import — READ-ONLY Confluence import as snapshots (IMP-007)

Imports Confluence pages as **markdown snapshots with mandatory provenance**
into `<Product>/import/confluence/` in the target module of the docs
workspace, via the **Atlassian Remote MCP Server** (read-only).

**This is a low-risk TEMPORARY bridge** (IMP-007, approved by the
operator on 2026-11-17): the long-term direction is repository-based
documentation (docs-in-repo). Confluence is the bridge's source — the snapshots
are imported reference material, NEVER specification.

## Trigger and transience (non-negotiables)

- **EXPLICIT operator trigger** — the skill is never called
  automatically and **is never invoked by other agents** (no
  orchestrator/primary lists it; no delegation edge in registry.yaml).
- **Transient by design**: when the migration to docs-in-repo
  completes, this skill is a candidate for REMOVAL — record a removal IMP in
  gm-workflow-improver; already-imported snapshots remain as versioned
  reference material in the repo.

## Non-negotiable boundaries

1. **NEVER writes to `reverse/`** — evidence-governed layer of reverse
   engineering (gm-reverse-orchestrator); Confluence content is not code
   evidence.
2. **NEVER writes to `specs/`** — avoids creating a 2nd source of truth; the
   specification lives in the repo and in the RNs.
3. **Only valid destination**: `<Product>/import/confluence/` in the
   target module — any path outside it is blocked (see Step 5).
4. **Read-only on Confluence** — no write tool in the flow
   (P-05 of the mcp-atlassian foundation).
5. **Mandatory provenance** — a snapshot without URL, space, page id and
   version is invalid and is not written (P-03).

## Differentiation

| Skill | Does | Direction |
|-------|-----|---------|
| `gm-confluence-import` (this one) | Markdown snapshots of Confluence pages into `<Product>/import/confluence/` | Confluence → workspace (read-only bridge) |
| `gm-reverse` / `gm-reverse-orchestrator` | Extracts specs/evidence from CODE and database into `reverse/` | Code → specs (evidence-governed) |
| `gm-ui-capture` | Runtime UI golden master into `reverse/ui/` | Runtime system → reverse |
| `gm-mcp-confluence-setup` | Atlassian MCP infrastructure (prerequisite of this skill) | setup — no import |

## Reads (upstream)

- `packs/<org>/domains/mcp-atlassian/KNOWLEDGE.md` — **canonical source**
  of the criteria (P-01..P-06, pitfalls, pages/spaces model, storage→markdown
  conversion)
- Operator request: **page ids OR space (+ optional CQL filter) + target
  module** (`<Product>`)
- Session MCP tool catalog — authoritative schema of the read
  tools (`read_confluence`, `search_confluence`)
- Docs workspace structure — glob of the products (`<Product>/`) to
  resolve the target module

## Generates (downstream)

- `<Product>/import/confluence/<pageId>-v<version>-<slug>.md` — snapshot per
  page (provenance front matter + markdown body)
- `<Product>/import/confluence/IMPORT_<YYYY-MM-DD-HHmmss>.md` — batch
  summary (requested/imported/skipped/errored counts, table per
  page, conflicts, transience warning)

## Never edits

- `reverse/**` and `specs/**` of the module — absolute block (boundaries 1 and 2)
- Any path outside the target module's `<Product>/import/confluence/`
- Confluence itself — no write tool (`write_confluence`,
  `manage_jira`, `delete_jira`) in the flow
- Workflow components (registry, agents, skills) and application code
- Already-written snapshots — re-import of the same version does NOT overwrite
  (idempotency by page id + version); a newer version creates a new snapshot

## Available tools

- Confluence read MCP tools (`read_confluence`, `search_confluence`)
  — **availability guard**: confirm in the session catalog (P-02);
  unavailable → ABORT pointing to `gm-mcp-confluence-setup` (prerequisite;
  never ask for a token in chat as a workaround — P-01)
- `glob` / `grep` (resolve product/destination; check existing snapshots)
- `file` / `write` (restricted to `<Product>/import/confluence/**`)
- `ask` (ambiguous module, space cap, batch decisions)

> **Tool scope:** every cited tool has an availability guard with an
> alternative path — the skill never directs to an unavailable call.

## Error mode

- **`continue` on the batch** — a page failure (P-06 permission, 404,
  empty content) does NOT block the batch: record it in the summary and move to the next.
- **`strict` on the boundaries** — a request that results in writing outside
  `<Product>/import/confluence/` (including reverse/ and specs/) ABORTS the
  item with an explanation; operator insistence = abort the whole batch and
  cite this section.
- **No MCP configured: ABORT** — point to `gm-mcp-confluence-setup`;
  never ask for an API token in chat (P-01).

## Algorithm

### Step 1 — Validate trigger and input

1. Confirm the request is EXPLICIT from the operator in this session (never
   from another agent; no auto-trigger).
2. Collect the inputs: (a) list of page ids **OR** space key (+ optional CQL
   filter) and (b) target module `<Product>`.
3. Resolve `<Product>` with glob over the docs workspace (product
   directories). Ambiguous/nonexistent → `ask` with the detected
   candidates. Never assume the destination by omission.

### Step 2 — Verify MCP (availability guard)

1. Confirm the read tools
   (`read_confluence`/`search_confluence`) in the session catalog and read
   their inputSchema (authoritative — P-02).
2. Missing → ABORT with the instruction: run `gm-mcp-confluence-setup`
   (server `atlassian` + OAuth + engine restart). Nothing is written.

### Step 3 — Resolve the page batch

1. **By page ids**: read each page directly (Step 4).
2. **By space**: `search_confluence` with CQL
   `space = "<SPACEKEY>"` (+ operator filter), explicit `limit`.
   Whole space WITHOUT an approved cap → `ask` for a cap (e.g.: N most
   recent pages by `order by lastmodified`); paginate the results up to the cap.
   Never import a whole space without an approved cap.

### Step 4 — Read and convert each page

For each page in the batch:

1. Read with `read_confluence` (page id + site cloudId).
2. **Body**: if the tool returns markdown, use it as the body. If it returns
   storage (XHTML): convert HTML→markdown (pandoc `html→gfm` if
   available — check; unavailable → preserve the HTML in a
   ```` ```html ```` block inside the markdown with a conversion note).
3. **Non-representable macros/elements** (e.g.: `ac:structured-macro`,
   expand, embeds): preserve in a marked block
   (`<!-- confluence-macro: <name> -->` + raw content) with a warning
   line — **never silently discard** (P-04).
4. **Provenance** (mandatory — P-03): canonical URL
   (`https://<site>.atlassian.net/wiki/spaces/<SPACEKEY>/pages/<pageId>/...`),
   space key/spaceId, page id, title, `version.number`,
   `version.createdAt`.
5. Read failure (permission/404) → status `error` in the summary (P-06 — no
   retry loop) and move on.

### Step 5 — Write guards (boundaries)

1. Resolve the absolute path: `<workspace>/<Product>/import/confluence/`.
2. Validate: the resolved path IS under the product's `import/confluence/` and
   does NOT contain a `reverse` or `specs` segment anywhere. Violation →
   ABORT the item (Error mode — strict).
3. Create `<Product>/import/confluence/` if missing (it is the only
   directory this skill may create).

### Step 6 — Idempotency

1. `glob` for `<Product>/import/confluence/<pageId>-v*.md`.
2. Same `pageId` + same `versao` already exists → **skip** (record in the
   summary; does NOT overwrite).
3. Same `pageId`, NEWER version → new `-v<N>` snapshot (the previous one
   remains; record in the summary as `updated`).

### Step 7 — Write the snapshot

Write `<pageId>-v<version>-<title-slug>.md` with the template below.
Incomplete front matter → do NOT write (P-03; treat as an error in the summary).

### Step 8 — Batch summary

Write `IMPORT_<YYYY-MM-DD-HHmmss>.md` (template below): counts,
table per page (id, title, version, status, reason), conflicts (changed
title, denied permission, preserved macro), and the **transience
warning** — temporary source; docs-in-repo is the long-term truth. Report the
summary to the operator in the chat.

## Output template — snapshot (`<pageId>-v<version>-<slug>.md`)

```markdown
---
proveniencia:
  fonte: confluence
  url: https://<site>.atlassian.net/wiki/spaces/<SPACEKEY>/pages/<pageId>/<Title>
  site: <site>.atlassian.net
  space: <SPACEKEY>
  page_id: "<pageId>"
  titulo: <page title>
  versao: <version.number>
  versao_criada_em: <version.createdAt ISO-8601>
  importado_em: <YYYY-MM-DDTHH:mm:ssZ>
  import_por: gm-confluence-import (IMP-007)
status: current
---

# <Title>

<converted markdown body>

<!-- conversion notes (if any): macros preserved below — not
representable in markdown (mcp-atlassian foundation P-04) -->
```

## Output template — batch summary (`IMPORT_<YYYY-MM-DD-HHmmss>.md`)

```markdown
# Confluence Import — <Product> — <YYYY-MM-DD HH:mm:ss>

> ⚠️ **Temporary bridge (IMP-007)**: Confluence snapshots are imported
> reference material — the long-term truth is the documentation in the repo
> (docs-in-repo). No snapshot is a specification.

- **Requested**: N pages (page ids | space <SPACEKEY> + filter)
- **Imported**: N · **Skipped** (id+version already existed): N · **Errors**: N

| Page id | Title | Version | Status | Reason |
|---------|--------|--------|--------|--------|
| <id> | <title> | v<n> | imported | — |
| <id> | <title> | v<n> | skipped | snapshot v<n> already existed |
| <id> | <title> | v<n> | error | permission denied (P-06) |

## Conflicts/notes
- <changed title · macro preserved in block · space without approved cap · ...>
```

## Commit format

```
chore(import): confluence snapshot <Product> (<N> pages)
```

## Edge Cases

- **Ambiguous/nonexistent target module**: `ask` with the products detected
  by glob — never assume by omission.
- **Page inaccessible to the authorized user (P-06)**: legitimate state —
  status `error` in the summary, no retry loop.
- **Whole space without a cap**: require an approved cap via `ask` before
  paginating — never import without an explicit limit.
- **Tool returns ADF (`atlas_doc_format`)**: proprietary JSON — convert
  with approximate-conversion marking and a note in the summary; if not
  reliable, preserve the JSON in a block with a warning (P-04).
- **pandoc unavailable**: preserve the HTML/storage in a ```` ```html ````
  block with a conversion note — never fail the batch for lack of a local tool.
- **Multiple Atlassian sites**: confirm the target site's cloudId with the
  operator; record the site in the provenance.
- **Page deleted at the source after a previous import**: the existing
  snapshot remains; a new read fails with status `error` (404) in the
  summary — a snapshot is never deleted by this skill.
- **Re-import with a newer version**: new `-v<N+1>` snapshot; previous
  preserved; summary marks `updated`.
- **Operator asks to write into specs/reverse**: refuse citing the
  Non-negotiable boundaries; valid alternative: snapshot into
  `import/confluence/` + suggestion of manual content promotion via
  RN/CR in the normal flow.
- **Migration to docs-in-repo completed**: record a removal IMP for this
  skill in gm-workflow-improver (transient by design).

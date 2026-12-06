---
name: gm-mcp-confluence-setup
description: >-
   Official Atlassian MCP configuration wizard in OpenCode — REMOTE server (Streamable HTTP at https://mcp.atlassian.com/v2/mcp, v2 officially recommended; legacy v1 /v1/sse) with OAuth 2.1 browser (tokens outside the config — NEVER ask for the API token in chat), installation via CLI `opencode mcp add --global` (V2 format, preserves the existing config), sign-in via the TUI /mcps and a read-only smoke test (search_confluence with simple CQL or read_confluence of a known page). Exposes the Confluence tools (read_confluence, search_confluence, write_confluence) and the Jira tools. Idempotent, executed on demand; natural consumer: gm-confluence-import. Use when the user asks for "configurar MCP Confluence", "setup atlassian mcp", "mcp confluence", "conectar confluence ao opencode" or "configurar atlassian mcp".
requires: [file, edit, glob, grep, shell, ask]
---


# gm-mcp-confluence-setup — Setup wizard for the official Atlassian MCP

Integrates the **official remote Atlassian MCP** (`https://mcp.atlassian.com/v2/mcp`,
Streamable HTTP) into OpenCode with **OAuth 2.1 browser** — zero user-managed
secrets. Gives the workflow read/write access to the
Confluence and the Jira according to the authorized user's permissions.
Natural consumer in the workflow: `gm-confluence-import` (READ-ONLY import of
pages as snapshots — IMP-007).

Knowledge-first foundation:
`packs/<org>/domains/mcp-atlassian/KNOWLEDGE.md` (v1.0.0) — read before
operating; contains the principles (P-01..P-06), pitfalls and the data
model of Confluence Cloud (researched on 2026-11-17).

- Idempotent: can be re-run at any time — already-satisfied steps
  are merely confirmed.
- Default scope: **GLOBAL** (`~/.config/opencode`), convention of the
  sister MCP setup skills. Project scope only under an explicit request.

## Why remote OAuth (and not API token)

| Option | Verdict | Reason |
|-------|----------|--------|
| Remote `https://mcp.atlassian.com/v2/mcp` + OAuth 2.1 browser | ✅ **default** | Official v2 server (more tools/products); tokens outside the config, refresh managed by the MCP client; actions respect the user's access controls |
| Bearer OAuth 2.1 token via header (manual client) | ❌ not standard in OpenCode | Documented mode for manual clients OUTSIDE OpenCode; in OpenCode auth goes through /mcps — bearer would require a secret in config |
| Atlassian API token (email + token, Basic auth on the REST API) | ❌ never | Secret on disk/chat; violates P-01 of the mcp-atlassian foundation |

## Reads (upstream)

- `packs/<org>/domains/mcp-atlassian/KNOWLEDGE.md` — domain
  base (version >= 1.0.0)
- Output of `opencode mcp list` — does the server `atlassian` already exist? Authenticated?
- `~/.config/opencode/opencode.jsonc` — `mcp.servers.atlassian` entry
  (V2) and any legacy flat V1 entries (`mcp.<name>`) to check
  duplication

## Generates (downstream)

- `mcp.servers.atlassian` entry in the global opencode.jsonc (via the CLI
  `opencode mcp add` — preserves the existing config)
- OAuth credentials managed by OpenCode (outside the config, no file
  written by this skill)
- `<!-- atlassian-mcp -->` section in the project's `AGENTS.md`
  (optional — when the project consumes Confluence pages and wants to
  document the read tools)

## Never edits

- Application code
- `mcp` entries of other servers (azure-devops, playwright, figma,
  postgres, sqlite, codebase-memory-mcp, hostinger, cloudflare) —
  adds/adjusts ONLY the `atlassian` block
- **NO file with token/credential** — writing an Atlassian API token
  or OAuth credentials into opencode.json(c), .env, docs, scripts,
  git is forbidden. In remote mode there is no token on disk; never print, log or
  commit a credential
- OpenCode config hand-written when the CLI resolves it — use
  `opencode mcp add`, do not edit `mcp.servers` manually

## 1. Prerequisites

- **OpenCode V2** (CLI `opencode mcp` available)
- **Atlassian Cloud account** with access to the site hosting the Confluence
  (the OAuth login happens in the browser — id.atlassian.com)
- **Network** to `https://mcp.atlassian.com` and to the OAuth flow
- **OpenCode restart** after installing the server — config is not
  hot-reloaded

## 2. Check current state (idempotency)

```powershell
opencode mcp list
```

Interpret the state:

| State | Action |
|--------|------|
| `atlassian` doesn't appear | Install (Step 3) |
| `⚠ atlassian  needs authentication` | Server installed — jump to Step 4 (sign-in) |
| `✓ atlassian  connected` | All set — run only the smoke test (Step 5) to confirm |

Duplication check (V2 vs legacy V1 in the same file): if
`mcp.servers.atlassian` **AND** `mcp.atlassian` exist in the
`~/.config/opencode/opencode.jsonc`, keep only ONE (prefer the CLI's V2) —
a duplicated server leaves the state ambiguous in `/mcps`.

## 3. Install the server (global — default)

```powershell
opencode mcp add atlassian --global --url https://mcp.atlassian.com/v2/mcp
```

- **v2 is the officially recommended URL for new setups** — do not use
  `/v1/sse` in a new setup (P-01/AP-02 of the foundation).
- Writes `mcp.servers.atlassian` to the global opencode.jsonc (V2
  format) and coexists with legacy flat V1 entries without conflict.
- Timeout on add → check connectivity to `https://mcp.atlassian.com`
  before retrying.
- Project-local scope (same command without `--global`, at the project
  root) only if the operator explicitly requests it.

## 4. OAuth authentication (no token — never in chat)

1. **Confirm the expected post-add state**: `opencode mcp list` shows
   `⚠ atlassian  needs authentication` — normal, not an error.
2. **Sign-in via the TUI (interactive, in the operator's session):**
   `/mcps` → select `atlassian` → authorize in the browser (login
   id.atlassian.com; Atlassian OAuth 2.1 consent).
3. **Expected final state**: `✓ atlassian  connected` in `/mcps` and in
   `opencode mcp list`.

> ⚠️ **NEVER run `opencode mcp auth atlassian` via the shell tool** — the
> authorization link may end up hidden in background process output and the
> OAuth flow doesn't complete. Always instruct the TUI's interactive `/mcps`.

- Tokens stay outside the config: OpenCode stores the credentials and handles the
  refresh. Zero user-managed secrets on disk.
- The MCP actions respect the authorized user's access controls —
  authorize with the account that has access to the target Confluence.
- Re-login/switch account: `opencode mcp logout atlassian` and repeat
  the sign-in via `/mcps`.

## 5. Smoke test (final validation — READ-ONLY)

After **restarting OpenCode** (`read_confluence`/`search_confluence`
tools in the session catalog), ONE read call — only report success with:

- `search_confluence` with simple CQL and a low limit:

  ```json
  { "cloudId": "<site cloudId>", "query": "space = \"<SPACEKEY>\" order by lastmodified", "limit": 5 }
  ```

  **OR** `read_confluence` of a known page (page id of the site).
  Expected: content/result returned = integration OK.

- The tools' schema in the session is AUTHORITATIVE — check the
  parameters (`cloudId`, `query`, `limit`) in the inputSchema before
  calling (P-02 of the foundation); v2 may expose more tools than v1.

Never use a write tool (`write_confluence`, `manage_jira`,
`delete_jira`) in the smoke test (P-05).

## 6. Report final state

Wizard closing checklist:

- [ ] `mcp.servers.atlassian` in the global opencode.jsonc — other servers intact
- [ ] No V1/V2 duplication of the `atlassian` server
- [ ] `✓ atlassian  connected` (OAuth via /mcps)
- [ ] Read-only smoke test OK (search_confluence OR read_confluence)
- [ ] **OpenCode restart pending?** — config is not hot-reloaded
- [ ] (Optional) `<!-- atlassian-mcp -->` section in the AGENTS.md of the project
      that consumes Confluence pages, listing the read tools

## Available tools

| Tool | Read | Use |
|------------|---------|-----|
| `read_confluence` | ✅ | Reads a Confluence page/space — basis of the read-only import (gm-confluence-import) |
| `search_confluence` | ✅ | CQL search (query + limit) — batch resolution by space |
| `write_confluence` | ❌ in the workflow | Write — does NOT belong to the import flow (P-05) |

- All tools require **cloudId**; spaces are referenced by
  **numeric spaceId** (CQL accepts the space key).
- The schema returned by the server is authoritative — the shapes come
  from it, never from memory. Tool unavailable in the session → the
  alternative path is completing the setup (Step 3-4) and restarting; never
  call a tool outside the catalog.

## Troubleshooting

| Error | Cause | Solution |
|------|-------|---------|
| Persistent `needs authentication` | OAuth flow not completed | Redo the sign-in via `/mcps`; if it fails, `opencode mcp logout atlassian` and log in again |
| Duplicated/ambiguous server in /mcps | V2 entry (`mcp.servers.atlassian`) AND flat V1 (`mcp.atlassian`) in the same file | Keep only ONE (prefer V2) |
| Timeout on `mcp add` | No route to the server | Check connectivity to `https://mcp.atlassian.com` (corporate proxy → `HTTPS_PROXY`) |
| `*_confluence` tools don't appear | OpenCode not restarted or server disabled | Restart OpenCode; check `mcp.servers.atlassian` |
| 401/403 on the tools | OAuth session expired OR user without access to the space/page (P-06 — legitimate state) | Logout + sign-in; if it persists, the permission belongs to the user/space — not a setup failure |
| Tool returns a page 404 | page id from another site/cloudId | Check the target site's cloudId (multiple sites = multiple cloudIds) |

## Error mode

- **OAuth doesn't complete (browser fails): ABORT and report** — never ask
  the operator to PASTE a token in chat as a workaround; direct to logout +
  new sign-in.
- **Operator tries to paste an API token into chat/file: refuse and direct** —
  in remote mode there is no token to paste (P-01; AP-01 of the foundation).
- **`atlassian` server already exists:** idempotent — just validate the
  state (authentication + smoke test); never duplicate the entry.
- **Corrupted opencode.jsonc (invalid JSON): abort and report** — never
  rewrite the config on your own; ask the operator to fix it.
- Smoke test failure: follow the Troubleshooting table; if it persists,
  report the exact error (tool message).

## Edge cases

- **Legacy v1 (`/v1/sse`):** only for compatibility with a client that
  doesn't support v2 — new setups use `/v2/mcp` (official recommendation).
  Existing v1 connections automatically start exposing v2 tools.
- **Bearer OAuth 2.1 (manual client):** mode documented by Atlassian
  for clients OUTSIDE OpenCode (`Authorization` header) — out of scope
  for this wizard; never introduce a bearer/token into the opencode.jsonc.
- **Atlassian account/site switch:** `opencode mcp logout atlassian` +
  new sign-in with the target site's account — do not create a second MCP
  entry; multiple sites = distinct cloudIds on the same connection.
- **Corporate proxy:** the remote transport respects `HTTPS_PROXY`;
  configure the user env var if the network requires it.
- **CI/automation without browser:** out of scope for this wizard (OAuth needs
  a browser).
- **MFA/org policy:** the consent may require the organization's
  MFA/SSO — operator step in the browser; the skill only waits for the
  `connected` state.

## Suggested commit format

`feat(skills): add gm-mcp-confluence-setup (MCP Atlassian remote OAuth 2.1)`

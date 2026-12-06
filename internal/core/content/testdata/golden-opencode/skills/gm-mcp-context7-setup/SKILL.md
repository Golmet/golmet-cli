---
name: gm-mcp-context7-setup
description: >-
   Context7 MCP configuration wizard in OpenCode — official REMOTE server (Streamable HTTP at https://mcp.context7.com/mcp), works WITHOUT credentials (initialize + tools/list OK; low rate limits); OPTIONAL and recommended API key (free at context7.com/dashboard, ctx7sk prefix) via the Authorization Bearer header. Two routes: remote (recommended — no Node.js) and local (npx @upstash/context7-mcp, Node 20+, key via CONTEXT7_API_KEY); the official automatic route `npx ctx7 setup --opencode` cited as an alternative. Exposes resolve-library-id and query-docs; the BEHAVIOR rule (when to consult lib docs) lives in the operator's profile/context7.md — this skill takes care of the server INFRASTRUCTURE. Error mode continue (MCP setup does not block the flow). Idempotent and executed on demand; delegated by gm-setup. Use when the user asks for "configurar MCP Context7", "setup context7", "conectar context7 ao opencode" or "docs de libs no agente".
requires: [file, edit, glob, grep, shell, ask]
---

# gm-mcp-context7-setup — Context7 MCP Setup Wizard

Integrates up-to-date library documentation into OpenCode via the
**official remote** MCP (`https://mcp.context7.com/mcp`, Streamable HTTP) —
**works WITHOUT credentials** (initialize + tools/list OK, with low rate
limits); the API key is **OPTIONAL and recommended** (free at
context7.com/dashboard, keys with the `ctx7sk` prefix) for higher rate
limits, sent as the `Authorization: Bearer <key>` header. Tools
exposed: `resolve-library-id` and `query-docs`.

Responsibility boundary: the **BEHAVIOR** rule (when to consult
library/framework/SDK/API/CLI/cloud docs — BEFORE trusting
the model's memory) lives in the operator's `profile/context7.md`
(AGENTS.md lazy index). This skill handles the server
**INFRASTRUCTURE** — config, optional key and smoke test. Without a
key, warn the operator about the low rate limits (never a blocker — the
server works without a key).

- Idempotent: can be re-run at any time — steps already
  satisfied are merely confirmed.
- Default scope: **GLOBAL** (`~/.config/opencode/opencode.jsonc`),
  convention of the sibling MCP setup skills (repo-agnostic server).
  Project scope only under explicit request.
- Error mode: **continue** — an MCP setup failure does not block the
  workspace flow; a failure becomes a pending item recorded in the report.

## Why remote (and the alternative routes)

| Option | Verdict | Reason |
|-------|----------|--------|
| Remote `https://mcp.context7.com/mcp` | ✅ **default** | No Node.js, no local binary; works without a key (low rate limits); optional key in the Bearer header |
| Official automatic route `npx ctx7 setup --opencode` | alternative | OAuth + key + install in 1 command (`npx ctx7 remove` undoes it) — outside the kit's wizard, which keeps control/audit of the opencode.jsonc; review the resulting config if used |
| Local `npx -y @upstash/context7-mcp` | alternative | Requires **Node.js ≥ 20**; key via `--api-key` or env `CONTEXT7_API_KEY` — only in an environment without access to the remote |
| OAuth `mcp.context7.com/mcp/oauth` | alternative | Context7 OAuth flow (remote only) — if you prefer OAuth over a key |

## Reads (upstream)

- `~/.config/opencode/opencode.jsonc` — global config (`mcp.servers.context7`
  block in V2 or legacy `mcp.context7` in flat V1;
  check for duplication)
- Output of `opencode mcp list` — does the `context7` server already exist?
- Env var `CONTEXT7_API_KEY` — EXISTENCE only (for the local route);
  NEVER print the value
- The operator's `profile/context7.md` — behavior rule (when to
  consult docs; kept separate from this skill by design)

## Generates (downstream)

- `mcp.servers.context7` entry in the global opencode.jsonc (V2) — with or
  without the `Authorization` header (key is optional)
- User env var `CONTEXT7_API_KEY` (local route, optional — the value
  comes from the operator, never echoed)
- Pending item recorded if the smoke test fails (continue mode — does
  not block the rest of the workspace setup)

## Never edits

- Application code
- `mcp` entries of other servers (azure-devops, playwright, figma,
  postgres, sqlite, codebase-memory-mcp, hostinger) — adds/adjusts
  ONLY the `context7` block
- `profile/context7.md` — the behavior rule belongs to the lazy index of
  the operator; this skill neither creates nor edits it
- **NO file with the key value** — writing
  `CONTEXT7_API_KEY` or the `ctx7sk...` key to versioned
  opencode.json(c), .env, docs, scripts, git is forbidden. On the remote
  route, the key (if used) stays in the header of the personal GLOBAL
  config; on the local route, EXCLUSIVELY in the user env var. The skill
  NEVER receives, prints, logs or writes the key

## 1. Prerequisites

- **OpenCode V2** (`opencode mcp` CLI available)
- **Network** to `https://mcp.context7.com/mcp`
- **(Local route)** Node.js ≥ 20 (`node --version`)
- **(Optional key)** account at context7.com — the key is created by the
  OPERATOR in the browser (Step 4)
- **OpenCode restart** after changes — config is not hot-reloaded

## 2. Check current state (idempotency)

```powershell
opencode mcp list
```

| State | Action |
|--------|------|
| `context7` does not appear | Install (Step 3) |
| `context7` present and enabled | Step 4 (optional key) + smoke test (Step 6) |
| `context7` present, disabled | Enable (Step 3, target state) |

Duplication check (V2 vs legacy V1 in the same file): if both
`mcp.servers.context7` AND `mcp.context7` exist, keep only ONE (prefer
V2) — a duplicated server leaves the state ambiguous.

## 3. Install the server — remote route (recommended, no Node.js)

**Without a key (works immediately, low rate limits):**

```powershell
opencode mcp add context7 --global --url https://mcp.context7.com/mcp
```

**Target state in the global opencode.jsonc (V2)** — what the add
writes (without a key) or the expected final state (with a key, header
from Step 4):

```json
"mcp": {
  "servers": {
    "context7": {
      "type": "remote",
      "url": "https://mcp.context7.com/mcp",
      "headers": { "Authorization": "Bearer <key>" }
    }
  }
}
```

In legacy V1 config (flat), the equivalent format is
`"mcp": { "context7": { "type": "remote", "url": ..., "headers": ...,
"enabled": true } }` — being enabled requires explicit
`"enabled": true`. Edit ONLY the `context7` block — other servers
untouched. Project-local scope only under explicit operator request.

## 4. OPTIONAL key (recommended) — OPERATOR step in the browser

Without a key the server works with **low rate limits** — inform the
operator and leave the decision to them (the skill never requires a
key to complete).

**Key creation (OPERATOR, in the browser — never by the agent):**
1. Go to `context7.com/dashboard` and create the API key (prefix
   `ctx7sk`)
2. Copy the key and insert it in ONE of the ways:
   - **Remote route**: `Authorization: Bearer <key>` header of the
     `context7` block in the global opencode.jsonc (Step 3) — pasted BY
     THE OPERATOR in the editor
   - **Local route**: user env var `CONTEXT7_API_KEY` (Step 5)

**Option A — Graphical interface (nothing goes to history):**
`Win+R` → `sysdm.cpl` → Advanced → Environment Variables → New →
Name: `CONTEXT7_API_KEY`, Value: paste the key → OK → reopen the terminal.

**Option B — PowerShell (value kept out of history as a literal):**

```powershell
$v = Read-Host -Prompt 'Paste the context7 key (Read-Host has no hidden input; paste carefully)'
[Environment]::SetEnvironmentVariable('CONTEXT7_API_KEY', $v, 'User')
$v = $null  # discard from session memory
```

**Absolute prohibitions:**
- NEVER `echo`, `Write-Host`, log or screenshot of the key
- NEVER `setx CONTEXT7_API_KEY <value>` with the value inline
- NEVER write the key to a versioned file, .env or the chat
- If the operator tries to PASTE the key in the chat: refuse and point
  to this step

## 5. Alternative local route (npx, Node ≥ 20)

Only in an environment without access to the remote:

```json
"context7": {
  "type": "local",
  "command": ["npx", "-y", "@upstash/context7-mcp"],
  "enabled": true
}
```

The key goes via the `CONTEXT7_API_KEY` user env var (inherited by the
OpenCode process — same pattern as FIGMA_API_KEY) or the package's
`--api-key` flag (avoid it: it writes the key into the config). Requires
**Node.js ≥ 20**.

## 6. Smoke test (final validation)

After **restarting OpenCode** (config is not hot-reloaded):

1. **Tools in the session** — the server's 2 tools appear in the catalog:
   `resolve-library-id` and `query-docs` (server handshake OK).
2. **Real query** — `resolve-library-id` with a popular library
   name (e.g. "react") → returns the library id; `query-docs`
   with the id + a short question → returns a documentation excerpt.

**Fallback without an agent session (connectivity):** the endpoint
answers an MCP `initialize` without a key (HTTP 200 with a JSON-RPC
body):

```powershell
$body = '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"golmet-smoke","version":"0.0"}}}'
Invoke-RestMethod -Uri "https://mcp.context7.com/mcp" -Method Post -Body $body -ContentType "application/json"
```

Expected: a JSON-RPC response with `serverInfo` — no 401/403 (without
a key access is allowed; 429 is rate limiting, not an access block).

## 7. Report final state

Wizard closing checklist:

- [ ] `mcp.servers.context7` in the global opencode.jsonc — other servers untouched
- [ ] No V1/V2 duplication of the `context7` server
- [ ] Key: decided with the operator (with key in the Bearer header / without
      key with low rate limits warned)
- [ ] Smoke test OK (2 tools in the session or initialize HTTP 200)
- [ ] **OpenCode restart pending?** — config is not hot-reloaded
- [ ] Failure in any step → pending item recorded, setup proceeds (continue mode)

## Available tools

| Tool | Usage | Example |
|------------|-----|---------|
| `resolve-library-id` | Resolves the library id in Context7 from the name | name: "react" → library id |
| `query-docs` | Queries the library's up-to-date documentation (use the user's full question) | library id + question → doc excerpts |

Usage pattern: `resolve-library-id` → `query-docs`. The behavior of
WHEN to use it (every topic about a library/framework/SDK/API/CLI/cloud,
even for "known" libraries) is in the operator's `profile/context7.md` —
this skill does not duplicate the rule.

## Troubleshooting

| Error | Cause | Solution |
|------|-------|---------|
| 401/403 on query | Invalid/expired key in the header or env | OPERATOR regenerates the key in the dashboard and updates the header/env (never paste the key in the chat) |
| 429 (rate limit) | Keyless usage or free key quota reached | Guide creating a key at context7.com/dashboard (free) and inserting it into the header |
| `context7` tools do not appear | No OpenCode restart or block disabled | Restart; check the block in the config (flat V1 requires `enabled: true`) |
| `npx: command not found` (local route) | Node.js missing/old | Install Node.js ≥ 20 — or migrate to the remote route (no Node) |
| Timeout on add/initialize | No route to the server | Check connectivity to `https://mcp.context7.com/mcp` (corporate proxy → `HTTPS_PROXY`) |
| Invalid opencode.jsonc JSON | Manual edit broke the config | Revert the `context7` block and redo the add via CLI |

## Error mode

- **Continue mode** — an MCP setup failure does NOT block the workflow
  flow: record the pending item with the step that failed and proceed.
- **Operator tries to paste the key in the chat/a versioned file: refuse
  and point** to Step 4 (personal global config header or env var).
- **`context7` server already present:** idempotent — only validate
  the state (enabled + smoke test); never duplicate the entry.
- **Corrupted opencode.jsonc (invalid JSON): abort the edit and
  report** — never rewrite the config on your own.
- **Without a key:** proceed with low rate limits warned — not an error.

## Edge cases

- **Official automatic route:** `npx ctx7 setup --opencode` does OAuth +
  key + install in 1 command (`npx ctx7 remove` undoes it). The kit's
  wizard prefers the manual path to keep control/audit of the
  opencode.jsonc — if the operator uses the ctx7 CLI, review the resulting
  config (duplication, scope) after running it.
- **OAuth:** `mcp.context7.com/mcp/oauth` (remote only) — alternative to
  the Bearer header for those who do not want a static key in the config.
- **CI/automation:** key as a secret of the runner environment (never in
  a versioned file); on the remote route, header injected from the
  runner's env.
- **Corporate proxy:** the remote transport respects `HTTPS_PROXY`;
  configure a user env var if the network requires it.
- **Key rotation:** the OPERATOR replaces the value in the same header/env —
  never create a second MCP entry.

## Suggested commit format

`feat(skills): add gm-mcp-context7-setup (MCP Context7 remote docs)`

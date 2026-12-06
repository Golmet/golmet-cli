---
name: gm-mcp-hostinger-setup
description: >-
   Official Hostinger MCP configuration wizard in OpenCode — REMOTE server (Streamable HTTP at https://mcp.hostinger.com) with OAuth (tokens outside the config, refresh via PKCE — NEVER ask for the API token in chat), installation via CLI `opencode mcp add --global` (V2 format, preserves the existing config), sign-in via the TUI /mcps and smoke test with billing_subscriptions_list. Gives the workflow the complete Hostinger API (~410 operations in 13 groups: VPS, hosting, domains, dns, billing, mail, wordpress and others) via 3 tools (search/execute/multi-execute). Idempotent, executed on demand; natural consumer: gm-devops. Use when the user asks for "configurar MCP Hostinger", "mcp hostinger", "hostinger api no opencode" or "conectar hostinger".
requires: [file, edit, glob, grep, shell, ask]
---


# gm-mcp-hostinger-setup — Official Hostinger MCP setup wizard

Integrates the Hostinger API into OpenCode via the **official remote** MCP
(`https://mcp.hostinger.com`, Streamable HTTP) with **OAuth** — zero secrets
managed by the user. Consumers: the organization's VPS infra
(`gm-vps-setup`, `gm-vps-troubleshoot`), domain/DNS and billing management,
through 3 tools (`search`, `execute`, `multi-execute`).

Knowledge-first foundation:
`~/.config/opencode/knowledge/mcp-hostinger/KNOWLEDGE.md` (v1.0.0) — read it
before operating; it contains the pitfalls validated in production (2026-10-24).

- Idempotent: can be re-run at any time — already satisfied steps
  are merely confirmed.
- Default scope: **GLOBAL** (`~/.config/opencode`), the convention of the
  sibling MCP setup skills. Project scope only under explicit request.

## Why remote OAuth (and not local stdio)

| Option | Verdict | Reason |
|-------|----------|--------|
| Remote `https://mcp.hostinger.com` + OAuth | ✅ **default** | No local binary, no Node ≥ 24, tokens outside the config (PKCE, automatic refresh), full API in 1 server |
| stdio `@hostinger/mcp` (npm) | ❌ not default | Requires Node ≥ 24; local credentials (`%APPDATA%\\hostinger-mcp\\credentials.json`) or `HOSTINGER_API_TOKEN` (secret on disk). See Edge Cases |

## Reads (upstream)

- `~/.config/opencode/knowledge/mcp-hostinger/KNOWLEDGE.md` — domain foundation
  (version >= 1.0.0)
- Output of `opencode mcp list` — does the `hostinger` server already exist? Authenticated?
- `~/.config/opencode/opencode.jsonc` — the `mcp.servers.hostinger` entry
  (V2) and any legacy flat V1 entries (`mcp.<name>`) to check for
  duplication

## Generates (downstream)

- `mcp.servers.hostinger` entry in the global opencode.jsonc (via the
  `opencode mcp add` CLI — preserves the existing config)
- OAuth credentials managed by OpenCode (outside the config, no file
  written by this skill)
- `<!-- hostinger-mcp -->` section in the project `AGENTS.md` (optional —
  when the project consumes Hostinger operations and wants to document the tools)

## Never edits

- Application code
- `mcp` entries of other servers (azure-devops, playwright, figma,
  postgres, sqlite, codebase-memory-mcp) — adds/adjusts ONLY the
  `hostinger` block
- **NO file containing token/credential** — writing
  `HOSTINGER_API_TOKEN` or OAuth credentials into opencode.json(c), .env,
  docs, scripts, git is forbidden. In remote mode there is no token on disk; in stdio,
  the package credentials (`credentials.json`) are a secret — never print,
  log or commit them
- OpenCode config written by hand when the CLI can do it — use
  `opencode mcp add`, do not edit `mcp.servers` manually

## 1. Prerequisites

- **OpenCode V2** (`opencode mcp` CLI available)
- **Hostinger account** with API access (the OAuth login happens in the browser)
- **Network** access to `https://mcp.hostinger.com` and to the OAuth flow
- **OpenCode restart** after installing the server — the config is not
  hot-reloaded

## 2. Check current state (idempotency)

```powershell
opencode mcp list
```

Interpret the state:

| State | Action |
|--------|------|
| `hostinger` does not appear | Install (Step 3) |
| `⚠ hostinger  needs authentication` | Server installed — skip to Step 4 (sign-in) |
| `✓ hostinger  connected` | All set — run only the smoke test (Step 5) to confirm |

Duplication check (V2 vs legacy V1 in the same file): if both
`mcp.servers.hostinger` **AND** `mcp.hostinger` exist in
`~/.config/opencode/opencode.jsonc`, keep only ONE (prefer the CLI's V2) —
a duplicated server leaves the state ambiguous in `/mcps`.

## 3. Install the server (global — default)

```powershell
opencode mcp add hostinger --global --url https://mcp.hostinger.com
```

- Writes `mcp.servers.hostinger` into the global opencode.jsonc (V2 format) and
  coexists with legacy flat V1 entries without conflict.
- Timeout on add → check connectivity to `https://mcp.hostinger.com`
  before retrying.
- Project-local scope (same command without `--global`, at the project root)
  only if the operator explicitly asks for it.

## 4. OAuth authentication (no token — never in the chat)

1. **Confirm the expected post-add state**: `opencode mcp list` shows
   `⚠ hostinger  needs authentication` — normal, not an error.
2. **Sign-in via the TUI (interactive, in the operator's session):**
   `/mcps` → select `hostinger` → authorize in the browser (Hostinger
   login).
3. **Expected final state**: `✓ hostinger  connected` in `/mcps` and in
   `opencode mcp list`.

> ⚠️ **NEVER run `opencode mcp auth hostinger` via the shell tool** — the
> authorization link may stay hidden in background process output and the
> OAuth flow does not complete. Always instruct the interactive TUI `/mcps`.

- Tokens stay outside the config: OpenCode stores the credentials and
  refreshes them automatically via PKCE. Zero user-managed secrets on disk.
- Re-login / account switch: `opencode mcp logout hostinger` and repeat the
  sign-in via `/mcps`.

## 5. Smoke test (final validation)

After **restarting OpenCode** (`hostinger_*` tools in the session catalog),
two steps — only report success with BOTH OK:

1. `search` finds the canonical operation (returns the authoritative
   `inputSchema`):

   ```json
   { "query": "list subscriptions billing" }
   ```

   Expected: returns `billing_subscriptions_list` with `readOnly: true`.

2. `execute` runs the read-only operation:

   ```json
   { "operation": "billing_subscriptions_list" }
   ```

   Expected: JSON with the Hostinger account's subscription list.

Never use a write operation (create/delete) in the smoke test.

## 6. Report final state

Wizard closing checklist:

- [ ] `mcp.servers.hostinger` in the global opencode.jsonc — other servers intact
- [ ] No V1/V2 duplication of the `hostinger` server
- [ ] `✓ hostinger  connected` (OAuth via /mcps)
- [ ] Smoke test OK (search → execute on `billing_subscriptions_list`)
- [ ] **OpenCode restart pending?** — the config is not hot-reloaded
- [ ] (Optional) `<!-- hostinger-mcp -->` section in the AGENTS.md of the project that
      consumes Hostinger operations, listing the 3 tools

## Available tools

| Tool | Use | Example |
|------------|-----|---------|
| `search` | Finds an operation by keyword; the returned `inputSchema` is AUTHORITATIVE — shapes come from it, never from memory | `{ query: "list vps" }` |
| `execute` | Runs 1 operation (flat params: path, query, body) | `{ operation: "billing_subscriptions_list" }` |
| `multi-execute` | Up to 20 operations in a chain, stops at the 1st failure; `$steps.<i>.<path>` chains output → input | create VPS → reference the id in the next step |

API groups (~410 operations in 13): `vps`, `hosting`, `domains`, `dns`,
`billing`, `mail`, `wordpress`, `agency-hosting`, `ecommerce`,
`horizons`, `reach`, `agent-readiness`, `oss`.

Usage pattern: `search` → read the `inputSchema` → `execute`/`multi-execute`.
An async operation (e.g. create VPS) returns "queued" — poll the corresponding
read operation with backoff; NEVER resend the write.

## Troubleshooting

| Error | Cause | Solution |
|------|-------|---------|
| Persistent `needs authentication` | OAuth flow not completed | Redo sign-in via `/mcps`; if it fails, `opencode mcp logout hostinger` and log in again |
| Duplicate/ambiguous server in /mcps | V2 entry (`mcp.servers.hostinger`) AND flat V1 (`mcp.hostinger`) in the same file | Keep only ONE (prefer V2) |
| Timeout on `mcp add` | No route to the server | Check connectivity to `https://mcp.hostinger.com` (corporate proxy → `HTTPS_PROXY`) |
| `hostinger_*` tools do not appear | No OpenCode restart or server disabled | Restart OpenCode; check `mcp.servers.hostinger` |
| 401/403 on `execute` | OAuth session expired or account lacks permission for the operation | `opencode mcp logout hostinger` + sign-in; check plan/permissions on the account |
| `multi-execute` stops midway | Step N failed (chain stops at the 1st failure) | Read step N's error; fix the params and restart the chain — already completed steps are NOT resent |

## Error mode

- **OAuth does not complete (browser fails): ABORT and report** — never ask
  the operator to PASTE a token in the chat as a workaround; guide logout +
  new sign-in.
- **Operator tries to paste a token into chat/file: refuse and guide** — in
  remote mode there is no token to paste; the `HOSTINGER_API_TOKEN` mode only
  exists in stdio (edge case) and likewise the value never passes through the chat.
- **`hostinger` server already existing:** idempotent — just validate the
  state (authentication + smoke test); never duplicate the entry.
- **Corrupted opencode.jsonc (invalid JSON): abort and report** — never
  rewrite the config on your own; ask the operator to fix it.
- Smoke test failure: follow the Troubleshooting table; if it persists,
  report the exact error (tool message).

## Edge cases

- **Local stdio `@hostinger/mcp` (not default):** official npm package with
  per-category binaries (`hostinger-vps-mcp`, `hostinger-dns-mcp`,
  `hostinger-domains-mcp`, ... or the unified `hostinger-api-mcp`). Requires
  **Node.js ≥ 24**. Auth: the package's own OAuth PKCE on the 1st tool call
  (credentials in `%APPDATA%\\hostinger-mcp\\credentials.json` on Windows)
  or `HOSTINGER_API_TOKEN` env var (bypasses OAuth). Only recommend it if the
  operator needs isolated per-category tools or an environment without
  browser OAuth.
- **Project scope:** same command without `--global` at the project root;
  document the tools in the project's AGENTS.md (section
  `<!-- hostinger-mcp -->`).
- **Hostinger account switch:** `opencode mcp logout hostinger` + new
  sign-in — do not create a second MCP entry.
- **Corporate proxy:** the remote transport respects `HTTPS_PROXY`;
  set the user env var if the network requires it.
- **CI/automation without a browser:** out of scope for this wizard (OAuth needs
  a browser) — evaluate the stdio mode with `HOSTINGER_API_TOKEN` as a runner
  secret, never in a versioned file.

## Suggested commit format

`feat(skills): add gm-mcp-hostinger-setup (MCP Hostinger remote OAuth)`

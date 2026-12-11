<p align="center">English | <a href="tools.pt-br.md">Português (Brasil)</a></p>

# MCP tools reference (`gm_*`)

> **How this reference is maintained:** synced with the tool registry
> (`internal/mcpserve/mcpserve.go`) — the repo's sync guard breaks if this
> page is not updated (a tool born/removed without being listed here = build
> failure). The payload contracts are the same shapes the handlers return
> (the param schema is declared in the tool registration).

## Two interfaces, one kit

These 15 tools are the **AI path**: inside Opencode (with `golmet mcp`
registered), the agents act on the kit **through these tools** - the guards
(confirm, dry-run) are enforced on that path. The **human path** is the CLI
in the terminal ([commands.md](commands.md)) - the same operations, designed
for direct management.

The MCP server (`golmet mcp`) exposes **15** `gm_*` tools - the same kit the
agentic skills drive, straight over the protocol. Transversal mutation rule:
the MUTATION tools (`gm_update`, `gm_pack_update`, `gm_pack_publish`,
`gm_upgrade`) require `confirm=true` - without it they fail with the explicit
message ("requires confirm=true; nothing was applied") and the preview lists
without applying.

| Tool | Scope | Contract |
| --- | --- | --- |
| `gm_validate` | workspace | The `golmet validate` payload (errors/warnings §11 + counters + the context: container/product-workspace). Param: `workspace`. Read-only |
| `gm_doctor` | workspace + engine | The health checklist + the `engine_config` section (the classified config state). Params: `workspace`, `engine` (default opencode), `home`. Read-only |
| `gm_graph` | knowledge base (T1-T5) | The `golmet graph` payload - deterministic knowledge graph (workflow/pack/docs via `what`, combinable with `+`). Params: `workspace`, `projects_root`, `scope`, `out`, `max_nodes`, `from_json`, `what`. Read-only on sources; writes the 3 artifacts to the destination |
| `gm_lint` | kit/config/packs/workspace | The L1-L14 sweep - findings with severity + remediation. Params: `workspace`, `engine`, `home`. Read-only (never confirm) |
| `gm_status` | workspace | The entity-state dashboard. Param: `workspace`. Read-only. Container → clear error (product-scoped, exit 2) |
| `gm_next` | workspace | The recommended next action (p1..p9). Param: `workspace`. Read-only. Container → clear error (product-scoped, exit 2) |
| `gm_index` | workspace | Rebuilds `golmet.index.json`. Param: `workspace`. WRITE (the index is kit-managed). Container → clear error (product-scoped — the index belongs to the product-workspace grammar) |
| `gm_eval` | skill/fixture | The deterministic eval of a fixture (`criteria.yaml`). Params: `fixture_dir`, `workspace`, `home`. Read-only |
| `gm_eval_reports` | evals | Lists the most recent eval reports (`~/.golmet/eval-reports`). Param: `home`. Read-only |
| `gm_jev_classify` | text | The Jev classifier (TypeSafe System One) - typed responses with calibrated probabilities. Params: `text`, `questions` (JSON). Degradable: without key/endpoint, a clear error |
| `gm_update` | engine/config | Materializes the kit content (essencial/completo + packs). Params: `engine`, `confirm`, `dry_run`, `force`, `workspace`, `home`. **Mutation - requires `confirm=true`** |
| `gm_pack_update` | pack | Pack sync + overlay (never discards accumulation). Params: `source`, `engine`, `confirm`, `dry_run`, `force`, `home`. **Mutation - requires `confirm=true`** |
| `gm_pack_list` | packs | The installed packs inventory (id, kind overlay/state). Param: `home`. Read-only |
| `gm_pack_publish` | pack | Pushes the accumulated maturity of the state pack to the organization repo (the WIP commit + the push — manual by design, YOUR confirm applies it). Params: `message`, `confirm`, `pack`, `home`. **Mutation - requires `confirm=true`** (without confirm: the PREVIEW of the proposed push) |
| `gm_upgrade` | binary | The kit binary self-update: `check=true` read-only → `confirm=true` applies. **Mutation - requires `confirm=true`** (binary under npm management → points to `npm update -g golmet-cli`) |

## Transversal conventions

- **Read-only vs mutation**: read-only tools never ask for confirm; MUTATION
  tools always do (the pattern of the 4 listed above).
- **Context-aware**: `gm_validate`/`gm_doctor` resolve the context
  (container/product-workspace/engine-config) from the given dir.
- **Degradation**: `gm_jev_classify` degrades with a clear error without
  key/endpoint (never a silent fallback).

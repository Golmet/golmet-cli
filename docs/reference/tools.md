<p align="center">English | <a href="tools.pt-br.md">Português (Brasil)</a></p>

| Tool | Scope | What it does (the payload of the same command over MCP) |
| --- | --- | --- |
| `gm_validate` | workspace | The `golmet validate` payload (errors/warnings §11 + counters + the context: container/product-workspace). Params: `workspace`, `home`. Read-only |
| `gm_doctor` | workspace + engine | The health checklist + the `engine_config` section (the classified config state) + the i18n locale advisory. Params: `workspace`, `engine` (default opencode), `home`. Read-only |
| `gm_graph` | knowledge base (T1-T5) | The `golmet graph` payload - deterministic knowledge graph (workflow/pack/docs via `what`, combinable with `+`). Params: `workspace`, `projects_root`, `scope`, `out`, `max_nodes`, `from_json`, `what`. Read-only on sources; writes the 3 artifacts to the target |
| `gm_lint` | kit/config/packs/workspace | The L1-L15 sweep - findings with severity + remediation. Params: `workspace`, `engine`, `home`. Read-only (never confirm) |
| `gm_status` | workspace | The entity-state dashboard. Param: `workspace`. Read-only. Container → clear error (product-scoped, exit 2) |
| `gm_next` | workspace | The recommended next action (p1..p9). Param: `workspace`. Read-only. Container → clear error (product-scoped, exit 2) |
| `gm_index` | workspace | Rebuilds the `golmet.index.json`. Param: `workspace`. WRITE (the index is kit-managed). Container → clear error (product-scoped — the index is product-workspace grammar) |
| `gm_eval` | skill/fixture | Deterministic eval of a fixture (`criteria.yaml`). Params: `fixture_dir`, `workspace`, `home`. Read-only |
| `gm_eval_reports` | evals | Lists the most recent eval reports (`~/.golmet/eval-reports`). Read-only |
| `gm_jev_classify` | text | The Jev classifier (TypeSafe System One) - typed responses with calibrated probabilities. Params: `text`, `questions` (JSON). Degradable: without key/endpoint, clear error |
| `gm_update` | engine/config | Materializes the kit content (minimum/full + packs; **skips the minimum subset when a FULL profile is active** — `--base` forces it). Params: `home`, `workspace`, `engine`, `force`, `dry_run`, `confirm`. **Mutation - requires `confirm=true`** |
| `gm_pack_update` | pack | Pack sync + overlay (never discards accumulation). Params: `source`, `engine`, `confirm`, `dry_run`, `force`, `home`. **Mutation - requires `confirm=true`** |
| `gm_pack_list` | packs | Inventory of installed packs (id, kind overlay/state). Read-only |
| `gm_pack_publish` | pack | Pushes the state pack accumulated maturity to the organization repo (the WIP commit + the push - manual by design, YOUR confirm applies). Params: `message`, `confirm`, `pack`, `home`. **Mutation - requires `confirm=true`** (without confirm: the PREVIEW of the proposed push) |
| `gm_upgrade` | binary | The kit binary self-update: `check=true` read-only → `confirm=true` applies. **Mutation - requires `confirm=true`** (an npm-managed binary → it guides `npm update -g golmet-cli`) |
| `gm_i18n_status` | locale packs | The `golmet i18n status` payload - coverage, fallback keys, staleness per locale (embedded + dir). Params: `dir`, `locale`, `home`. Read-only |
| `gm_i18n_lint` | locale packs | The `golmet i18n lint` gate - coverage, placeholder parity, ICU parse, no-leak, glossary, overrides, staleness. Params: `dir`, `locale`, `home`. Read-only |
| `gm_i18n_diff` | locale pack | The `golmet i18n diff` payload - missing / stale / orphan keys vs the current EN catalog. Params: `locale`, `dir`, `home`. Read-only |
| `gm_i18n_scaffold` | locale pack | Writes the rich locale package (`<locale>.yaml` + manifest + glossary + shared overrides). Params: `locale`, `dir`, `confirm`, `home`. **Mutation - requires `confirm=true` to overwrite an existing package** |
| `gm_i18n_config` | workspace | Writes the workspace locale config - the `i18n` section into the nearest `golmet.yaml` (walk-up anchor), validating the locale catalog before writing (refuses with remediation). Params: `locale`, `artifact_locale`, `source`, `confirm`, `home`. **Mutation - requires `confirm=true` to overwrite an existing section** |
